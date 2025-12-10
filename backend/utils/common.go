package utils

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

// Safe function to convert interface{} to float64
func ToFloat(value interface{}) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err == nil {
			return f
		}
	}
	return 0.0 // Default value if conversion fails
}

// Helper function to convert float64 to sql.NullFloat64
func ToNullFloat64(value float64) sql.NullFloat64 {
	return sql.NullFloat64{
		Float64: value,
		Valid:   true, // Mark it as valid
	}
}

// Safe function to convert interface{} to string
func ToString(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%.2f", v) // Convert float to string with 2 decimal places
	case int:
		return strconv.Itoa(v)
	}
	return ""
}

// StringToNullString converts a string to sql.NullString
func StringToNullString(s string) sql.NullString {
	return sql.NullString{
		String: s,
		Valid:  s != "", // Valid only if string is not empty
	}
}

func NullToStr(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}

func NullToInt64(s sql.NullInt64) int64 {
	if s.Valid {
		return s.Int64
	}
	return 0
}

// ToInt converts an interface{} to an int safely.
func ToInt(value interface{}) int {
	switch v := value.(type) {
	case int:
		return v
	case int8, int16, int32, int64:
		return int(v.(int64))
	case float64: // Convert float64 to int safely
		return int(v)
	case string: // Convert string to int
		num, err := strconv.Atoi(v)
		if err != nil {
			return 0
		}
		return num
	default:
		return 0
	}
}

// ToNullInt64 converts an int to sql.NullInt64
func ToNullInt64(value int) sql.NullInt64 {
	return sql.NullInt64{
		Int64: int64(value),
		Valid: true, // Mark it as valid
	}
}

func FindInArrayInt(slice []int, element int) bool {
	for _, v := range slice {
		if v == element {
			return true
		}
	}
	return false
}

func UnmarshalJSONString(jsonStr string, dst interface{}) error {
	if err := json.Unmarshal([]byte(jsonStr), dst); err != nil {
		return fmt.Errorf("failed to unmarshal JSON string: %w", err)
	}
	return nil
}

// structToJsonArray (renamed for clarity, as it produces a single JSON object, not an array)
// This function takes any struct and attempts to marshal it into a JSON string.
// If the struct has a custom MarshalJSON method (like DefaultInvoiceTempl), that will be used.
func StructToJson(s interface{}) (string, error) {
	jsonData, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("failed to marshal struct to JSON: %w", err)
	}
	return string(jsonData), nil
}

// ParseJson is a helper function to unmarshal a JSON string into a Go struct.
// The 'v' parameter should be a pointer to the struct you want to populate.
func ParseJson(jsonString string, v interface{}) error {
	err := json.Unmarshal([]byte(jsonString), v)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON string: %w", err)
	}
	return nil
}

func ImageToBase64(filePath string, includeDataURI bool) (string, error) {
	// 1. Read the entire image file into a byte slice
	imageData, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read image file %s: %w", filePath, err)
	}

	// 2. Determine the MIME type of the image
	// http.DetectContentType looks at the file's magic numbers (first few bytes)
	mimeType := http.DetectContentType(imageData)

	// Fallback/refinement using file extension if DetectContentType returns generic "application/octet-stream"
	if mimeType == "application/octet-stream" {
		ext := filepath.Ext(filePath)
		if ext != "" {
			guessedMIME := mime.TypeByExtension(ext)
			if guessedMIME != "" {
				mimeType = guessedMIME
			}
		}
	}

	// Final fallback if MIME type is still generic or unknown
	if mimeType == "application/octet-stream" || mimeType == "" {
		// Log a warning if detection is still generic.
		// A default might be "image/png" or "image/jpeg" depending on common use.
		// For robustness, you might want to return an error here instead of a default.
		fmt.Printf("Warning: Could not reliably detect MIME type for %s. Defaulting to 'image/png'.\n", filePath)
		mimeType = "image/png"
	}

	// 3. Encode the byte slice (raw image data) to a Base64 string
	base64String := base64.StdEncoding.EncodeToString(imageData)

	// 4. Prepend Data URI if requested, using the detected MIME type
	if includeDataURI {
		return fmt.Sprintf("data:%s;base64,%s", mimeType, base64String), nil
	}

	return base64String, nil
}
