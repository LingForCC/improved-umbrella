// Package omni talks to OmniFocus on macOS.
//
// Transport: AppleScript via osascript. The original approach doc proposed a
// JXA → OmniJS bridge (Application('OmniFocus').evaluateJavaScript(...)), but
// OmniFocus does not expose evaluateJavaScript through Apple Events on this
// install — the call returns "Message not understood" (-1708). Plain
// AppleScript reaches OmniFocus reliably, so the scripts emit JSON on stdout
// (built by hand inside AppleScript) and Go unmarshals it. This preserves the
// key invariant from the doc: "JSON is the contract."
package omni

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"

	_ "embed"
)

//go:embed scripts/projects.scpt
var projectsSCPT string

// Project is a flattened view of an OmniFocus project.
type Project struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	TaskCount int    `json:"taskCount"`
	Folder    string `json:"folder"`
	Flagged   bool   `json:"flagged"`
	Note      string `json:"note"`
}

// runAppleScript executes an AppleScript source string via osascript and
// returns its stdout. stderr is folded into the error on failure so that
// permission/automation denials and runtime errors surface clearly.
func runAppleScript(src string) (string, error) {
	if runtime.GOOS != "darwin" {
		return "", fmt.Errorf("omnifocus-cli requires macOS (OmniFocus is macOS/iOS only)")
	}
	cmd := exec.Command("osascript", "-l", "AppleScript", "-e", src)
	out, err := cmd.Output()
	if err != nil {
		stderr := ""
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = string(ee.Stderr)
		}
		if stderr != "" {
			return "", fmt.Errorf("osascript failed: %v: %s", err, stderr)
		}
		return "", fmt.Errorf("osascript failed: %w", err)
	}
	return string(out), nil
}

// Projects returns every project in OmniFocus's default document.
func Projects() ([]Project, error) {
	s, err := runAppleScript(projectsSCPT)
	if err != nil {
		return nil, err
	}
	var ps []Project
	if err := json.Unmarshal([]byte(s), &ps); err != nil {
		preview := s
		if len(preview) > 200 {
			preview = preview[:200] + "…"
		}
		return nil, fmt.Errorf("decode OmniFocus response: %w (raw: %q)", err, preview)
	}
	return ps, nil
}
