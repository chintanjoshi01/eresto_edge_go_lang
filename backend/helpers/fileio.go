package helpers

import (
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"eresto_pos/backend/config"
)

func CreateDataDirectoryByResto(RestoId string) (bool, error) {
	// Check if RestoId is empty
	if RestoId == "" {
		return false, fmt.Errorf("RestoId is empty")
	}

	fmt.Printf("Creating data directory for RestoId: %v", RestoId)
	// Set the DBConfigInstance and DataDirPaths with the RestoId
	config.DBconfigInstance = &config.DBConfig{
		DbPath:      "data/" + RestoId + "/database/resto_" + RestoId + ".db",
		RestoDBName: "resto_" + RestoId + ".db",
	}

	config.DataDirPaths = &config.DataPaths{
		DataDir:          "data",
		RestoDir:         filepath.Join("data", RestoId),
		RestoJsonDir:     filepath.Join("data", RestoId, "json"),
		RestoDatabaseDir: filepath.Join("data", RestoId, "database"),
		FilesPath:        filepath.Join("data", RestoId, "database", "files"),
		RestoTMPDir:      filepath.Join("data", RestoId, "tmp"),
	}

	// List of directories to be created
	directories := []string{
		config.DataDirPaths.RestoDir,
		config.DataDirPaths.RestoJsonDir,
		config.DataDirPaths.RestoDatabaseDir,
		config.DataDirPaths.FilesPath,
		config.DataDirPaths.RestoTMPDir,
	}

	// Create directories if they do not exist
	for _, dir := range directories {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return false, fmt.Errorf("failed to create directory %s: %v", dir, err)
			}
		} else if err != nil {
			return false, fmt.Errorf("failed to check directory %s: %v", dir, err)
		}
	}

	log.Println("config.DBconfigInstance.DbPath : ", config.DBconfigInstance.DbPath)
	return true, nil
}

func LisnTokenFromFile(fileName string) (float64, error) {
	// Construct the full file path
	filePath := filepath.Join(config.DataDirPaths.RestoTMPDir, fileName)

	file, err := os.Open(filePath)
	if err != nil {
		return -1, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	var fileContent map[string]interface{}
	err = json.NewDecoder(file).Decode(&fileContent)
	if err != nil {
		return -1, fmt.Errorf("failed to decode JSON file: %v", err)
	}
	//print filecontent as string
	// fmt.Println("File Content:- ", fileContent)

	lisn, ok := fileContent["lisn"].(float64)
	if !ok {
		return -1, fmt.Errorf("lisn not found or is not a string in the file")
	}
	return lisn, nil
}

// GetLocalSavedLoginResponse loads a saved login JSON from disk.
// Returns an error if the config path isn’t set, the file is missing,
// unreadable, or contains invalid JSON.
func GetLocalSavedLoginResponse(fileName string) (map[string]interface{}, error) {
	// 1. Ensure TMP directory is configured
	tmpDir := config.DataDirPaths.RestoTMPDir
	if tmpDir == "" {
		return nil, fmt.Errorf("tmp dir not configured (RestoTMPDir is empty) %v", tmpDir)
	}

	// 2. Build full path
	filePath := filepath.Join(tmpDir, fileName)

	// 3. Read entire file
	data, err := ioutil.ReadFile(filePath)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("login data not found at %s", filePath)
	}

	if err != nil {
		return nil, fmt.Errorf("unable to read login file %s: %w", filePath, err)
	}

	// 4. Decode JSON
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("invalid JSON in login file %s: %w", filePath, err)
	}

	// 5. All good!
	return result, nil
}
func SetLisnToFile(fileName string, newValue float64) error {

	//fmt.Println("TEMPPPPPP", config.DataDirPaths.RestoTMPDir, fileName)
	// Construct the full file path
	filePath := filepath.Join(config.DataDirPaths.RestoTMPDir, fileName)

	// Step 1: Open the file for reading
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file for reading: %v", err)
	}
	defer file.Close()

	// Step 2: Decode the JSON content into a map
	var fileContent map[string]interface{}
	err = json.NewDecoder(file).Decode(&fileContent)
	if err != nil {
		return fmt.Errorf("failed to decode JSON file: %v", err)
	}

	// Step 3: Update the `lisn` value in the map
	fileContent["lisn"] = newValue

	// Step 4: Open the file for writing
	fileForWrite, err := os.Create(filePath) // This will truncate the file if it exists or create it if it doesn't
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %v", err)
	}
	defer fileForWrite.Close()

	// Step 5: Encode the updated map back to JSON and write it to the file
	encoder := json.NewEncoder(fileForWrite)
	encoder.SetIndent("", "    ") // Optional: Set indentation for pretty printing
	err = encoder.Encode(fileContent)
	if err != nil {
		return fmt.Errorf("failed to encode JSON to file: %v", err)
	}

	fmt.Println("Lisn value updated successfully in file:", newValue)
	return nil
}

