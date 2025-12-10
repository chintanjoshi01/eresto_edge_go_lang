package main

import (
	"embed"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"eresto_pos/backend/api"
	"eresto_pos/backend/config"
	"eresto_pos/backend/helpers"
	"eresto_pos/backend/services"
)

//go:embed all:frontend/dist
var assets embed.FS

func GoEmbed(filePath string) []byte {
	fileBytes, err := assets.ReadFile(filePath)
	if err != nil {
		log.Fatalf("Failed to read embedded file: %v", err)
	}
	return fileBytes
}

func main() {

	logFile := helpers.UpdateLogFile()
	defer logFile.Close()

	//check if available ep in ini file than change api base url
	iniContent, err := os.ReadFile("pos.ini")
	if err == nil {
		// Parse the content
		lines := strings.Split(string(iniContent), "\n")
		var apiBaseUrl string
		var webUrl string
		var UPIQRCIMGName string
		var baseDir string
		for _, line := range lines {
			if strings.HasPrefix(line, "Base_Dir=") {
				baseDir = strings.TrimPrefix(line, "Base_Dir=")
				baseDir = strings.TrimSpace(baseDir)
			} else if strings.HasPrefix(line, "ep=") {
				apiBaseUrl = strings.TrimPrefix(line, "ep=")
				apiBaseUrl = strings.TrimSpace(apiBaseUrl)
			} else if strings.HasPrefix(line, "ls=") {
				webUrl = strings.TrimPrefix(line, "ls=")
				webUrl = strings.TrimSpace(webUrl)
			} else if strings.HasPrefix(line, "uqr=") {
				UPIQRCIMGName = strings.TrimPrefix(line, "uqr=")
				UPIQRCIMGName = strings.TrimSpace(UPIQRCIMGName)
			}
		}

		if baseDir != "" {
			config.BaseDir = baseDir
		}

		if apiBaseUrl != "" {
			config.AppConfigInstance.APIBaseURL = apiBaseUrl
		}

		if webUrl != "" {
			config.AppConfigInstance.WEBURL = webUrl
		}

		if UPIQRCIMGName != "" {
			config.UPIQRCIMGName = UPIQRCIMGName
		}

		log.Println("BaseDir :", baseDir)

	}

	config.TtfTimesNewRoman = GoEmbed("frontend/dist/assets/fonts/TimesNewRoman/TimesNewRoman-Regular.ttf")
	config.TtfTimesNewRomanItalic = GoEmbed("frontend/dist/assets/fonts/TimesNewRoman/TimesNewRoman-Italic.ttf")
	config.TtfTimesNewRomanBold = GoEmbed("frontend/dist/assets/fonts/TimesNewRoman/TimesNewRoman-Bold.ttf")
	config.TtfTimesNewRomanBoldItalic = GoEmbed("frontend/dist/assets/fonts/TimesNewRoman/TimesNewRoman-BoldItalic.ttf")

	helpers.SetGlobalPOSiniVariable()

	ip, err := services.GetOutboundIP() // Get the local IP for display/address binding
	if err != nil {
		log.Println("Error: getting IP address: ", err)
	}
	log.Println("MY IP Address: ", ip)

	gateway, err := services.GetDefaultGateway()
	if err != nil {
		log.Println("Error: getting default gateway: ", err)
	}
	log.Println("MY Default Gateway: ", gateway)

	if isNetworkConnected() {
		err := api.CheckAppVersion()
		if err != nil {
			log.Println("error CheckAppVersion : ", err)
		}
	}

	// Create an instance of the app structure
	app := NewApp()

	go func() {
		for {
			time.Sleep(10 * time.Second)
			if config.IsLogin {
				internetAvailable := services.IsInternetAvailable() // Use the improved function
				config.Hasnet = internetAvailable                   // Update global status

				if config.Hasnet {
					config.ShowInternetGoneAlert = false
					if config.AppModeStatus == 2 { // if Force Offline Mode
						config.AppModeStatus = 1 // set Lite Offline Mode
						// Emit an event to notify the frontend
						if !config.ShowInternetOnAlert {
							config.ShowInternetOnAlert = true
							runtime.EventsEmit(appInstance.ctx, "netRestored", nil)
						}
						runtime.EventsEmit(appInstance.ctx, "netRestored", nil)
						fmt.Println("Network: Internet connection lost")
					}
				} else {
					config.ShowInternetOnAlert = false
					if config.AppModeStatus == 0 { // if Online Mode
						config.AppModeStatus = 2 // if Force Offline Mode
						// Emit an event to notify the frontend
						if !config.ShowInternetGoneAlert {
							config.ShowInternetGoneAlert = true
							runtime.EventsEmit(appInstance.ctx, "netLost", nil)
						}
						fmt.Println("Network: Internet connection lost")
					} else {
						config.AppModeStatus = 2
						runtime.EventsEmit(appInstance.ctx, "netStatus", map[string]interface{}{"app_mode": config.AppModeStatus})
					}

				}
			}
		}
	}()

	// Create application with options
	err = wails.Run(&options.App{
		Title: "Eresto Edge - V1.12.08.08.10",
		// Width:  1024,
		// Height: 768,

		// Set the initial window state to Maximised
		WindowStartState: options.Maximised,

		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.Startup,
		OnShutdown:       app.Shutdown,
		Bind: []interface{}{
			app,
		},
		EnumBind: []interface{}{},
	})

	if err != nil {
		log.Println("Error Wails Run Time :", err.Error())
	}
}

func isNetworkConnected() bool {

	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}
