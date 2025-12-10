package controllers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"eresto_pos/backend/api"
	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/helpers"
	"eresto_pos/backend/services"
	"eresto_pos/backend/utils"
)

// LoginProcess handles the login process for the application.
func LoginProcess(username, password string) config.SendResponse {
	if !config.Hasnet && !services.IsInternetAvailable() {
		config.Hasnet = false
		// If no internet connection, fall back to local credentials check
		log.Println("No Internet Connection after offline login start")
		return api.CheckLocalCredentials(username, password)
	}

	apiUrl := config.AppConfigInstance.APIBaseURL + "pos_login"
	imei := utils.GetDeviceId()
	//log.Println("Device IMEI: ", imei)
	requestBody := map[string]string{
		"user_name":  username,
		"password":   password,
		"cv":         config.AppConfigInstance.APP_VERSION,
		"IMEI":       imei,
		"product_id": config.AppConfigInstance.PRODUCT_ID,
		"tsf":        "1",
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to marshal JSON: %v", err)}
	}

	log.Println("Login apiUrl: ", apiUrl)
	req, err := http.NewRequest("POST", apiUrl, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Println("login api NewRequest error after call CheckLocalCredentials")
		return api.CheckLocalCredentials(username, password)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		// Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		if err, ok := err.(net.Error); ok && err.Timeout() {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("request timed out: %v", err)}
		}
		log.Println("login api time error after call CheckLocalCredentials")
		return api.CheckLocalCredentials(username, password)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Println("login api resposne status error after call CheckLocalCredentials")
		// HTTP status code is not OK, check local file
		return api.CheckLocalCredentials(username, password)
	}

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to read response body: %v", err)}
	}

	var responseMap map[string]interface{}
	if err := json.Unmarshal(responseBody, &responseMap); err != nil {
		return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to unmarshal JSON response: %v", err)}
	}

	if status, ok := responseMap["status"].(float64); ok && status == 1 {
		//log.Printf("Login successful with status: %v, data: %v", status, responseMap["data"])
		// Check if 'data' field exists and is a map
		if _, ok := responseMap["data"]; !ok {
			fmt.Println("Error: 'data' field not found in response")
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("invalid response format: %v", responseMap)}
		}

		data, ok := responseMap["data"].(map[string]interface{})
		if !ok {
			fmt.Println("Error: 'data' field is not a map", ok)
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("invalid response format: %v", ok)}
		}

		config.OMSDate = data["oms_date"].(string)
		config.UserId = utils.ToInt(data["user_id"].(float64))
		config.UserName = data["user_name"].(string)
		config.RestoId = int(data["resto_id"].(float64))
		config.IsDayClose = int(data["is_day_close"].(float64))

		_, err := helpers.CreateDataDirectoryByResto(strconv.Itoa(config.RestoId))
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to create data directory: %v", err)}
		}

		if err := api.StoreCredentials(username, password, data["resto_id"].(float64)); err != nil {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to store credentials: %v", err)}
		}

		if err := helpers.SaveResponseBody(data); err != nil {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to save response body: %v", err)}
		}

		// Save to SQLite database
		err = database.InitDB(config.DBconfigInstance.DbPath)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to initialize database: %v", err)}
		}
		//defer database.database.Close()

		err = database.CreateTable(database.DB)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to CreateTable: %v", err)}
		}

		err = models.InsertUserInfoData(database.DB, data)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to insert User Info data: %v", err)}
		}

		config.POSID = utils.ToInt(data["pos_id"])
		config.MOP = utils.ToInt(data["mop"])
		config.ApiToken = utils.ToString(data["token"])
		config.RestoType = utils.ToInt(data["resto_type"])
		config.RunningPOS = utils.ToInt(data["no_of_running_pos"])
		config.NoOfMaxPOS = utils.ToInt(data["no_of_pos"])
		config.IsDT = utils.ToInt(data["isdt"])

		if upiQRCURLVal, ok := data["upi_qrc_url"]; ok {
			if upiQRCURL, isString := upiQRCURLVal.(string); isString && upiQRCURL != "" {
				log.Println("DEBUG: UPI QR code URL provided:", upiQRCURL)
				config.UPIQRCIMGPath = ""
				_, upiQRCImagePath, err := helpers.DownloadUPIQRCImage(upiQRCURL)
				if err != nil {
					log.Println("ERROR: downloading UPI QR code image: ", err)
				} else {
					config.UPIQRCIMGPath = upiQRCImagePath
					log.Println("DEBUG: UPI QR code image downloaded successfully:", config.UPIQRCIMGPath)
				}
			} else {
				config.UPIQRCIMGPath = "" // Ensure path is cleared if URL is invalid/empty/nil
				log.Println("DEBUG: No valid (non-empty string) UPI QR code URL provided or it was null/empty.")
			}
		} else {
			config.UPIQRCIMGPath = "" // Ensure path is cleared if key is missing
			log.Println("DEBUG: 'upi_qrc_url' key not found in data. No QR code URL to process.")
		}

		err = models.UpdateUserUPIQR(database.DB, config.UPIQRCIMGPath)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("failed to update User Info UPI QR: %v", err)}
		}

		tatVal, ok := data["tat"]
		if ok {
			config.TATMinutes = utils.ToInt(tatVal)
		} else {
			config.TATMinutes = 0
			log.Println("WARNING: 'tat' key not found in data. config.TATMinutes defaulted to 0.")
		}

		if config.TATMinutes == 0 && tatVal != nil && tatVal != 0 {
			log.Printf("DEBUG: 'tat' key found but converted to 0. Original value: %v (type: %T)", tatVal, tatVal)
		}

		log.Println("DEBUG: POS ID:", config.POSID, "MOP:", config.MOP)

		PosMode := false

		if config.POSID == 0 && config.MOP == 2 {
			PosMode = true
		}

		tempLisn, err := helpers.LisnTokenFromFile(config.RespBodyJsonFile)
		if err == nil {
			log.Println("Latest lisn after login:", tempLisn)
			config.LatestLisn = tempLisn + 1.0
		} else {
			log.Println("Error in reading lisn from response_body.json", err)
		}
		// You can now use PosMode for further logic
		//log.Printf("POS Mode: %v\n", PosMode)

		var wg sync.WaitGroup
		var mu sync.Mutex
		var hasError bool

		// Helper function to run a task and handle errors
		runTask := func(name string, task func() error) {
			defer wg.Done()
			if err := task(); err != nil {
				mu.Lock()
				defer mu.Unlock()
				hasError = true
				log.Printf("Error obtaining %s: %v\n", name, err)
			} else {
				log.Printf("Successfully obtained %s\n", name)
			}
		}

		var numAPICalls int
		var loginSyncReqs string = ""
		fmt.Printf("=========Running API calls for %v mode...\n", PosMode)
		if PosMode {
			numAPICalls = 5 //4
			loginSyncReqs = "invoice_settings"
		} else {
			numAPICalls = 8
			loginSyncReqs = "invoice_settings,oms_user,rcpt_channels,kitchen_cat"
		}

		wg.Add(numAPICalls) // Number of API calls

		go runTask("cap_version", api.GetCaptainVersions)
		go runTask("user_settings", api.GetUsers)
		go runTask("get_pos_devices", api.Get_pos_devices)
		go runTask("resto_profile", api.Get_Resto_Profile)
		go runTask("get_login_sync_data", func() error { return api.Get_Login_Sync_Data(loginSyncReqs) })

		if !PosMode {
			// Running API calls as goroutines
			go runTask("menu", api.GETOMSMenuNeo) //api.GET_menu
			go runTask("tables", api.GetTables)
			go runTask("promo_disc", api.Get_promo_disc)
		}

		wg.Wait() // Wait for all goroutines to finish

		pendingInvoices := 0
		pendingTables := 0
		restoProggress := 1

		if hasError {
			log.Println("ERROR: one or more tasks failed during login process")
			return config.SendResponse{Success: false, Data: nil, Error: fmt.Errorf("one or more tasks failed during login process")}
		} else {

			mods, err := models.GetRestoMods(database.DB)
			if err != nil {
				log.Println("Error GetMods:", err)
			}

			models.ClearPreCheckForPendingData(database.DB)
			if err := models.StoreInoviceSettingsinDB(database.DB, api.LoginSyncData); err != nil {
				log.Printf("failed to store data in database: %v\n", err)
			}

			if !PosMode {
				if err := models.StoreOmsUserInDatabase(database.DB, api.LoginSyncData); err != nil {
					log.Printf("failed to store data in database: %v\n", err)
				}
				if err := models.StoreKichenCategoryInDatabase(database.DB, api.LoginSyncData); err != nil {
					log.Printf("failed to store kitchen Category data in database: %v\n", err)
				}
				if err := models.StoreRcptChannelsInDatabase(database.DB, api.LoginSyncData); err != nil {
					log.Printf("failed to store data in database: %v\n", err)
				}

				if utils.FindInArrayInt(mods, 8) {
					if err := models.StorePromoDiscInDatabase(database.DB, api.PromoDiscData); err != nil {
						log.Printf("failed to store promo_disc data in database: %v\n", err)
					}
				}
				fmt.Println("api.MenuData: ", api.MenuData)
				if err := models.StoreMenuInDatabase(database.DB, api.MenuData); err != nil {
					log.Printf("failed to store menu data in database: %v\n", err)
				}

				pendingData, _ := models.CountLocalPendingData(database.DB)
				if pendingData.PendingCollectionCount != 0 || pendingData.RunningInvoicesCount != 0 {
					log.Println("Pending data found, skipping menu and new tables storage.")
					pendingInvoices = pendingData.PendingCollectionCount
					pendingTables = pendingData.RunningInvoicesCount
				} else {
					models.ClearPostCheckForPendingData(database.DB)
					if err := models.StoreNewTablesInDatabase(database.DB, api.TableData); err != nil {
						log.Printf("failed to store new tables data in database: %v\n", err)
					}
				}

			}

			if err := models.StorePOSDevicesInDatabase(database.DB, api.PosDevicesData); err != nil {
				log.Printf("failed to store pos_devices data in database: %v\n", err)
			}
			if err := models.StoreRestoProfileInDatabase(database.DB, api.RestoData); err != nil {
				log.Printf("failed to store resto profile data in database: %v\n", err)
			}

			if err := models.StoreCaptainVersionInDatabase(database.DB, api.CaptainVersionData); err != nil {
				log.Printf("failed to store cap_version data in database: %v\n", err)
			}

			restoProfileData, exists := api.RestoData["resto_profile"].(map[string]interface{})
			if !exists {
				log.Printf("failed to resto_profile data not found: %v\n", exists)
			}

			config.RestoName = utils.ToString(restoProfileData["resto_name"])
			if err := models.StoreUsers(database.DB, api.UsersData); err != nil {
				log.Printf("failed to store users data in database: %v", err)
			}
		}

		posId, pos, mop, err := GetPosID(database.DB, config.UserId)
		if err != nil {
			log.Println("Error in getting pos id", err)
		}

		var loginMode = 1 //LoginMode 1 means normal dashboard redirect and 0 means pos not added
		if posId != 0 && pos == 1 && mop == 2 {

		} else if posId == 0 && pos == 0 {
			log.Println("No pos id found")
			if mop == 2 {
				loginMode = 0
			} else {
				return config.SendResponse{Success: false, Data: data, Message: "POS Limit Exceeded !!", Error: nil}
			}
		} else if posId != 0 && pos == 0 {
			return config.SendResponse{Success: false, Data: data, Message: "POS Limit Exceeded !!", Error: nil}
		}

		data = map[string]interface{}{
			"login_mode": loginMode,
			"resto_id":   config.RestoId,
			"resto_type": config.RestoType,
			"oms_date":   config.OMSDate,
			"user_name":  config.UserName,
			//"resto_name":       config.RestoName,
			"is_day_close":     config.IsDayClose,
			"login_time":       time.Now(),
			"pos_id":           config.POSID,
			"mop":              config.MOP,
			"api_token":        config.ApiToken,
			"pending_invoices": pendingInvoices,
			"pending_tables":   pendingTables,
			"no_of_max_pos":    config.NoOfMaxPOS,
			"running_pos":      config.RunningPOS,
			"resto_progress":   restoProggress,
		}

		return config.SendResponse{Success: true, Data: data, Message: "Login successful", Error: nil}
	} else {
		return config.SendResponse{Success: false, Data: nil, Message: responseMap["message"].(string), Error: fmt.Errorf("login failed with status: %v, message: %v", responseMap["status"], responseMap["message"])}
	}
}

// GetPosID retrieves the pos_id from the user_info table for a given user_id.
func GetPosID(db *sql.DB, userID int) (int, int, int, error) {
	var posID int
	var pos int
	var mop int
	query := "SELECT pos_id,pos,mop FROM user_info WHERE user_id = ?"
	err := db.QueryRow(query, userID).Scan(&posID, &pos, &mop)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, 0, 0, fmt.Errorf("no user found with user_id %d", userID)
		}
		return 0, 0, 0, fmt.Errorf("failed to execute query: %v", err)
	}
	return posID, pos, mop, nil
}

func ClearPendingInvoices() error {
	if config.AppModeStatus != 2 && api.MenuData != nil {
		models.ClearPostCheckForPendingData(database.DB)
		if err := models.StoreMenuInDatabase(database.DB, api.MenuData); err != nil {
			return fmt.Errorf("failed to store menu data in database: %v", err)

		}
		if err := models.StoreNewTablesInDatabase(database.DB, api.TableData); err != nil {
			return fmt.Errorf("failed to store new tables data in database: %v", err)
		}
	} else {
		models.ResetPendingOrderData(database.DB)
	}
	return nil
}
