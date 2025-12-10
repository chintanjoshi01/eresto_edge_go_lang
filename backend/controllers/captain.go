package controllers

import (
	"encoding/base64"
	"fmt"

	"github.com/skip2/go-qrcode"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/services"
)

func GetCaptainDetails(userId int) (models.CaptainUser, error) {
	captain, err := models.GetUserById(database.DB, userId)
	if err != nil {
		return captain, fmt.Errorf("Error getting user details: %v", err)
	}

	if !captain.IsConnected {
		ip, err := services.GetOutboundIP()
		if err != nil {
			return captain, fmt.Errorf("Error getting IP address: %v", err)
		}

		port := config.AppConfigInstance.Port //"50505"
		ssid := services.GetPOSWiFiSSID()
		password := services.GetPOSWiFiPassword(ssid)

		var data string
		if ssid != "" && password != "" {
			data = fmt.Sprintf("%s~%d~%d~%s~%s~%s~%s", ip, port, captain.Id, captain.UserName, captain.ShortName, ssid, password)
		} else {
			data = fmt.Sprintf("%s~%d~%d~%s~%s", ip, port, captain.Id, captain.UserName, captain.ShortName)
		}

		var png []byte
		png, err = qrcode.Encode(data, qrcode.Medium, 256)
		if err != nil {
			return captain, fmt.Errorf("error generating QR code: %v", err)
		}
		base64Img := base64.StdEncoding.EncodeToString(png)
		captain.QrImage = "data:image/png;base64," + base64Img
		captain.IPAddress = ip
		captain.Port = port
		captain.WifiSSID = ssid
		captain.WifiPWD = password
	}

	return captain, nil
}

func GetCaptainList() ([]models.CaptainUser, error) {
	captainList, err := models.FetchAllUsers(database.DB)

	if err != nil {
		return nil, fmt.Errorf("Error fetching users: %v", err)
	}

	return captainList, nil
}