func SaveResponseBody(responseMap map[string]interface{}) error {
	// Marshal the response map to JSON
	responseBody, err := json.MarshalIndent(responseMap, "", "    ")
	if err != nil {
		return err
	}

	// Construct the full file path
	filePath := filepath.Join(config.DataDirPaths.RestoTMPDir, config.RespBodyJsonFile)

	// Write the JSON to a file named config.RespBodyJsonFile
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write the JSON to the file
	_, err = file.Write(responseBody)
	if err != nil {
		return err
	}

	return nil
}

func UpdateLogFile() *os.File {
	currentTime := time.Now().Format("2006-01-02") // Format as YYYY-MM-DD
	logFileName := fmt.Sprintf("logs/logfile_%s.log", currentTime)
	if _, err := os.Stat("logs"); os.IsNotExist(err) {
		if err := os.MkdirAll("logs", 0755); err != nil {
			fmt.Errorf("failed to create directory %s: %v", "logs", err)
		}
	}
	//os.MkdirAll("logs", os.ModePerm)
	logFile, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("Error opening log file: %v\n", err)
		return nil
	}

	// Set log output to this new log file
	log.SetOutput(logFile)
	return logFile
}

// SetGlobalPOSiniVariable reads the pos.ini file, extracts the Port,
// It returns an error if reading or parsing fails.
func SetGlobalPOSiniVariable() error {
	// Read the pos.ini file
	content, err := os.ReadFile("pos.ini")
	if err != nil {
		// Log the error and return it. Do not use fmt.Errorf without handling its return.
		log.Printf("ERROR: Failed to read pos.ini: %v", err)
		return fmt.Errorf("failed to read pos.ini: %v", err)
	}

	// Parse the content
	lines := strings.Split(string(content), "\n")
	foundPort := false
	var portStr string // Temporary string to hold the port value from the file

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line) // Trim space for robust parsing
		if strings.HasPrefix(trimmedLine, "Port=") {
			portStr = strings.TrimPrefix(trimmedLine, "Port=")
			portStr = strings.TrimSpace(portStr)
			foundPort = true
			break // Found the port, no need to read further
		}
	}

	if !foundPort || portStr == "" {
		log.Println("ERROR: 'Port' not found or is empty in pos.ini")
		return fmt.Errorf("port not found or is empty in pos.ini")
	}

	// Attempt to convert the port string to an integer
	portInt, err := strconv.Atoi(portStr)
	if err != nil {
		log.Printf("ERROR: Invalid Port value '%s' in pos.ini: %v", portStr, err)
		return fmt.Errorf("invalid Port value '%s' in pos.ini: %v", portStr, err)
	}

	if config.AppConfigInstance == nil {
		log.Println("WARNING: config.AppConfigInstance is nil, initializing it.")
		config.AppConfigInstance = &config.AppConfig{} // Example: Initialize if it's a pointer
	}
	config.AppConfigInstance.Port = portInt

	log.Printf("INFO: Successfully set Port from pos.ini to: %d", config.AppConfigInstance.Port)
	return nil // No error
}

func DownloadUPIQRCImage(url string) (string, string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", "", fmt.Errorf("failed to download image: %v", err)
	}
	defer resp.Body.Close()

	fileName := fmt.Sprintf("%d_upi_qrc.png", config.RestoId)
	filePath := filepath.Join(config.BaseDir, config.DataDirPaths.RestoTMPDir, fileName)

	out, err := os.Create(filePath)
	if err != nil {
		return "", "", fmt.Errorf("failed to create file: %v", err)
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return "", "", fmt.Errorf("failed to save image: %v", err)
	}

	return fileName, filePath, nil
}
