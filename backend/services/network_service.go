package services

import (
	"bytes"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"time"

	"eresto_pos/backend/config"
)

// NetworkService handles all network-related functionality
type NetworkService struct {
	status        *NetworkStatus
	checkInterval time.Duration
	lastChecked   time.Time
}

type NetworkStatus struct {
	HasNet                bool
	OnlineMode            bool
	ModeStatus            int // 0=offline, 1=online, 2=transitioning
	ShowInternetGoneAlert bool
}

// NewNetworkService creates a new network service
func NewNetworkService(checkInterval time.Duration) *NetworkService {
	return &NetworkService{
		status:        &NetworkStatus{},
		checkInterval: checkInterval,
	}
}

// StartMonitoring begins periodic network checks
func (ns *NetworkService) StartMonitoring() {
	ticker := time.NewTicker(ns.checkInterval)
	defer ticker.Stop()

	for range ticker.C {
		ns.CheckOnlineStatus()
	}
}

// CheckOnlineStatus checks and updates network connectivity
func (ns *NetworkService) CheckOnlineStatus() *NetworkStatus {
	currentStatus := &NetworkStatus{
		HasNet: ns.checkConnectivity(),
	}

	switch {
	case currentStatus.HasNet:
		currentStatus.OnlineMode = true
		currentStatus.ShowInternetGoneAlert = false

		if ns.status.ModeStatus == 2 {
			currentStatus.ModeStatus = 1
			log.Println("Network: Transitioned to online mode")
		}

	default:
		currentStatus.OnlineMode = false
		if ns.status.ModeStatus == 0 {
			currentStatus.ShowInternetGoneAlert = true
			log.Println("Network: Persistent offline mode")
		}
	}

	ns.status = currentStatus
	ns.lastChecked = time.Now()
	fmt.Printf("%+v\n", currentStatus)
	return currentStatus
}

// checkConnectivity implements platform-specific checks
func (ns *NetworkService) checkConnectivity() bool {
	return CheckWiFiConnectivity()
}

func CheckOnlineStatus() {

	/* wifiConnected := CheckWiFiConnectivity()
	internetAvailable := false
	if wifiConnected {
		internetAvailable = IsInternetAvailable() // Use the improved function
	} */
	internetAvailable := IsInternetAvailable() // Use the improved function
	config.Hasnet = internetAvailable          // Update global status

	log.Println("Checking After ==> config.Hasnet", config.Hasnet, " | config.OnlineMode", config.OnlineMode, " | config.ModeStatus", config.AppModeStatus)
	if config.Hasnet {
		if config.AppModeStatus == 2 {
			config.AppModeStatus = 1
		}
		config.OnlineMode = true
		config.ShowInternetGoneAlert = false
	} else {
		config.OnlineMode = false
		config.AppModeStatus = 2
	}
}

// GetCurrentStatus returns the last known status
func (ns *NetworkService) GetCurrentStatus() *NetworkStatus {
	return ns.status
}

// isInternetAvailable checks for actual internet connectivity by making an HTTP HEAD request.
func IsInternetAvailable() bool {
	client := &http.Client{
		Timeout: 5 * time.Second, // Set a reasonable timeout for the request
	}

	// Use multiple reliable public endpoints for redundancy.
	// HEAD requests are generally lighter as they don't download the response body.
	urlsToTest := []string{
		"https://www.google.com/generate_204",             // Google's no-content response, useful for connectivity check
		"https://www.cloudflare.com/cdn-cgi/trace",        // Cloudflare's trace endpoint
		"https://www.apple.com/library/test/success.html", // Apple's captive portal check
	}

	for _, url := range urlsToTest {
		resp, err := client.Head(url) // Use HEAD method
		if err == nil {
			defer resp.Body.Close()
			// A 2xx status code indicates success (e.g., 204 No Content for Google, 200 OK for Cloudflare)
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return true
			}
		}
		// If an error occurred or status code was not 2xx, try the next URL
	}
	return false // No internet connection after trying all URLs
}

