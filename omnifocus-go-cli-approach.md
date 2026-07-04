# OmniFocus Go CLI via JXA → OmniJS Bridge

A summary of the recommended approach for building a Go CLI that talks to
OmniFocus on macOS using JavaScript automation.

---

## TL;DR

Use **JXA** (`osascript -l JavaScript`) as the transport because it gives you
**stdout**, and use **OmniJS** (Omni's in-process API) for the actual work via
`evaluateJavaScript`. This gives you the best of both: clean API + fast
in-process execution + JSON back to Go.

```
┌────────────┐   os/exec    ┌──────────┐  evaluate javascript   ┌──────────────┐
│  Go CLI    │ ───────────► │ osascript │ ─────────────────────► │  OmniFocus   │
│ (Cobra/flag)│ ◄─────────── │  (JXA)    │ ◄───────────────────── │ (OmniJS API) │
└────────────┘   stdout JSON └──────────┘    JSON return string   └──────────────┘
```

---

## Why this design

There are two distinct "JavaScript" paths for OmniFocus, and each is missing
something the other has:

| | **JXA** | **OmniJS (Omni Automation)** |
|---|---|---|
| Engine | System JavaScriptCore (Apple OSA) | JavaScriptCore, inside OmniFocus |
| Invocation | `osascript -l JavaScript` from shell | Runs inside OmniFocus (Script URL / plug-in / bridge) |
| API | Generic Apple-Events bridge (`Application('OmniFocus')`) | Omni's purpose-built API (`Task`, `Project`, `Tag`, `Folder`) |
| Performance | Slow (Apple Events overhead; ~45s on big batches reported) | Fast (direct in-process access) |
| System access | Full (files, apps, shell) | Sandboxed to OmniFocus |
| Cross-platform | macOS only | macOS + iOS/iPadOS |
| **stdout to CLI** | **Yes** | **No** (fire-and-forget) |

- Pure JXA → works but slow and clunky API.
- Pure OmniJS via Script URL → great API, but **no return values** to the shell,
  so read commands (`of inbox`) are painful.
- **Bridge** → JXA shim calls OmniJS with `evaluateJavaScript`, returns JSON to
  stdout. Best of both.

---

## The core pattern

### 1. OmniJS does the work (returns a JSON string)

```javascript
// e.g. list first 50 tasks
JSON.stringify(
  Task.all().slice(0, 50).map(t => ({ id: t.id.primaryKey, name: t.name }))
)
```

### 2. JXA shim wraps it and gives you stdout

```javascript
var of = Application('OmniFocus');
var result = of.evaluateJavaScript(
  "JSON.stringify(Task.all().slice(0,50).map(t => ({id:t.id.primaryKey, name:t.name})))"
);
result;   // → stdout
```

### 3. Go invokes the shim and decodes

```go
func runOmniJS(js string) (string, error) {
    // js is the OmniJS body; wrap it in the JXA evaluateJavaScript shim
    shim := fmt.Sprintf(`
        var of = Application('OmniFocus');
        var r = of.evaluateJavaScript(%q);
        r;`, js)
    cmd := exec.Command("osascript", "-l", "JavaScript", "-e", shim)
    out, err := cmd.Output()
    return string(out), err
}
```

---

## Putting it together in Go

Recommended structure:

```
of/
├── main.go
├── cmd/                 # CLI commands (inbox, add, due, complete, ...)
│   ├── inbox.go
│   ├── add.go
│   └── ...
├── omni/                # OmniFocus client
│   ├── client.go        # runOmniJS, JSON decode helpers
│   └── scripts/         # embedded OmniJS snippets
│       ├── inbox.js
│       ├── add.js
│       └── ...
└── go.mod
```

### Embedding scripts with `go:embed`

Keep OmniJS in `.js` files (cleaner than Go string literals), embed them:

```go
import _ "embed"

//go:embed scripts/inbox.js
var inboxJS string
```

`scripts/inbox.js`:

```javascript
JSON.stringify(
  Task.all().slice(0, 50).map(t => ({ id: t.id.primaryKey, name: t.name }))
)
```

### A client helper

```go
package omni

import (
    "encoding/json"
    "fmt"
    "os/exec"
)

func Run(js string) (string, error) {
    shim := fmt.Sprintf(`
        var of = Application('OmniFocus');
        var r = of.evaluateJavaScript(%q);
        r;`, js)
    out, err := exec.Command("osascript", "-l", "JavaScript", "-e", shim).Output()
    if err != nil {
        return "", fmt.Errorf("osascript: %w", err)
    }
    return string(out), nil
}

func RunJSON(js string, v any) error {
    s, err := Run(js)
    if err != nil {
        return err
    }
    return json.Unmarshal([]byte(s), v)
}
```

### A command

```go
package cmd

import (
    "encoding/json"
    "fmt"
    "os"

    "of/omni"
)

func Inbox() {
    var tasks []struct {
        ID   string `json:"id"`
        Name string `json:"name"`
    }
    if err := omni.RunJSON(inboxJS, &tasks); err != nil {
        fmt.Fprintln(os.Stderr, err); os.Exit(1)
    }
    for _, t := range tasks {
        fmt.Printf("%s\t%s\n", t.ID, t.Name)
    }
}
```

---

## Quick add via transport text (no bridge needed)

For `add`, you can skip OmniJS entirely and use OmniFocus's own Quick Entry
parser through plain AppleScript/JXA — it understands `::Project @tag !flag`
syntax for free:

```javascript
var of = Application('OmniFocus');
of.parseTasksIntoDefaultDocument({ withTransportText: "Buy milk ::Errands @home" });
```

---

## Caveats & tips

- **TCC permission prompt** — first time the CLI drives OmniFocus, macOS asks
  for Automation permission. Grant once; it persists.
- **Latency** — each `osascript` spawn is ~50–150ms. Fine for query-style CLI;
  batch queries if you build a TUI.
- **Use JXA only where it suffices** — simple reads/writes are fine in pure JXA.
  Escalate to the OmniJS bridge when you hit performance limits or need an
  OmniJS-only API.
- **Avoid pure Script-URL OmniJS** (`omnifocus://localhost/omnijs-run?script=`)
  as the primary transport — fire-and-forget, no return values, awkward for
  read commands.
- **macOS-only** — guard with `runtime.GOOS == "darwin"` if you ever distribute.
- **Requires OmniFocus Pro** (AppleScript/OmniJS is a Pro feature).
- **JSON is the contract** — always have OmniJS emit JSON; never try to parse
  AppleScript-style lists/dates from Go.

---

## Decisions to make before scaffolding

1. **OmniFocus version** (3 or 4)? Affects some API specifics.
2. **First commands** to prioritize (inbox list, quick add, due today, complete,
   tag ops, ...).
3. **CLI framework** — Cobra (nicer subcommands/help) vs stdlib `flag` (zero deps).

---

## References

- [How to get going with JavaScript and OmniFocus? (Omni forum)](https://discourse.omnigroup.com/t/how-to-get-going-with-javascript-and-omnifocus/66578)
- [Using Omni Automation with JXA and AppleScript (omni-automation.com)](https://omni-automation.com/jxa-applescript.html)
- [OmniFocus: Omni Automation Tutorial — External Scripts / Security](https://omni-automation.com/omnifocus/tutorial/external-scripts.html)
- [OmniFocus: Tasks (omni-automation.com)](https://omni-automation.com/omnifocus/task.html)
- [How to Create an OmniFocus Project Using OmniJS (Colter Reed)](https://colterreed.com/blog/how-to-create-an-omnifocus-project-using-omnijs/)
- [JXA examples for OmniFocus (GitHub Gist)](https://gist.github.com/b4b6d830822fd9b9be3c)
- [Inside OmniFocus — AppleScript](https://inside.omnifocus.com/applescript)
