package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"eresto_pos/backend/config"
	"eresto_pos/backend/services"
	"eresto_pos/backend/utils"
)

// APIBaseURL is the base URL for the API
func CheckAppVersion() error {

	if config.AppConfigInstance.APP_VERSION != "4.0.0.0" {
		// Get Login Sync Data
		apiURL := config.AppConfigInstance.APIBaseURL + "chk_app_version_neo"
		requestBody := map[string]string{
			"product_id": config.AppConfigInstance.PRODUCT_ID,
			"cv":         config.AppConfigInstance.APP_VERSION,
		}

		sendToken := false
		responseMap := make(map[string]interface{})
		_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
		if err != nil {
			log.Println("Error SendHTTPRequest :", err)
			return fmt.Errorf("failed HTTP request: %v", err)
		}

		status, ok := responseMap["status"].(float64)
		if !ok || status != 1 {
			return fmt.Errorf("response status is not 1, message: %v", responseMap["message"])
		}

		if anyNewVersionVal, anyNewVersionOk := responseMap["new_ver"]; anyNewVersionOk && anyNewVersionVal != nil {

			anyNewVersion, ok := anyNewVersionVal.(float64)
			if !ok {
				log.Printf("WARNING: response 'anyNewVersion' field not found or not a float64., message: %v", responseMap["message"])
			} else if anyNewVersion == 1 {
				dataMap, ok := responseMap["data"].(map[string]interface{})
				if !ok {
					return fmt.Errorf("failed to parse response data")
				}
				config.AppVersionResponse = dataMap
			}

		}

		if forceVal, forceOk := responseMap["force"]; forceOk && forceVal != nil { // Check if "force" key exists and its value is not nil and is 9

			force, ok := forceVal.(float64)
			if !ok {
				return fmt.Errorf("WARNING: response 'force' field not found or not a float64., message: %v", responseMap["message"])
			}

			if force == 9 {
				appErrorMsg, ok := responseMap["message"].(string)
				if !ok {
					return fmt.Errorf("WARNING: response 'message' field not found or not a string.")
				}
				dataMap := map[string]interface{}{
					"force":       9,
					"version_msg": appErrorMsg,
				}
				log.Println("FATAL: Invalid App Version detected.")
				config.AppVersionResponse = dataMap
			}
		}
	}
	return nil
}

var CaptainVersionData []interface{}
var UsersData []interface{}
var RestoData map[string]interface{}
var PosDevicesData []interface{}
var LoginSyncData map[string]interface{}
var MenuData []interface{}
var TableData map[string]interface{}
var PromoDiscData []interface{}

func GetCaptainVersions() error {

	// Get User
	apiURL := config.AppConfigInstance.APIBaseURL + "get_cap_version_neo"
	requestBody := map[string]string{
		"product_id": config.AppConfigInstance.PRODUCT_ID,
		"cv":         config.AppConfigInstance.APP_VERSION,
	}
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
	if err != nil {
		log.Println("Error:", err)
		return fmt.Errorf("failed HTTP Request : %v", err)
	}

	status, _ := responseMap["status"].(float64)
	if status == 1 {
		dataArr, ok := responseMap["data"].([]interface{})
		if !ok {
			return fmt.Errorf("failed to parse response data")
		}
		jsonFile, err := json.MarshalIndent(dataArr, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal responseMap to JSON: %v", err)
		}
		folderPath := config.DataDirPaths.FilesPath
		filename := "version.json"
		filename = fmt.Sprintf("%d_%s", config.RestoId, filename)
		filePath := filepath.Join(folderPath, filename)
		if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create folder: %v", err)
		}
		file, err := os.Create(filePath)
		if err != nil {
			return fmt.Errorf("failed to create file: %v", err)
		}
		defer file.Close()
		_, err = file.Write(jsonFile)
		if err != nil {
			return fmt.Errorf("failed to write JSON to file: %v", err)
		}
		CaptainVersionData = dataArr
	} else {
		CaptainVersionData = nil
	}
	return nil

}

