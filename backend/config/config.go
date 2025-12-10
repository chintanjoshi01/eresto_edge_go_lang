package config

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

type AppConfig struct {
	Env         string `json:"env"`
	Port        int    `json:"port"`
	DatabaseURL string `json:"databaseUrl"`
	Debug       bool   `json:"debug"`
	WEBURL      string `json:"web_url"`
	APIBaseURL  string `json:"apiBaseUrl"`
	PRODUCT_ID  string `json:"productId"`
	APP_VERSION string `json:"appVersion"`
}

var AppVersionResponse map[string]interface{}

var AppConfigInstance = &AppConfig{
	Env:         "development",                    // Environment: development or production
	Port:        50510,                            // Port for the application
	DatabaseURL: "Sql",                            // Database connection URL
	Debug:       true,                             // Debug mode
	WEBURL:      "https://one.eresto.in",          // Website URL
	APIBaseURL:  "https://edge.eresto.in/api/v1/", // API base URL
	PRODUCT_ID:  "4",                              // Product ID
	APP_VERSION: "4.0.0.0",                        // Application version
}

var JSRTFilePath = "data/jsrt.txt"          // File to store local credentials
var RespBodyJsonFile = "response_body.json" // File to store API response body

type DataPaths struct {
	DataDir          string // Directory to store data files
	RestoDir         string // Directory for restaurant-specific data
	RestoJsonDir     string // Directory for JSON files
	RestoDatabaseDir string // Directory for database files
	FilesPath        string // Directory for files
	RestoTMPDir      string // Temporary directory for RESTO files
}

var DataDirPaths = &DataPaths{
	DataDir:          "data",
	RestoDir:         "data/resto",
	RestoJsonDir:     "data/resto/json",
	RestoDatabaseDir: "data/resto/database",
	FilesPath:        "data/resto/files",
	RestoTMPDir:      "data/resto/tmp",
}
var NcvList = map[int]string{0: "", 1: "NO Charge", 2: "Complimentary", 3: "Void"}

var BaseDir string
var RestoId int       // Restaurant ID, set after login
var RestoType int = 1 // 1: normal, 2 QSR
var RunningPOS int
var NoOfMaxPOS int = 1
var RestoName string
var IsDT int = 0            // is kitchen access
var TATMinutes int = 0      // TAT
var OMSDate string          // OMS Date, set after login
var UserName string         // User Name, set after login
var UserId int              // User ID, set after login
var UserShortName string    // User Short Name, set after login
var IsDayClose int          // Is Day Close, set after login
var LatestLisn float64      // Latest Lisn, set after login
var AppUpdateStatus float64 // App Update Status, set after login
var AppUpdateMessage string // App Update Message, set after login
var ApiToken string         // API Token, set after login
var POSID int               // POS ID, set after login
var MOP int                 // MOP, set after login
var CustOrderMinute int
var Hasnet bool                // Flag to check internet connectivity
var AppModeStatus int          // Flag to check if the app is in POS mode or not
var OnlineMode bool            // Flag to check if the app is in online mode or not
var ShowInternetGoneAlert bool // Flag to show internet gone alert
var ShowInternetOnAlert bool   // Flag to show internet on alert
var IsLogin bool = false       // Flag to check if the user is logged in
var GlobAppInstance context.Context
var UPIQRCodePath string
var NoOfCopiesKot int
var StartTCPServer bool
var UPIQRCIMGName string
var UPIQRCIMGPath string
var TtfTimesNewRoman []byte
var TtfTimesNewRomanItalic []byte
var TtfTimesNewRomanBold []byte
var TtfTimesNewRomanBoldItalic []byte

var IsPrinterDetailsSaved bool

type DBConfig struct {
	DbPath      string // Path to the database file
	RestoDBName string // Database name
}

var DBconfigInstance = &DBConfig{
	DbPath:      "data/resto/database/resto.db",
	RestoDBName: "resto.db",
}

type ItemTax struct {
	TaxID   int    `json:"tax_id"`
	Tax     string `json:"tax"`
	TaxRate string `json:"tax_rate"`
}

type SendResponse struct {
	Success bool                   `json:"success"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Message string                 `json:"message,omitempty"`
	// Error   error                 `json:"error,omitempty"`
	// If you want to include an error message, uncomment the line below
	Error error `json:"error,omitempty"`
}

type CustomStringFloat string

func (c *CustomStringFloat) UnmarshalJSON(data []byte) error {
	// Try to parse as string
	var str string
	if err := json.Unmarshal(data, &str); err == nil {
		if num, err := strconv.ParseFloat(str, 64); err == nil {
			*c = CustomStringFloat(fmt.Sprintf("%.2f", num))
			return nil
		}
		return nil
	}

	// Try to parse as float and convert to string
	var num float64
	if err := json.Unmarshal(data, &num); err == nil {
		*c = CustomStringFloat(fmt.Sprintf("%.2f", num)) // Convert float to string
		return nil
	}

	return fmt.Errorf("invalid CustomStringFloat format")
}

func (r *SendResponse) IsSuccess() bool {
	return r.Success
}
func (r *SendResponse) GetData() map[string]interface{} {
	return r.Data
}
func (r *SendResponse) GetMessage() string {
	return r.Message
}
func (r *SendResponse) GetError() string {
	if r.Error != nil {
		return r.Error.Error()
	}
	return ""
}
