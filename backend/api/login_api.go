package api

import (
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/helpers"
	"eresto_pos/backend/services"
	"eresto_pos/backend/utils"
)

func StoreCredentials(username, password string, restoId float64) error {
	// Get the current time in a preferred format
	currentTime := time.Now().Format("2006-01-02 15:04:05")

	// Format the new data entry with current time
	newData := fmt.Sprintf("%0.f~%s~%s~%s", restoId, username, password, currentTime)

	// Open the file in read mode to check existing content
	content, err := os.ReadFile(config.JSRTFilePath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to read file: %v", err) // Return error if it's not a "file not found" error
	}

	// Convert content to string for easier manipulation
	contentStr := string(content)

	// Prepare the data string to check (without the time)
	dataToCheck := fmt.Sprintf("%0.f~%s~%s", restoId, username, password)

	// Split the file content by comma to get individual entries
	entries := strings.Split(contentStr, ",")

	// Check if any entry matches the new data (excluding time)
	for _, entry := range entries {
		// Split each entry by '~' and ignore the last part (time)
		parts := strings.Split(entry, "~")
		if len(parts) >= 3 {
			existingData := strings.Join(parts[:3], "~")
			if existingData == dataToCheck {
				return nil // Data already exists, no need to append
			}
		}
	}

	// Open the file in append mode, create if not exists
	file, err := os.OpenFile(config.JSRTFilePath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	// Append new data with a comma separator if the file is not empty
	if len(content) > 0 {
		newData = "," + newData // Prepend comma if adding to existing content
	}

	// Write (append) the new data
	_, err = file.WriteString(newData)
	if err != nil {
		return fmt.Errorf("failed to write to file: %v", err)
	}
	return nil
}

func CheckLocalCredentials(username, password string) config.SendResponse {
	file, err := os.Open(config.JSRTFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("Error: JSRT file not found at %s: %v", config.JSRTFilePath, err) // Use Printf for context
			return config.SendResponse{Success: false, Data: nil, Message: "Local credential file not found.", Error: err}
		}
		log.Printf("Error opening JSRT file at %s: %v", config.JSRTFilePath, err)
		return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Failed to open local credential file: %v", err), Error: err}
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Error reading JSRT file: %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Failed to read local credential file: %v", err), Error: err}
	}

	// Split the file content by comma to get individual credential entries
	entries := strings.Split(string(content), ",")
	for _, entry := range entries {
		parts := strings.Split(entry, "~")
		// Your file format: restoId~username~password~somethingElse
		if len(parts) != 4 {
			log.Printf("Skipping malformed credential entry: '%s' (expected 4 parts, got %d)", entry, len(parts))
			continue // Skip if the entry does not have exactly 4 parts
		}
		storedRestoIdStr, storedUsername, storedPassword := parts[0], parts[1], parts[2]

		if username == storedUsername && password == storedPassword {
			// Credentials match, proceed with login setup

			// 1. Parse restoId
			var restoID int
			restoID, err = strconv.Atoi(storedRestoIdStr)
			if err != nil {
				log.Printf("Error converting stored restoId '%s' to int: %v", storedRestoIdStr, err)
				return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Invalid Resto ID format in local file: %v", err), Error: err}
			}
			config.RestoId = restoID
			config.UserName = storedUsername // Store the username from the file

			fmt.Printf("Local credentials valid for RestoID %d \n", config.RestoId)

			// 2. Create data directory
			_, err = helpers.CreateDataDirectoryByResto(strconv.Itoa(config.RestoId))
			if err != nil {
				log.Printf("Error creating data directory for RestoID %d: %v", config.RestoId, err)
				return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Failed to create data directory: %v", err), Error: fmt.Errorf("failed to create data directory: %v", err)}
			}

			// 3. Get local saved login response
			fmt.Println("Start call GetLocalSavedLoginResponse", config.RespBodyJsonFile)
			response, err := helpers.GetLocalSavedLoginResponse(config.RespBodyJsonFile)
			if err != nil {
				log.Printf("Error getting local saved login response from %s: %v", config.RespBodyJsonFile, err)
				// IMPORTANT: Ensure GetLocalSavedLoginResponse returns a non-nil map or handle it.
				// If it returns nil, the subsequent checks will panic.
				return config.SendResponse{Success: false, Data: nil, Message: "Error getting saved Login Response: " + err.Error(), Error: err}
			}

			// --- CRITICAL SECTION: Safeguarding map access and type assertions ---
			// Helper function for safer map access and type assertion
			getMapValue := func(m map[string]interface{}, key string) (interface{}, error) {
				val, ok := m[key]
				if !ok {
					return nil, fmt.Errorf("key '%s' not found in login response", key)
				}
				return val, nil
			}

			// restoType
			restoType, err := getMapValue(response, "resto_type")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			config.RestoType = utils.ToInt(restoType)

			// IsDayClose
			isDayCloseVal, err := getMapValue(response, "is_day_close")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			if isDayCloseFloat, ok := isDayCloseVal.(float64); ok {
				config.IsDayClose = int(isDayCloseFloat)
			} else {
				return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Invalid type for 'is_day_close': expected float64, got %T", isDayCloseVal), Error: fmt.Errorf("type error")}
			}

			// OMSDate

			if config.IsDayClose == 0 {
				currentTime := time.Now()

				// Format the current time to "YYYY-MM-DD"
				// Go's time formatting uses a reference date (Mon Jan 2 15:04:05 MST 2006)
				// to define the format.
				// YYYY = 2006
				// MM   = 01 (for January)
				// DD   = 02 (for the 2nd)
				formattedDate := currentTime.Format("2006-01-02")

				config.OMSDate = formattedDate
			} else {
				omsDateVal, err := getMapValue(response, "oms_date")
				if err != nil {
					return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
				}
				if omsDateStr, ok := omsDateVal.(string); ok {
					config.OMSDate = omsDateStr
				} else {
					return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Invalid type for 'oms_date': expected string, got %T", omsDateVal), Error: fmt.Errorf("type error")}
				}
			}

			// UserName (using the one from saved response, overwriting the one from JSRT file if different)
			userNameVal, err := getMapValue(response, "user_name")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			if userNameStr, ok := userNameVal.(string); ok {
				config.UserName = userNameStr
			} else {
				return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Invalid type for 'user_name': expected string, got %T", userNameVal), Error: fmt.Errorf("type error")}
			}

			// RestoId (from saved response, potentially overwriting the one from JSRT file)
			restoIdVal, err := getMapValue(response, "resto_id")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			// JSON unmarshals numbers to float64 by default if target is interface{}
			if restoIdFloat, ok := restoIdVal.(float64); ok {
				config.RestoId = int(restoIdFloat)
			} else {
				return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Invalid type for 'resto_id': expected float64, got %T", restoIdVal), Error: fmt.Errorf("type error")}
			}

			posStatusVal, err := getMapValue(response, "pos")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			// utils.ToInt should handle various numeric types, but ensure it's robust
			POSStatus := utils.ToInt(posStatusVal)
			if POSStatus == 0 {
				log.Println("ERROR : POS=0 in response_body file thats give customers error while login")
				return config.SendResponse{Success: false, Data: nil, Message: "This device may no longer be authorized. Please connect to the internet to verify status or contact your manager.", Error: fmt.Errorf("type error")}
			}

			// POSID
			posIdVal, err := getMapValue(response, "pos_id")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			// utils.ToInt should handle various numeric types, but ensure it's robust
			config.POSID = utils.ToInt(posIdVal)

			// MOP
			mopVal, err := getMapValue(response, "mop")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			config.MOP = utils.ToInt(mopVal)

			// ApiToken
			apiTokenVal, err := getMapValue(response, "token")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			config.ApiToken = utils.ToString(apiTokenVal)

			// Lisn
			tempLisnVal, err := getMapValue(response, "lisn")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}

			// MOP
			runnningPOSVal, err := getMapValue(response, "no_of_running_pos")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			config.RunningPOS = utils.ToInt(runnningPOSVal)

			// MOP
			noOfMaxPOSVal, err := getMapValue(response, "no_of_pos")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			config.NoOfMaxPOS = utils.ToInt(noOfMaxPOSVal)

			// isDT
			isDTVal, err := getMapValue(response, "isdt")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			config.IsDT = utils.ToInt(isDTVal)

			// TAT
			tatVal, err := getMapValue(response, "tat")
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
			}
			config.TATMinutes = utils.ToInt(tatVal)

			var tempLisn float64
			if lisnFloat, ok := tempLisnVal.(float64); ok {
				tempLisn = lisnFloat
			} else {
				return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Invalid type for 'lisn': expected float64, got %T", tempLisnVal), Error: fmt.Errorf("type error")}
			}
			fmt.Println("Latest lisn after login:", tempLisn)
			config.LatestLisn = tempLisn + 1.0
			// --- END CRITICAL SECTION ---

			// Save to SQLite database
			err = database.InitDB(config.DBconfigInstance.DbPath)
			if err != nil {
				return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to initialize database: %v", err)}
			}

			pendingData, _ := models.CountLocalPendingData(database.DB)
			//fmt.Println("pendingData : ", pendingData)

			pendingInvoices := 0
			pendingTables := 0
			if pendingData.PendingCollectionCount != 0 || pendingData.RunningInvoicesCount != 0 {
				log.Println("Pending data found, skipping menu and new tables storage.")
				pendingInvoices = pendingData.PendingCollectionCount
				pendingTables = pendingData.RunningInvoicesCount
			}

			data := map[string]interface{}{
				"login_mode":       1,
				"resto_id":         config.RestoId,
				"resto_type":       config.RestoType,
				"oms_date":         config.OMSDate,
				"user_name":        config.UserName,
				"is_day_close":     config.IsDayClose,
				"login_time":       time.Now(),
				"pos_id":           config.POSID,
				"mop":              config.MOP,
				"api_token":        config.ApiToken,
				"pending_invoices": pendingInvoices,
				"pending_tables":   pendingTables,
				"no_of_max_pos":    config.NoOfMaxPOS,
				"running_pos":      config.RunningPOS,
			}

			return config.SendResponse{Success: true, Data: data, Message: "Local credentials valid and login data loaded.", Error: nil}
		}
	}

	return config.SendResponse{Success: false, Data: nil, Message: "Credentials not found or not valid in local file.", Error: nil}
}

