//go:build !windows && !darwin

package services

import (
	"os/exec"
	"strings"
)

func CheckWiFiConnectivity() bool {
	return checkWiFiUnix()

}

// checkWiFiUnix checks if there is an active WiFi connection on Unix-like systems using nmcli.
func checkWiFiUnix() bool {
	cmd := exec.Command("nmcli", "-t", "-f", "TYPE,STATE", "device")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "wifi:connected") {
			return true
		}
	}
	return false
}
