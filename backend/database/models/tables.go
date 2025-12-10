package models

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
)

type Table struct {
	Id        int    `db:"id"`
	TabLabel  string `db:"tab_label"`
	TabType   int    `db:"tab_type"`
	TabStatus int    `db:"tab_status"`
	Seating   int    `db:"seating"`
	SectionId int    `db:"section_id"`
	OrderType int    `db:"order_type"`
	InvId     int    `db:"inv_id"`
	OIID      int    `db:"oiid"`
}

type CustomerDetails struct {
	Id             int            `db:"id"`
	InvId          int            `db:"inv_id"`
	NumberOfPeople int            `db:"number_of_people"`
	CustName       sql.NullString `db:"cust_name"`
	CustMobile     sql.NullString `db:"cust_mobile"`
	CustGstno      sql.NullString `db:"cust_gstno"`
}

func GetTables(db *sql.DB) ([]Table, error) {
	rows, err := db.Query(`SELECT id, tab_label, tab_type, tab_status, seating, section_id, order_type, inv_id, oiid FROM tables`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Table
	for rows.Next() {
		var obj Table
		err := rows.Scan(&obj.Id, &obj.TabLabel, &obj.TabType, &obj.TabStatus, &obj.Seating, &obj.SectionId, &obj.OrderType, &obj.InvId, &obj.OIID)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

// GetTablesJSON fetches table data, including TAT signal based on invoice creation time.
func GetTablesJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`
		SELECT 
			tbl.id, tbl.tab_label, tbl.tab_type, tbl.tab_status, tbl.seating, 
			tbl.section_id, tbl.order_type, tbl.inv_id, tbl.oiid, 
			im.created_at as invoice_created_at,
			im.inv_total_amt,
			im.inv_flag                      
		FROM 
			tables as tbl 
		LEFT JOIN 
			invoice_master AS im ON tbl.inv_id = im.id AND tbl.inv_id != -1
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query tables: %w", err)
	}
	defer rows.Close()

	jsonData, err := ConvertRowsToJSONArray(rows)
	if err != nil {
		return nil, fmt.Errorf("failed to convert rows to JSON: %w", err)
	}

	tatMinutes := config.TATMinutes

	if tatMinutes == 0 {
		for _, row := range jsonData {
			row["tat"] = 0
		}
		return jsonData, nil
	}

	for _, row := range jsonData {
		tatSignal := 0 // Default to 0

		invIDVal, invIDOk := row["inv_id"]
		tabStatusVal, tabStatusOk := row["tab_status"]
		invCreatedAtVal, invCreatedAtOk := row["invoice_created_at"]
		invFlagVal, invFlagOk := row["inv_flag"] // NEW: Get inv_flag

		var actualTabStatus int // Or float64, depending on what you prefer to work with
		if tabStatusOk && tabStatusVal != nil {
			if tsFloat, isFloat := tabStatusVal.(float64); isFloat {
				actualTabStatus = int(tsFloat) // Convert float64 to int
			} else if tsInt, isInt := tabStatusVal.(int64); isInt { // Some drivers might return int64
				actualTabStatus = int(tsInt)
			} else if tsInt, isInt := tabStatusVal.(int); isInt { // Direct int is less common from JSON
				actualTabStatus = tsInt
			} else {
				log.Printf("WARNING: tab_status for table ID %v is of unexpected type %T, expected number.", row["id"], tabStatusVal)
				row["tat"] = tatSignal
				continue // Skip TAT check for this row due to bad type
			}
		} else if !tabStatusOk || tabStatusVal == nil { // If tabStatus is missing or nil
			row["tat"] = tatSignal
			continue // Skip TAT check
		}

		if invIDOk && invIDVal != nil && invIDVal != 0 &&
			(actualTabStatus == 2 || actualTabStatus == 3) && // <<-- Use actualTabStatus here
			invCreatedAtOk && invCreatedAtVal != nil &&
			invFlagOk && invFlagVal != nil && invFlagVal != 9 {

			invCreatedAtStr, isString := invCreatedAtVal.(string)
			if !isString {
				log.Printf("WARNING: invoice_created_at for table ID %v is not a string, skipping TAT check.", row["id"])
				row["tat"] = tatSignal
				continue
			}

			loc, err := time.LoadLocation("Asia/Kolkata") // Load the UTC location
			if err != nil {
				log.Printf("FATAL: Could not load server timezone: %v", err)
			}

			invoiceTime, err := time.ParseInLocation("2006-01-02 15:04:05", invCreatedAtStr, loc)
			if err != nil {
				log.Printf("ERROR: Failed to parse invoice_created_at '%s' for table ID %v as UTC: %v", invCreatedAtStr, row["id"], err)
				row["tat"] = tatSignal
				continue
			}

			duration := time.Now().UTC().Sub(invoiceTime) // Compare UTC now with parsed UTC invoice time
			tatDurationThreshold := time.Duration(tatMinutes) * time.Minute

			if duration > tatDurationThreshold {
				tatSignal = 1
			}

		} else { // Added this else block for debug clarity
			//log.Printf("DEBUG: Table ID %v does NOT meet all TAT conditions. Conditions: invIDOk: %t, invIDVal!=nil: %t, invIDVal!=0: %t, tabStatusOk: %t (Actual: %d), tabStatusVal==(2||3): %t, invCreatedAtOk: %t, invCreatedAtVal!=nil: %t, invFlagOk: %t, invFlagVal!=nil: %t, invFlagVal!=9: %t", row["id"], invIDOk, (invIDVal != nil), (invIDVal != 0), tabStatusOk, actualTabStatus, (actualTabStatus == 2 || actualTabStatus == 3), invCreatedAtOk, (invCreatedAtVal != nil), invFlagOk, (invFlagVal != nil), (invFlagVal != 9))
		}

		row["tat"] = tatSignal

		countItems := 0
		row["item_count"] = countItems
	}

	return jsonData, nil
}

// GetTableByID retrieves table metadata by its ID.
// Returns sql.ErrNoRows if no matching table is found.
func GetTableByID(db database.DBExecutor, tableID int) (Table, error) {
	query := `SELECT id, tab_label, tab_type, tab_status, inv_id, section_id, oiid
		FROM tables
		WHERE id = ?`
	row := db.QueryRow(query, tableID)
	var tbl Table
	err := row.Scan(
		&tbl.Id,
		&tbl.TabLabel,
		&tbl.TabType,
		&tbl.TabStatus,
		&tbl.InvId,
		&tbl.SectionId,
		&tbl.OIID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			// No matching table; caller can decide how to handle
			return tbl, sql.ErrNoRows
		}
		return tbl, fmt.Errorf("GetTableByID query failed: %w", err)
	}
	return tbl, nil
}

func GetTableByInvId(db *sql.DB, invId int) (Table, error) {
	query := `SELECT id, tab_label, tab_type, tab_status, inv_id, section_id, oiid
		FROM tables
		WHERE inv_id = ?`
	row := db.QueryRow(query, invId)
	var tbl Table
	err := row.Scan(
		&tbl.Id,
		&tbl.TabLabel,
		&tbl.TabType,
		&tbl.TabStatus,
		&tbl.InvId,
		&tbl.SectionId,
		&tbl.OIID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			// No matching table; caller can decide how to handle
			return tbl, sql.ErrNoRows
		}
		return tbl, fmt.Errorf("GetTableByID query failed: %w", err)
	}
	fmt.Println("GetTableByID fetched table:", tbl.Id)
	return tbl, nil
}

// UpdateTableStatus updates the tab_status of the specified table.
func UpdateTableStatus(db database.DBExecutor, tableId int, newStatus int) error {

	// Update the tab_status of the table
	if newStatus == 1 {
		updateStatusStmt := `UPDATE tables SET tab_status = ?, inv_id = -1, oiid = 0
		WHERE id = ?`
		_, err := db.Exec(updateStatusStmt, newStatus, tableId)
		if err != nil {
			return fmt.Errorf("failed to update tab_status UpdateTableStatus time : %v", err)
		}

	} else {
		updateStatusStmt := `UPDATE tables SET tab_status = ?
		WHERE id = ?`
		_, err := db.Exec(updateStatusStmt, newStatus, tableId)
		if err != nil {
			return fmt.Errorf("failed to update tab_status UpdateTableStatus time. : %v", err)
		}
	}

	return nil
}

// UpdateTableStatus updates the tab_status of the specified table.
func UpdateTableStatusByInvId(db database.DBExecutor, invId int, newStatus int) error {

	// Update the tab_status of the table
	if newStatus == 1 {
		updateStatusStmt := `UPDATE tables SET tab_status = ?, inv_id = -1, oiid = 0
		WHERE inv_id = ?`
		_, err := db.Exec(updateStatusStmt, newStatus, invId)
		if err != nil {
			return fmt.Errorf("failed to update tab_status UpdateTableStatusByInvId time : %v", err)
		}

	} else {
		updateStatusStmt := `UPDATE tables SET tab_status = ?
		WHERE inv_id = ?`
		_, err := db.Exec(updateStatusStmt, newStatus, invId)
		if err != nil {
			return fmt.Errorf("failed to update tab_status UpdateTableStatusByInvId. : %v", err)
		}
	}

	return nil
}
