package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// promptKey asks for the database key in a native dialog with hidden input.
func promptKey(msg string) (string, error) {
	out, err := osascript(`
		set answer to display dialog (item 1 of argv) with title "Wealth Me" ¬
			default answer "" with hidden answer ¬
			buttons {"Quit", "Open"} default button "Open" cancel button "Quit"`+iconClause()+`
		return text returned of answer`, msg)
	if err != nil {
		return "", errCanceled
	}
	return strings.TrimSuffix(out, "\n"), nil
}

// showError reports a startup failure, which would otherwise be invisible
// when the app is opened from Finder.
func showError(msg string) {
	_, _ = osascript(`display alert "Wealth Me could not start" message (item 1 of argv) as critical`, msg)
}

// osascript runs script with args passed as argv, so no input is interpolated
// into the script source.
func osascript(script string, args ...string) (string, error) {
	cmdArgs := []string{"-e", "on run argv", "-e", "activate", "-e", script, "-e", "end run"}
	out, err := exec.Command("osascript", append(cmdArgs, args...)...).Output()
	return string(out), err
}

// iconClause shows the app icon when running from the bundle.
func iconClause() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	icns := filepath.Join(filepath.Dir(exe), "..", "Resources", "AppIcon.icns")
	if _, err := os.Stat(icns); err != nil {
		return ""
	}
	return ` with icon (POSIX file "` + strings.ReplaceAll(icns, `"`, `\"`) + `")`
}
