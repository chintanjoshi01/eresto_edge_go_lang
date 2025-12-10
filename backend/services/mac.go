//go:build darwin

package services

import (
	"os/exec"
	"strings"
)

func CheckWiFiConnectivity() bool {
	return checkWiFiMac()
}

// checkWiFiMac checks if there is an active WiFi connection on macOS.
func checkWiFiMac() bool {
	cmd := exec.Command("networksetup", "-getairportnetwork", "en0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), "You are connected to")
}
