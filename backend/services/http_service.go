package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"eresto_pos/backend/config"
)

var httpConfig = &http.Client{
	Timeout: 10 * time.Second,
}

// SendHTTPRequest sends an HTTP request with the specified method, URL, and request body.
// If sendToken is true, it reads the token from a file and includes it in the request header.
// The response is unmarshaled into the provided responseStruct.
// It returns the response body as a byte slice or an error if the request fails.

func SendHTTPRequest(method, apiURL string, requestBody interface{}, sendToken bool, responseStruct interface{}) ([]byte, error) {

	isDebug := false
	//isDebug := true
	//log.Println("--Api: ", apiURL)
	// Marshal the request body into JSON format
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %v", err)
	}

	if isDebug {
		// Convert the data slice into JSON format
		jsonBodyData, err := json.MarshalIndent(requestBody, "", "  ")
		if err != nil {
			//log.Println("Error:", err)
			return nil, fmt.Errorf("failed to Request json.MarshalIndent response: %v", err)
		}
		log.Println("--Api: ", apiURL)
		log.Println("--RequestBody JSON: ", string(jsonBodyData))
	}

	// Create a new HTTP request with the provided method and URL
	req, err := http.NewRequest(method, apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create new %s request: %v", method, err)
	}

	// Set content type to JSON
	req.Header.Set("Content-Type", "application/json")

	// If sendToken is true, read the token from a file and set the Authorization header
	if sendToken {
		req.Header.Set("Authorization", "Bearer "+config.ApiToken)
	}

	// Create a new HTTP client and send the request with a timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Do(req)
	// Check for network errors (e.g., no internet connection)
	if err != nil {
		log.Println("--Api: ", apiURL)
		jsonBodyData, err := json.MarshalIndent(requestBody, "", "  ")
		if err != nil {
			//log.Println("Error:", err)
			return nil, fmt.Errorf("failed to Request json.MarshalIndent response Error time debug: %v", err)
		}
		log.Println("--RequestBody JSON: ", string(jsonBodyData))
		// Check if the error is a network-related error
		if isNetworkError(err) {
			log.Println("Network error detected.")
			// Optionally, handle fallback logic here if needed.
			return nil, errors.New("network error detected")
		}
		return nil, fmt.Errorf("failed to send %s request: %v", method, err)
	}
	defer resp.Body.Close()

	// Check if the response status code is not 200 OK
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to send %s request, status code: %d", method, resp.StatusCode)
	}

	// Read the response body
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	if responseStruct != nil {
		// Unmarshal the response body into the provided response struct
		if err := json.Unmarshal(responseBody, &responseStruct); err != nil {
			return nil, fmt.Errorf("failed to unmarshal JSON response: %v", err)
		}
	}

	if isDebug {
		// Convert the data slice into JSON format
		jsonData, err := json.MarshalIndent(responseStruct, "", "  ")
		if err != nil {
			fmt.Println("Error:", err)
			return nil, fmt.Errorf("failed to json.MarshalIndent response: %v", err)
		}

		// // Print the JSON-formatted data
		log.Println("===Response Body: === ", string(jsonData))
	}

	//Return nil if everything was successful
	return responseBody, nil

}

func GetTokenFromFile(fileName string) (string, error) {
	// Construct the full file path
	filePath := filepath.Join(config.DataDirPaths.RestoTMPDir, fileName)

	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	var fileContent map[string]interface{}
	err = json.NewDecoder(file).Decode(&fileContent)
	if err != nil {
		return "", fmt.Errorf("failed to decode JSON file: %v", err)
	}

	token, ok := fileContent["token"].(string)
	if !ok {
		return "", fmt.Errorf("token not found or is not a string in the file")
	}
	return token, nil
}

// isNetworkError checks if the error is related to network issues (e.g., no internet connection).
func isNetworkError(err error) bool {
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	return false
}
