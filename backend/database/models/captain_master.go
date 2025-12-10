package models

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"eresto_pos/backend/config"
)

type CaptainMaster struct {
	SessionId  int    `db:"session_id"`
	UserId     int    `db:"user_id"`
	ProductId  int    `db:"pid"`
	LastLogin  string `db:"last_login"`
	LastSync   string `db:"last_sync"`
	Imei       string `db:"imei"`
	DeviceInfo string `db:"device_info"`
}

func GetCaptainMasters(db *sql.DB) ([]CaptainMaster, error) {
	rows, err := db.Query(`SELECT session_id, user_id, pid, last_login, last_sync, imei, device_info FROM captain_master`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []CaptainMaster
	for rows.Next() {
		var obj CaptainMaster
		err := rows.Scan(&obj.SessionId, &obj.UserId, &obj.ProductId, &obj.LastLogin, &obj.LastSync, &obj.Imei, &obj.DeviceInfo)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

type IncomingMessage struct {
	Action    int    `json:"ca"`
	UserID    int    `json:"ui"`
	IMEI      string `json:"imei"`
	DeviceId  string `json:"di"`
	CV        CV     `json:"cv"`
	ProductId int    `json:"pid"`
	Version   string `json:"v"`
	MsgID     string `json:"msgId"`
}

type PrintConfigCaptain struct {
	Ck          bool   `json:"ck"`
	Kps         bool   `json:"kps"`
	Ktp         int    `json:"ktp"`
	Kdp         int    `json:"kdp"`
	Kp          int    `json:"kp"`
	Kdt         int    `json:"kdt"`
	KitPrint    int    `json:"kit_print"`
	KitCatPrint string `json:"kit_cat_print"`
}

type CV struct {
	SID           int          `json:"sid"`
	LastSyncPrint int          `json:"last_sync_print"`
	TableID       int          `json:"tab_id"`
	TableId       int          `json:"table_id"`
	Type          int          `json:"type"`
	KOTCaptain    []KOTCaptain `json:"kot"`
	CD            CD           `json:"cd"`
	KotId         int          `json:"kot_id"`
	KotItemIds    string       `json:"kot_ids"`
	ISD           int          `json:"isd"`
	LastLst       int64        `json:"lst"`
}

type CD struct {
	CustName    string `json:"cn"`
	CustMobile  string `json:"cm"`
	NoOfPerson  int    `json:"nop"`
	CustGSTNo   string `json:"cgn"`
	CustAddress string `json:"ca"`
}

type KOTCaptain struct {
	ID           int     `json:"id"`
	IsEdited     int     `json:"is_edited"`
	ItemAmt      string  `json:"item_amt"`
	ItemPrice    float64 `json:"item_price"`
	ItemID       int     `json:"item_id"`
	ItemName     string  `json:"item_name"`
	KitchenCatID int     `json:"kitchen_cat_id"`
	KotNCV       int     `json:"kot_ncv"`
	OrderDate    string  `json:"order_date"`
	Price        float64 `json:"price"`
	Qty          int     `json:"qty"`
	ShortName    string  `json:"short_name"`
	SoftDelete   int     `json:"soft_delete"`
	SpInst       string  `json:"sp_inst"`
	Notes        string  `json:"notes"`
}

type OutgoingMessage struct {
	AckMsgId   string      `json:"msgId"`
	Pa         string      `json:"pa"`
	PV         interface{} `json:"pv"`
	Status     bool        `json:"ss"`
	ReceivedAt int64       `json:"rat"`
}

func CountSessionIDs(db *sql.DB) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(session_id) FROM captain_master").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func CountSessionByProductId(db *sql.DB, productId int) (int, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(session_id) FROM captain_master WHERE pid = ?", productId).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

type MenuCategoryCaptain struct {
	CategoryName string            `json:"category_name"`
	ItemCatID    int               `json:"item_cat_id"`
	Items        []MenuItemCaptain `json:"items"`
}

type MenuItemCaptain struct {
	ItemID         int     `json:"item_id"`
	ItemCatID      int     `json:"item_cat_id"`
	IsNonVeg       int     `json:"is_nonveg"`
	ItemName       string  `json:"item_name"`
	ItemPrice      float64 `json:"item_price"`
	SpecialInst    string  `json:"sp_inst"`
	KitchenCatID   int     `json:"kitchen_cat_id"`
	DeliveryTime   int     `json:"delivery_time"`
	IsNotAvailable int     `json:"is_na"`
}

func FetchMenuFromDB(db *sql.DB) ([]MenuCategoryCaptain, error) {
	// Query to fetch the menu categories
	categoryRows, err := db.Query("SELECT DISTINCT id, category_name FROM item_category")
	if err != nil {
		return nil, err
	}
	defer categoryRows.Close()

	var categories []MenuCategoryCaptain
	for categoryRows.Next() {
		var category MenuCategoryCaptain
		err := categoryRows.Scan(&category.ItemCatID, &category.CategoryName)
		if err != nil {
			return nil, err
		}

		// Query to fetch the menu items for this category
		itemRows, err := db.Query("SELECT id, item_cat_id, is_nonveg, item_name, item_price, sp_inst, kitchen_cat_id, delivery_time, is_na FROM items WHERE item_cat_id = ?", category.ItemCatID)
		if err != nil {
			return nil, err
		}
		defer itemRows.Close()

		for itemRows.Next() {
			var item MenuItemCaptain
			err := itemRows.Scan(&item.ItemID, &item.ItemCatID, &item.IsNonVeg, &item.ItemName, &item.ItemPrice, &item.SpecialInst, &item.KitchenCatID, &item.DeliveryTime, &item.IsNotAvailable)
			if err != nil {
				return nil, err
			}
			category.Items = append(category.Items, item)
		}

		categories = append(categories, category)
	}

	if err = categoryRows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}

type TableCaptain struct {
	ID        int
	TabLabel  string
	TabStatus int
	TabType   int
	OrderType int
	SectionId int
}

func FetchSectionsFromDB(db *sql.DB) ([]string, error) { // order_type is fixed to 1 for POS
	rows, err := db.Query("SELECT id, section, tab_type FROM table_section WHERE order_type = ? ORDER BY disp_order ASC", 1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sections []string
	for rows.Next() {
		var id, tabType int
		var sectionName string
		err = rows.Scan(&id, &sectionName, &tabType)
		if err != nil {
			return nil, err
		}
		sections = append(sections, fmt.Sprintf("%d~%s~%d", id, sectionName, tabType))
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return sections, nil
}

func FetchTablesFromDB(db *sql.DB) ([]string, error) {

	rows, err := db.Query("SELECT id, tab_label, tab_status, tab_type, order_type, section_id FROM tables")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table TableCaptain
		err = rows.Scan(&table.ID, &table.TabLabel, &table.TabStatus, &table.TabType, &table.OrderType, &table.SectionId)
		if err != nil {
			return nil, err
		}
		tables = append(tables, fmt.Sprintf("%d~%s~%d~%d~%d~%d", table.ID, table.TabLabel, table.TabStatus, table.TabType, table.OrderType, table.SectionId))
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

func FetchKitchenCategoryFromDB(db *sql.DB) ([]string, error) {

	rows, err := db.Query("SELECT id, kitchen_cat_name FROM kitchen_category")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var KitchenCats []string
	for rows.Next() {
		var KitchenCategory KitchenCategory
		err = rows.Scan(&KitchenCategory.Id, &KitchenCategory.KitchenCatName)
		if err != nil {
			return nil, err
		}
		KitchenCats = append(KitchenCats, fmt.Sprintf("%d~%s", KitchenCategory.Id, KitchenCategory.KitchenCatName))
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return KitchenCats, nil
}

func CheckSessionID(db *sql.DB, sessionID int) bool {
	var count int
	err := db.QueryRow("SELECT COUNT(session_id) FROM captain_master WHERE session_id = ?", sessionID).Scan(&count)
	if err != nil {
		log.Fatalf("Failed to check session_id in captain_master: %v", err)
		return false
	}
	if count == 0 {
		return false
	}
	return true
}

func GetCaptainDetailsBySessionID(db *sql.DB, sessionID int) (CaptainMaster, bool) {
	var captain CaptainMaster
	log.Println("sessionID : ", sessionID)
	err := db.QueryRow("SELECT session_id, user_id, pid, last_login, last_sync, imei, device_info FROM captain_master WHERE session_id = ?", sessionID).Scan(&captain.SessionId, &captain.UserId, &captain.ProductId, &captain.LastLogin, &captain.LastSync, &captain.Imei, &captain.DeviceInfo)
	if err != nil {
		log.Printf("Failed to get captain details by session_id in captain_master: %v", err)
		return captain, false
	}
	return captain, true
}

func CheckCaptainConnected(db *sql.DB, captainID int, imei string) bool {
	var count int
	err := db.QueryRow("SELECT COUNT(session_id) FROM captain_master WHERE user_id = ? AND imei = ?", captainID, imei).Scan(&count)
	if err != nil {
		log.Printf("Failed to check session_id in captain_master: %v", err)
		return false
	}
	if count == 0 {
		return false
	}
	return true
}

func FetchTablesByStatusFromDB(db *sql.DB, userId int) (map[string][]int, error) { // NEW: Added map[int]int for TAT
	rows, err := db.Query(`
		SELECT 
			tbl.id, 
			tbl.tab_status, 
			tbl.inv_id,  
			im.created_by,                        
			im.created_at as invoice_created_at, 
			im.inv_flag                          
		FROM 
			tables as tbl 
		LEFT JOIN 
			invoice_master AS im ON tbl.inv_id = im.id
		WHERE
			tbl.inv_id != -1
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables for status and TAT: %w", err)
	}
	defer rows.Close()

	tableStatuses := make(map[string][]int)

	// Initialize status slices to avoid nil panics if a status group has no tables
	tableStatuses["r"] = []int{} // Running
	tableStatuses["c"] = []int{} // Closed
	tableStatuses["a"] = []int{} // Reserved
	tableStatuses["p"] = []int{} // Pending
	tableStatuses["t"] = []int{} // Timed Out Tables
	tableStatuses["u"] = []int{} // By User Created Tables

	// Get TAT config value (assuming it's in minutes, e.g., 45)
	tatMinutes := config.TATMinutes

	for rows.Next() {
		var id int
		var status int
		// Variables for TAT calculation (can be NULL from LEFT JOIN)
		var invID sql.NullInt64             // Use NullInt64 for nullable inv_id
		var invoiceCreatedAt sql.NullString // Use NullString for nullable created_at
		var invFlag sql.NullInt64           // Use NullInt64 for nullable inv_flag
		var createdBy sql.NullInt64         // Use NullInt64 for nullable created_by

		err = rows.Scan(&id, &status, &invID, &createdBy, &invoiceCreatedAt, &invFlag)
		if err != nil {
			return nil, fmt.Errorf("failed to scan table row: %w", err)
		}

		// --- Group table IDs by status (Original Logic) ---
		switch status {
		case 2: // Running
			tableStatuses["r"] = append(tableStatuses["r"], id)
		case 3: // Closed
			tableStatuses["c"] = append(tableStatuses["c"], id)
		case 4: // Reserved
			tableStatuses["a"] = append(tableStatuses["a"], id)
		case 5: // Pending
			tableStatuses["p"] = append(tableStatuses["p"], id)
		}

		// --- TAT Logic for the current row ---
		currentTatSignal := 0 // Default to 0 (no TAT exceeded)

		// Only proceed with TAT calculation if tatMinutes is not 0
		if tatMinutes > 0 {
			// Check conditions: inv_id exists, tab_status is 2 or 3, inv_flag != 9
			// Note: invID.Valid, invoiceCreatedAt.Valid, invFlag.Valid handle NULLs from LEFT JOIN
			if invID.Valid && invID.Int64 != 0 &&
				(status == 2 || status == 3) && // Use `status` directly from the row
				invoiceCreatedAt.Valid && invoiceCreatedAt.String != "" &&
				invFlag.Valid && invFlag.Int64 != 9 { // inv_flag check here

				// Parse invoice_created_at to time.Time (assuming it's UTC)
				loc, err := time.LoadLocation("Asia/Kolkata") // Load the UTC location
				if err != nil {
					log.Printf("FATAL: Could not load server timezone: %v", err)
				}

				invoiceTime, err := time.ParseInLocation("2006-01-02 15:04:05", invoiceCreatedAt.String, loc)
				if err != nil {
					log.Printf("ERROR: Failed to parse invoice_created_at '%s' for table ID %v as UTC: %v", invoiceCreatedAt.String, id, err)
					// tatSignal remains 0
				} else {
					// Calculate time difference
					duration := time.Now().UTC().Sub(invoiceTime)
					tatDurationThreshold := time.Duration(tatMinutes) * time.Minute

					if duration > tatDurationThreshold {
						currentTatSignal = 1 // TAT exceeded
					}
				}
			} else {
				log.Printf("DEBUG: Table ID %v does NOT meet all TAT conditions. Conditions: invIDValid: %t, invIDVal!=0: %t, tabStatusVal==(2||3): %t, invCreatedAtValid: %t, invFlagValid: %t, invFlagVal!=9: %t",
					id,
					invID.Valid,
					invID.Valid && invID.Int64 != 0,
					(status == 2 || status == 3),
					invoiceCreatedAt.Valid,
					invFlag.Valid,
					invFlag.Valid && invFlag.Int64 != 9,
				)
				// tatSignal remains 0
			}
		}
		if currentTatSignal == 1 {
			tableStatuses["t"] = append(tableStatuses["t"], id) // Add to timed out tables list
		}
		if userId != 0 && createdBy.Valid && int(createdBy.Int64) == userId {
			tableStatuses["u"] = append(tableStatuses["u"], id) // Add to user created tables list
		}
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error after iterating through rows: %w", err)
	}

	return tableStatuses, nil // NEW: Return both maps
}

// CaptainConnectionStatus describes the state of a captain's connection attempt.
type CaptainConnectionStatus int

const (
	// NoExistingSession means the user is not currently connected.
	NoExistingSession CaptainConnectionStatus = iota
	// ConnectedFromSameIMEI means the user is already connected from this device.
	ConnectedFromSameIMEI
	// ConnectedFromDifferentIMEI means the user is connected from another device.
	ConnectedFromDifferentIMEI
	// ConnectionCheckError indicates a database error during the check.
	ConnectionCheckError
)

// CheckCaptainConnectionStatus checks the connection status of a captain based on user ID and IMEI.
// It returns a status code and an error if a database operation fails.
func CheckCaptainConnectionStatus(db *sql.DB, userID int, incomingIMEI string) (CaptainConnectionStatus, int, error) {
	var (
		sessionID      int64
		existingIMEI   sql.NullString
		lastSyncString sql.NullString
	)

	freshLogin := 1
	// Try to find any active session for this user_id.
	// We also fetch the IMEI of the existing session.
	query := `SELECT session_id, imei, last_sync FROM captain_master WHERE user_id = ?`
	err := db.QueryRow(query, userID).Scan(&sessionID, &existingIMEI, &lastSyncString)

	if err != nil {
		if err == sql.ErrNoRows {
			// No session found for this user ID.
			return NoExistingSession, freshLogin, nil
		}
		// A real database error occurred.
		log.Printf("Failed to query captain_master for user_id %d: %v", userID, err)
		return ConnectionCheckError, freshLogin, fmt.Errorf("database query error: %w", err)
	}

	// At this point, a session for this user_id EXISTS.
	// Now, compare the existing IMEI with the incoming IMEI.
	if existingIMEI.Valid && existingIMEI.String == incomingIMEI {
		if lastSyncString.Valid {
			lastSyncTime, parseErr := time.Parse("2006-01-02 15:04:05", lastSyncString.String)
			if parseErr != nil {
				log.Printf("Warning: Failed to parse last_sync time '%s' for user %d: %v", lastSyncString.String, userID, parseErr)
				// On parse error, freshLogin remains 1 (default).
			} else {
				// --- THE FIX: Convert both times to UTC for reliable comparison ---
				// Get current time in UTC and then subtract 30 minutes.
				nowMinus30MinUTC := time.Now().Add(-30 * time.Minute).Format("2006-01-02 15:04:05")
				nowMinus30MinTime, _ := time.Parse("2006-01-02 15:04:05", nowMinus30MinUTC)

				fmt.Println("lastSyncTimeUTC", lastSyncTime, "nowMinus30MinUTC", nowMinus30MinTime)

				// Logic Check:
				// If lastSyncTimeUTC is AFTER the time 30 minutes ago (UTC),
				// it means the last sync was RECENT. So it's NOT a fresh login.
				if lastSyncTime.After(nowMinus30MinTime) {
					freshLogin = 0 // Not a fresh login, it's a recent re-connection
				}
			}
		}
		// If last_sync is NULL (or not valid), freshLogin remains 1 (default), as intended.
		return ConnectedFromSameIMEI, freshLogin, nil
	} else {
		// User is connected from a DIFFERENT device.
		// You might want to delete the old session here, or return this status
		// for the calling function to decide.
		return ConnectedFromDifferentIMEI, freshLogin, nil
	}
}
