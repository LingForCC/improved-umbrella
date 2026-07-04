# omnifocus-cli

A small command-line interface for [OmniFocus](https://www.omnigroup.com/omnifocus) on macOS.
It drives OmniFocus through AppleScript (`osascript`) and returns project data as
JSON, so it composes cleanly with `jq`, scripts, and other shell tools.

## Requirements

- **macOS** — uses `osascript` to talk to OmniFocus.
- **OmniFocus Pro** — AppleScript access is a Pro feature.
- First run will prompt for **Automation permission**; grant it once and it persists.

## Install / build

```sh
go build -o omnifocus-cli .
# optionally put it on your PATH:
# sudo mv omnifocus-cli /usr/local/bin/
```

## Usage

### List projects

```sh
omnifocus-cli projects
```

```
ID           STATUS  TASKS  NAME
kwpvr6KA04f  active  14     Misc  [OmniFocus]
```

### Raw JSON (pipe to `jq`, etc.)

```sh
omnifocus-cli projects --json
```

```json
[
  {
    "id": "kwpvr6KA04f",
    "name": "Misc",
    "status": "active",
    "taskCount": 14,
    "folder": "OmniFocus",
    "flagged": false,
    "note": ""
  }
]
```

### Filter by status

```sh
omnifocus-cli projects --status active      # active | on-hold | done | dropped
```

### Help

```sh
omnifocus-cli --help
omnifocus-cli projects --help
```

## Project layout

```
omnifocus-cli/
├── main.go                  entry point → cmd.Execute()
├── cmd/                     Cobra commands
│   ├── root.go
│   └── projects.go          `projects` subcommand + flags
└── omni/                    OmniFocus client
    ├── client.go            osascript transport, JSON decode, Project type
    └── scripts/
        └── projects.scpt    embedded AppleScript (emits JSON)
```

Adding new commands (e.g. `inbox`, `add`, `due`) means dropping a new Cobra
command under `cmd/` and, if it needs OmniFocus, a new script under
`omni/scripts/` plus a thin method on the `omni` package.

## A note on the transport

The original design (`omnifocus-go-cli-approach.md`) proposed a JXA → OmniJS
bridge using `Application('OmniFocus').evaluateJavaScript(...)`. On this
install that call is not exposed through Apple Events and returns
`Message not understood (-1708)`. Plain AppleScript reaches OmniFocus
reliably, so this CLI uses AppleScript as the transport while preserving the
doc's key invariant — **JSON is the contract**: the scripts build JSON on the
OmniFocus side and Go simply unmarshals it.

## Caveats

- **Latency** — each invocation spawns `osascript` (~50–150ms). Fine for
  query-style usage; batch if you build anything interactive.
- **macOS-only** — guarded at runtime (`omni.runAppleScript` refuses on
  non-Darwin).
- **Status enum** — OmniFocus serializes status as `active status`, etc.; the
  script normalizes to `active | on-hold | done | dropped`.
