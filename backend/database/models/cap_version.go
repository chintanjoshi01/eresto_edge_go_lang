package models

import (
	"database/sql"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"
)

// CaptainVersion (remains the same)
type CaptainVersion struct {
	ID           int    `json:"id"`
	VersionName  string `json:"ver_name"`
	VersionDate  string `json:"ver_date"`
	VersionCode  string `json:"ver_code"`
	ProductID    int    `json:"product_id"`
	Forced       int    `json:"forced"` // 0 for optional, 1 for soft force, 2 for hard force
	DownloadLink string `json:"dwn_link"`
	VersionMsg   string `json:"ver_msg"`
	CreatedAt    string `json:"created_at"`
}

// VersionCheckResponse (remains the same)
type VersionCheckResponse struct {
	Success  bool                   `json:"success"`
	Message  string                 `json:"message"`
	Data     map[string]interface{} `json:"data,omitempty"` // Details of the absolute latest available version
	IsNewer  bool                   `json:"is_newer"`       // True if a newer version is available
	IsForced bool                   `json:"is_forced"`      // True if ANY newer version is forced
}

// CompareVersions (remains the same)
func CompareVersions(v1, v2 string) int {
	v1Parts := strings.Split(v1, ".")
	v2Parts := strings.Split(v2, ".")

	for i := 0; i < len(v1Parts) || i < len(v2Parts); i++ {
		n1 := 0
		if i < len(v1Parts) {
			n1, _ = strconv.Atoi(v1Parts[i])
		}
		n2 := 0
		if i < len(v2Parts) {
			n2, _ = strconv.Atoi(v2Parts[i])
		}
		if n1 > n2 {
			return 1 // v1 is newer
		}
		if n1 < n2 {
			return -1 // v2 is newer
		}
	}
	return 0 // Versions are the same
}

// CheckCaptainVersion checks for available Captain app versions against a given version code.
// It determines if the input version exists, and if a newer (forced) version is available.
func CheckCaptainVersion(db *sql.DB, inputVersionCode string, productID int) (VersionCheckResponse, error) {
	response := VersionCheckResponse{
		Success:  true,
		Message:  "No versions available for this product.",
		IsNewer:  false,
		IsForced: false,
	}

	rows, err := db.Query(`
		SELECT id, ver_name, ver_date, ver_code, product_id, forced, dwn_link, ver_msg, created_at
		FROM cap_version
		WHERE product_id = ?`,
		productID,
	)
	if err != nil {
		return VersionCheckResponse{Success: false, Message: "Database query failed.", IsNewer: false, IsForced: false}, fmt.Errorf("failed to query cap_version: %w", err)
	}
	defer rows.Close()

	var allVersions []*CaptainVersion
	inputVersionFound := false

	for rows.Next() {
		var cv CaptainVersion
		err := rows.Scan(
			&cv.ID, &cv.VersionName, &cv.VersionDate, &cv.VersionCode, &cv.ProductID,
			&cv.Forced, &cv.DownloadLink, &cv.VersionMsg, &cv.CreatedAt,
		)
		if err != nil {
			log.Printf("WARNING: Failed to scan captain version row: %v", err)
			continue
		}
		allVersions = append(allVersions, &cv)

		if cv.VersionCode == inputVersionCode {
			inputVersionFound = true
		}
	}

	if err = rows.Err(); err != nil {
		return VersionCheckResponse{Success: false, Message: "Error iterating through versions.", IsNewer: false, IsForced: false}, fmt.Errorf("error after scanning cap_version rows: %w", err)
	}

	if len(allVersions) == 0 {
		response.Message = fmt.Sprintf("No versions available for Product ID %d.", productID)
		return response, nil
	}

	// Sort versions to find the absolute latest based on ver_code (semver)
	sort.Slice(allVersions, func(i, j int) bool {
		return CompareVersions(allVersions[i].VersionCode, allVersions[j].VersionCode) > 0
	})

	latestVersion := allVersions[0]
	response.Data = map[string]interface{}{
		"dwn_link": latestVersion.DownloadLink,
		"ver_msg":  latestVersion.VersionMsg,
		"ver_code": latestVersion.VersionCode,
	}

	// --- Check if inputVersionCode exists in the table ---
	if !inputVersionFound {
		response.Message = fmt.Sprintf("Your version (v%s) is not recognized in the system. Please update.", inputVersionCode)
		response.IsNewer = true
		response.IsForced = true
		return response, nil
	}

	// --- Comprehensive Forced Update Check ---
	hasForcedUpdateBetween := false
	for _, ver := range allVersions {
		// Only check versions newer than the input, and newer than or equal to the latest
		if CompareVersions(ver.VersionCode, inputVersionCode) > 0 { // This version is newer than input
			if ver.Forced > 0 {
				hasForcedUpdateBetween = true
				break // Found a forced version, no need to check further
			}
		}
	}
	response.IsForced = hasForcedUpdateBetween // Set IsForced based on this comprehensive check

	// --- Compare inputVersionCode with the latestVersion for IsNewer and Message ---
	comparisonResult := CompareVersions(latestVersion.VersionCode, inputVersionCode)

	if comparisonResult > 0 { // Latest version is newer than input version
		response.IsNewer = true
		if response.IsForced { // Use the comprehensive IsForced status
			response.Message = fmt.Sprintf("A new mandatory update (v%s) is available. Your version is v%s.", latestVersion.VersionCode, inputVersionCode)
		} else {
			response.Message = fmt.Sprintf("A new optional update (v%s) is available. Your version is v%s.", latestVersion.VersionCode, inputVersionCode)
		}
	} else { // Versions are the same (client is up-to-date)
		response.Data = nil
		response.Message = "Your version is up-to-date."
		return response, nil
	}
	return response, nil
}
