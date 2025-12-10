//go:build windows

package services

import (
	"bytes"
	"fmt"
	"os/exec"
	"reflect"
	"strings"
	"syscall"
)

func CheckWiFiConnectivity() bool {
	return CheckWiFiWindows()
}

func CheckWiFiWindows() bool {
	cmd := exec.Command("netsh", "wlan", "show", "interfaces")
	// Only set HideWindow on Windows, and only if the field exists
	sa := &syscall.SysProcAttr{}
	v := reflect.ValueOf(sa).Elem()
	if f := v.FieldByName("HideWindow"); f.IsValid() && f.CanSet() && f.Kind() == reflect.Bool {
		f.SetBool(true)
	}
	cmd.SysProcAttr = sa

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	if err != nil {
		fmt.Println("Error executing command:", err)
		return false
	}

	output := out.String()
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// Look for the "State" field
		if strings.HasPrefix(trimmed, "State") {
			// Check if the state contains "disconnected" or "connected"
			if strings.Contains(trimmed, "disconnected") {
				return false
			} else if strings.Contains(trimmed, "connected") {
				return true
			}
		}
	}

	// Default to false if "State" is not found
	return false
}