// GetDefaultGateway retrieves the Default Gateway IP address on Windows.
// It prioritizes IPv4, then falls back to IPv6.
// If no gateway is found, it returns "-", along with an error.
func GetDefaultGateway() (string, error) {
	if runtime.GOOS != "windows" {
		return "-", fmt.Errorf("GetDefaultGateway is only implemented for Windows")
	}
	cmd := exec.Command("ipconfig")
	// Use reflection to set HideWindow only if the field exists on this platform's SysProcAttr.
	// This avoids compile errors on non-Windows platforms where HideWindow is not defined.
	sa := &syscall.SysProcAttr{}
	v := reflect.ValueOf(sa).Elem()
	if f := v.FieldByName("HideWindow"); f.IsValid() && f.CanSet() && f.Kind() == reflect.Bool {
		f.SetBool(true)
	}
	cmd.SysProcAttr = sa

	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	cmd.Stderr = &out

	err := cmd.Run()
	if err != nil {
		return "-", fmt.Errorf("could not execute ipconfig: %v. Output: %s", err, out.String())
	}

	output := out.String()
	lines := strings.Split(output, "\n")

	var primaryIPv4Gateway string // The one we'll ultimately return if found
	var primaryIPv6Gateway string // The one we'll ultimately return if no IPv4

	// State variables for parsing
	// True when we've seen "Default Gateway" and are now looking for IP(s) on current/next indented lines.
	expectingGatewayIP := false

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// 1. Detect a line containing "Default Gateway"
		// This line *might* have an IP, or it might be followed by an indented IP.
		if strings.Contains(trimmedLine, "Default Gateway") { // Use Contains as the prefix might vary
			expectingGatewayIP = true // Set state: we are now looking for gateway IPs

			// Split and check for IPs on THIS line first
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) == 2 {
				ipPart := strings.TrimSpace(parts[1])
				if ipPart != "" && ipPart != "::" {
					candidateIPs := strings.Split(ipPart, " ")
					for _, candidate := range candidateIPs {
						ip := net.ParseIP(strings.TrimSpace(candidate))
						if ip != nil {
							if ip.To4() != nil {
								if primaryIPv4Gateway == "" {
									primaryIPv4Gateway = candidate
								}
							} else {
								if primaryIPv6Gateway == "" {
									primaryIPv6Gateway = candidate
								}
							}
						}
					}
				}
			}
			continue // Go to next line, as it might contain an indented IPv4 gateway
		}

		// 2. If we're expecting a gateway IP, check if the current line is an indented IP
		if expectingGatewayIP && strings.HasPrefix(line, " ") { // The line starts with spaces
			candidateIP := strings.TrimSpace(line)
			if candidateIP != "" && candidateIP != "::" {
				ip := net.ParseIP(candidateIP)
				if ip != nil {
					if ip.To4() != nil {
						if primaryIPv4Gateway == "" {
							primaryIPv4Gateway = candidateIP
						}
					} else {
						if primaryIPv6Gateway == "" {
							primaryIPv6Gateway = candidateIP
						}
					}
				}
			}
			// After processing an indented IP, we can reset the flag for the *next* line.
			// This assumes subsequent indented lines are not more gateway IPs.
			// If an adapter could have multiple indented IPv4 gateways, this would need
			// to be true until a non-indented or adapter header line is hit.
			// For typical ipconfig output, resetting here is fine.
			expectingGatewayIP = false // Reset, as we've processed this block of gateway IPs
		} else if expectingGatewayIP && !strings.HasPrefix(line, " ") {
			// If we were expecting a gateway IP, but the current line is not indented,
			// it means the gateway block has ended. Reset the flag.
			expectingGatewayIP = false
		}
	}

	// Final determination based on what was found
	if primaryIPv4Gateway != "" {
		return primaryIPv4Gateway, nil
	} else if primaryIPv6Gateway != "" {
		return primaryIPv6Gateway, nil
	} else {
		// No gateway (neither IPv4 nor IPv6) found across all active adapters
		return "-", fmt.Errorf("no default gateway found")
	}
}

// getLocalIP gets the local IP address of the machine
func GetOutboundIP() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", fmt.Errorf("could not connect to external network: %v", err)
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

// GetPOSWiFiSSID dynamically fetches the SSID of the currently connected Wi-Fi network
func GetPOSWiFiSSID() string {
	cmd := exec.Command("netsh", "wlan", "show", "interfaces")
	sa := &syscall.SysProcAttr{}
	v := reflect.ValueOf(sa).Elem()
	if f := v.FieldByName("HideWindow"); f.IsValid() && f.CanSet() && f.Kind() == reflect.Bool {
		f.SetBool(true)
	}
	cmd.SysProcAttr = sa
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return ""
	}

	lines := strings.Split(out.String(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "SSID") && !strings.HasPrefix(line, "SSID name") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}

func GetPOSWiFiPassword(ssid string) string {
	cmd := exec.Command("netsh", "wlan", "show", "profile", "name="+ssid, "key=clear")
	sa := &syscall.SysProcAttr{}
	v := reflect.ValueOf(sa).Elem()
	if f := v.FieldByName("HideWindow"); f.IsValid() && f.CanSet() && f.Kind() == reflect.Bool {
		f.SetBool(true)
	}
	cmd.SysProcAttr = sa
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return ""
	}

	lines := strings.Split(out.String(), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Key Content") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				return strings.TrimSpace(parts[1])
			}
		}
	}
	return ""
}