type LogoutRequest struct {
	PID int `json:"pos_id"`
}

func Logout(posId int) error {

	// Get Logout POS
	apiURL := config.AppConfigInstance.APIBaseURL + "logout_pos"
	reqPayload := LogoutRequest{
		PID: posId,
	}
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("POST", apiURL, reqPayload, sendToken, &responseMap)
	if err != nil {
		log.Println("Error:", err)
		return fmt.Errorf("failed HTTP Request logout time: %v", err)
	}

	status, _ := responseMap["status"].(float64)
	if status == 1 {
	}

	return nil
}

func FreePOS(pos_id int) (string, error) {

	// Get Free POS
	apiURL := config.AppConfigInstance.APIBaseURL + "free_pos"
	requestBody := map[string]int{
		"pos_id": pos_id,
	}
	sendToken := true
	var responseFreePOS struct {
		Status  int         `json:"status"`
		Data    interface{} `json:"data"`
		Message string      `json:"message"`
	}
	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseFreePOS)
	if err != nil {
		log.Println("Error:", err)
		return "", fmt.Errorf("failed HTTP Request : %v", err)
	}

	if responseFreePOS.Status != 1 {
		return "", fmt.Errorf("API request failed: %s", responseFreePOS.Message)
	}

	return responseFreePOS.Message, nil
}

type LastSyncDataResponse struct {
	Status  int    `json:"status"`
	Data    []POS  `json:"data"`
	Message string `json:"message"`
}

type POS struct {
	ID       int    `json:"id"`
	POSName  string `json:"pos_name"`
	ROC      int    `json:"roc"`
	LastSync string `json:"last_sync"`
}

func CheckPOSID(posID int) (bool, error) {

	// Get POS Last Sync Data
	apiURL := config.AppConfigInstance.APIBaseURL + "get_pos_last_sync_data"
	sendToken := true
	var responseMap LastSyncDataResponse
	_, err := services.SendHTTPRequest("GET", apiURL, nil, sendToken, &responseMap)
	if err != nil {
		log.Println("Error:", err)
		return false, fmt.Errorf("failed HTTP Request : %v", err)
	}

	if len(responseMap.Data) > 0 && responseMap.Data[0].ID == posID {
		return true, nil
	}

	return false, nil
}
