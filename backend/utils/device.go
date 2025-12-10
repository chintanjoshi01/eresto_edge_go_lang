package utils

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
)

func GetDeviceId() string {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":

		// Use PowerShell to get the UUID via Get-CimInstance
		// The command below specifically selects the UUID property and formats it cleanly.
		cmd = exec.Command("powershell", "-Command", "(Get-CimInstance -ClassName Win32_ComputerSystemProduct).UUID")

		sa := &syscall.SysProcAttr{}
		v := reflect.ValueOf(sa).Elem()
		if f := v.FieldByName("HideWindow"); f.IsValid() && f.CanSet() && f.Kind() == reflect.Bool {
			f.SetBool(true)
		}
		cmd.SysProcAttr = sa
	case "linux":
		cmd = exec.Command("hostid")
	case "darwin":
		cmd = exec.Command("system_profiler", "SPHardwareDataType")
	default:
		log.Println("Unsupported OS:", runtime.GOOS)
		return ""
	}

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	err := cmd.Run()
	if err != nil {
		log.Println("Error getting device ID:", err)
		return ""
	}

	output := out.String()

	switch runtime.GOOS {
	case "windows":
		/* lines := strings.Split(output, "\n")
		if len(lines) > 1 {
			return strings.TrimSpace(lines[1])
		} */
		// PowerShell output should be just the UUID, so trim space directly.
		return strings.TrimSpace(output)
	case "linux":
		return strings.TrimSpace(output)
	case "darwin":
		lines := strings.Split(output, "\n")
		for _, line := range lines {
			if strings.Contains(line, "Serial Number (system)") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					return strings.TrimSpace(parts[1])
				}
			}
		}
	}

	return ""
}

// GetAppExecutableDir returns the directory where the current executable resides.
func GetAppExecutableDir() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %w", err)
	}
	return filepath.Dir(exePath), nil
}
