//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows/registry"
)

// registerURLScheme registers the dot:// protocol for the current user
// so clicking a room link in a browser opens dot! directly.
func registerURLScheme() {
	exe, err := os.Executable()
	if err != nil || exe == "" {
		return
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\dot`, registry.SET_VALUE)
	if err != nil {
		return
	}
	_ = k.SetStringValue("", "URL:dot! Protocol")
	_ = k.SetStringValue("URL Protocol", "")
	k.Close()

	cmd, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Classes\dot\shell\open\command`, registry.SET_VALUE)
	if err != nil {
		return
	}
	_ = cmd.SetStringValue("", `"`+exe+`" "%1"`)
	cmd.Close()
}