func GetUsers() error {

	// Get User
	apiURL := config.AppConfigInstance.APIBaseURL + "get_users"
	requestBody := (map[string]int{"au": 1})
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
	if err != nil {
		log.Println("Error:", err)
		return fmt.Errorf("failed HTTP Request : %v", err)
	}

	status, _ := responseMap["status"].(float64)
	if status == 1 {
		dataArr, ok := responseMap["data"].([]interface{})
		if !ok {
			return fmt.Errorf("failed to parse response data")
		}
		jsonFile, err := json.MarshalIndent(dataArr, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal responseMap to JSON: %v", err)
		}
		folderPath := config.DataDirPaths.FilesPath
		filename := "users.json"
		filename = fmt.Sprintf("%d_%s", config.RestoId, filename)
		filePath := filepath.Join(folderPath, filename)
		if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create folder: %v", err)
		}
		file, err := os.Create(filePath)
		if err != nil {
			return fmt.Errorf("failed to create file: %v", err)
		}
		defer file.Close()
		_, err = file.Write(jsonFile)
		if err != nil {
			return fmt.Errorf("failed to write JSON to file: %v", err)
		}
		UsersData = dataArr
	} else {
		UsersData = nil
	}
	return nil

}

func Get_pos_devices() error {
	PosDevicesData = nil
	// Get POS Table
	apiURL := config.AppConfigInstance.APIBaseURL + "get_pos_devices"
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("GET", apiURL, nil, sendToken, &responseMap)
	if err != nil {
		return fmt.Errorf("failed HTTP Request : %v", err)
	}

	status, _ := responseMap["status"].(float64)
	if status == 1 {
		dataArr, ok := responseMap["data"].([]interface{})
		if !ok {
			return fmt.Errorf("failed to parse response data")
		}
		// Save the responseMap as a JSON file
		jsonFile, err := json.MarshalIndent(responseMap["data"], "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal responseMap to JSON: %v", err)
		}

		// Define the folder path and file name
		folderPath := config.DataDirPaths.FilesPath
		filename := "pos_devices.json"
		filename = fmt.Sprintf("%d_%s", config.RestoId, filename)
		filePath := filepath.Join(folderPath, filename)

		// Create the folder if it doesn't exist
		if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create folder: %v", err)
		}

		// Write the JSON to the specified file path
		file, err := os.Create(filePath)
		if err != nil {
			return fmt.Errorf("failed to create file: %v", err)
		}
		defer file.Close()

		_, err = file.Write(jsonFile)
		if err != nil {
			return fmt.Errorf("failed to write JSON to file: %v", err)
		}
		PosDevicesData = dataArr
	}
	return nil
}

func Get_Resto_Profile() error {

	// Get Login Sync Data
	apiURL := config.AppConfigInstance.APIBaseURL + "get_login_sync_data"
	syncReq := "resto_profile"
	requestBody := map[string]string{
		"sync_req": syncReq,
	}

	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
	if err != nil {
		return fmt.Errorf("failed HTTP Request : %v", err)
	}

	status, ok := responseMap["status"].(float64)
	if !ok || status != 1 {
		return fmt.Errorf("response status is not 1, message: %v", responseMap["message"])
	}

	dataArr, ok := responseMap["data"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("failed to parse response data")
	}

	// Save the responseMap as a JSON file
	jsonFile, err := json.MarshalIndent(dataArr, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal responseMap to JSON: %v", err)
	}

	// Write the JSON to a file named "response_login_sync.json"
	filename := syncReq + ".json"
	filename = fmt.Sprintf("%d_%s", config.RestoId, filename)
	// Define the folder path and file name
	folderPath := config.DataDirPaths.FilesPath
	filePath := filepath.Join(folderPath, filename)

	// Create the folder if it doesn't exist
	if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create folder: %v", err)
	}

	// Write the JSON to the specified file path
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	// Write the JSON to the file
	_, err = file.Write(jsonFile)
	if err != nil {
		return err
	}

	// Extract the "resto_profile" data from the response map
	restoProfileData, ok := dataArr["resto_profile"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("failed to parse resto_profile data")
	}

	// Fetch the cust_order_limit and convert it to a string
	if val, exists := restoProfileData["cust_order_limit"]; exists {
		config.CustOrderMinute = utils.ToInt(val) // Convert to string
	}

	RestoData = dataArr
	return nil
}

func Get_Login_Sync_Data(syncReq string) error {

	// Get Login Sync Data
	apiURL := config.AppConfigInstance.APIBaseURL + "get_login_sync_data"
	requestBody := map[string]string{
		"sync_req": syncReq,
	}
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
	if err != nil {
		log.Println("SendHTTPRequest Get_Login_Sync_Data Error:", err.Error())
		return fmt.Errorf("failed HTTP Request : %v", err)
	}

	status, ok := responseMap["status"].(float64)
	if !ok || status != 1 {
		return fmt.Errorf("response status is not 1, message: %v", responseMap["message"])
	}

	dataArr, ok := responseMap["data"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("failed to parse response data")
	}
	LoginSyncData = dataArr
	return nil
}

func GETOMSMenuNeo() error {
	// Get OMS Menu
	apiURL := config.AppConfigInstance.APIBaseURL + "get_oms_menu_pos"
	requestBody := bytes.NewBuffer([]byte(`{}`))
	sendToken := true
	responseMap := make(map[string]interface{})

	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
	if err != nil {
		return fmt.Errorf("failed HTTP Request: %v", err)
	}

	status, ok := responseMap["status"].(float64)
	if !ok || status != 1 {
		return fmt.Errorf("response status is not 1, message: %v", responseMap["message"])
	}

	// Convert the raw response to JSON, then unmarshal it into InputData
	responseJSONData, err := json.Marshal(responseMap["data"])
	if err != nil {
		return fmt.Errorf("failed to marshal response to JSON: %v", err)
	}

	var inputData []utils.InputMenuCategory
	if err := json.Unmarshal(responseJSONData, &inputData); err != nil {
		return fmt.Errorf("error parsing JSON into InputData: %v", err)
	}

	// Transform the data
	transformedData := utils.TransformOMSMenuArray(inputData)

	// Sort the transformed data by item_cat_id
	sort.Slice(transformedData, func(i, j int) bool {
		return transformedData[i].ItemCatID < transformedData[j].ItemCatID
	})

	// Marshal the transformed data to JSON
	jsonFile, err := json.MarshalIndent(transformedData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal transformedData to JSON: %v", err)
	}

	// Define the folder path and file name
	folderPath := config.DataDirPaths.FilesPath
	filename := fmt.Sprintf("%d_menu.json", config.RestoId)
	filePath := filepath.Join(folderPath, filename)

	// Create the folder if it doesn't exist
	if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create folder: %v", err)
	}

	// Write the JSON to the specified file path
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	_, err = file.Write(jsonFile)
	if err != nil {
		return fmt.Errorf("failed to write JSON to file: %v", err)
	}

	// Update global MenuData with transformed data
	MenuData = make([]interface{}, len(transformedData))
	for i, v := range transformedData {
		MenuData[i] = v
	}

	return nil
}

func GetTables() error {

	// Get POS Table New
	apiURL := config.AppConfigInstance.APIBaseURL + "get_pos_tables_new"
	requestBody := bytes.NewBuffer([]byte(`{}`))
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
	if err != nil {
		return fmt.Errorf("failed HTTP Request : %v", err)
	}

	status, ok := responseMap["status"].(float64)
	if !ok || status != 1 {
		return fmt.Errorf("response status is not 1, message: %v", responseMap["message"])
	}

	data, ok := responseMap["data"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("failed to parse response data")
	}

	tabSections, ok := data["tab_sections"].([]interface{})
	if !ok {
		return fmt.Errorf("failed to parse tab_sections")
	}

	tables, ok := data["tables"].([]interface{})
	if !ok {
		return fmt.Errorf("failed to parse tables")
	}

	// Create a new map to hold the modified data
	output := map[string]interface{}{
		"tab_sections": tabSections,
		"tables":       tables,
	}

	// Save the output as a JSON file
	jsonFile, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal output to JSON: %v", err)
	}

	// Define the folder path and file name
	folderPath := config.DataDirPaths.FilesPath
	filename := fmt.Sprintf("%d_new_tables.json", config.RestoId)
	filePath := filepath.Join(folderPath, filename)

	// Create the folder if it doesn't exist
	if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create folder: %v", err)
	}

	// Write the JSON to the specified file path
	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer file.Close()

	_, err = file.Write(jsonFile)
	if err != nil {
		return fmt.Errorf("failed to write JSON to file: %v", err)
	}

	// Store the tables data in the global variable
	TableData = output

	return nil
}

func Get_promo_disc() error {

	// Get Promo Discount
	apiURL := config.AppConfigInstance.APIBaseURL + "get_promo_disc"
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("GET", apiURL, nil, sendToken, &responseMap)
	if err != nil {
		return fmt.Errorf("failed HTTP Request : %v", err)
	}

	status, _ := responseMap["status"].(float64)

	if status == 1 {
		dataArr, ok := responseMap["data"].([]interface{})
		if !ok {
			return fmt.Errorf("failed to parse response data")
		}
		// Save the responseMap as a JSON file
		jsonFile, err := json.MarshalIndent(dataArr, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal responseMap to JSON: %v", err)
		}

		// Define the folder path and file name
		folderPath := config.DataDirPaths.FilesPath
		filename := "promo_disc.json"
		filename = fmt.Sprintf("%d_%s", config.RestoId, filename)
		filePath := filepath.Join(folderPath, filename)

		// Create the folder if it doesn't exist
		if err := os.MkdirAll(folderPath, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create folder: %v", err)
		}

		// Write the JSON to the specified file path
		file, err := os.Create(filePath)
		if err != nil {
			return fmt.Errorf("failed to create file: %v", err)
		}
		defer file.Close()

		_, err = file.Write(jsonFile)
		if err != nil {
			return fmt.Errorf("failed to write JSON to file: %v", err)
		}

		PromoDiscData = dataArr
	}

	return nil
}

func GenerateWailsLoginToken() (string, error) {
	requestPayload := map[string]int{
		"user_id": config.UserId,
		"pos_id":  config.POSID,
	}

	// Get Invoice List
	apiURL := config.AppConfigInstance.APIBaseURL + "gen_wails_login_token"
	sendToken := true
	responseMap := make(map[string]interface{})
	_, err := services.SendHTTPRequest("POST", apiURL, requestPayload, sendToken, &responseMap)
	if err != nil {
		return "", fmt.Errorf("failed HTTP Request : %s", err)
	}

	status, ok := responseMap["status"].(float64)
	if !ok || status != 1 {
		return "", fmt.Errorf("response status is not 1, message: %v", responseMap["message"])
	}

	if status == 0 {
		errMsg := responseMap["message"].(string)
		log.Printf("Laravel API call for token generation returned an error: %s", errMsg)
		return "", fmt.Errorf("laravel API call for token generation returned an error: %v", ok)
	} else {
		dataArr, ok := responseMap["data"].(map[string]interface{})
		if !ok {
			log.Println("API response 'data' field is not a map or is missing.", ok)
			return "", fmt.Errorf("API response 'data' field is not a map or is missing. %v", ok)
		}

		// Now, try to extract the "token" string from the `dataMap`.
		tokenStr, ok := dataArr["token"].(string)
		if !ok {
			log.Printf("API response 'token' value is not a string or is empty: %v", ok)
			return "", fmt.Errorf("API response 'token' value is not a string or is empty: %v", ok)
		}

		finalRedirectURL := fmt.Sprintf("%s/wails-login?token=%s", config.AppConfigInstance.WEBURL, tokenStr)

		return finalRedirectURL, nil
	}
}
