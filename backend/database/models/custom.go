package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/utils"
)

func tableExists(db *sql.DB, tableName string) (bool, error) {
	query := fmt.Sprintf("SELECT name FROM sqlite_master WHERE type='table' AND name='%s';", tableName)
	var name string
	err := db.QueryRow(query).Scan(&name)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil // Table does not exist
		}
		return false, err // Some other error occurred
	}
	return true, nil // Table exists
}

func TruncateTables(db *sql.DB, tables []string) error {
	for _, table := range tables {
		// Check if the table exists
		exists, err := tableExists(db, table)
		if err != nil {
			return fmt.Errorf("failed to check if table exists (%s): %v", table, err)
		}

		if exists {
			// If the table exists, proceed to delete all rows
			deleteQuery := fmt.Sprintf("DELETE FROM %s;", table)
			_, err := db.Exec(deleteQuery)
			if err != nil {
				log.Printf("Failed to execute delete statement for table (%s): %v\n", table, err)
			} else {
				//log.Printf("Successfully cleared table: %s\n", table)
			}
		} else {
			log.Printf("Table does not exist, skipping deletion: %s\n", table)
		}
	}
	return nil
}

func ClearPreCheckForPendingData(db *sql.DB) error {
	tables := []string{"invoice_settings", "invoice_templates", "oms_user", "pos_devices", "rcpt_channels", "captain_master", "users", "items", "item_category", "cap_version"} //"tax",

	for _, table := range tables {
		// Check if the table exists
		exists, err := tableExists(db, table)
		if err != nil {
			return fmt.Errorf("failed to check if table exists (%s): %v", table, err)
		}

		if exists {
			// If the table exists, proceed to delete all rows
			deleteQuery := fmt.Sprintf("DELETE FROM %s;", table)
			_, err := db.Exec(deleteQuery)
			if err != nil {
				log.Printf("Failed to execute delete statement for table (%s): %v\n", table, err)
			} else {
				//log.Printf("Successfully cleared table: %s\n", table)
			}
		} else {
			log.Printf("Table does not exist, skipping deletion: %s\n", table)
		}
	}
	return nil
}

func ClearPostCheckForPendingData(db *sql.DB) error {
	tables := []string{"order_items", "table_kot", "invoice_master", "tables", "table_section"}

	for _, table := range tables {
		// Check if the table exists
		exists, err := tableExists(db, table)
		if err != nil {
			return fmt.Errorf("failed to check if table exists (%s): %v", table, err)
		}

		if exists {
			// If the table exists, proceed to delete all rows
			deleteQuery := fmt.Sprintf("DELETE FROM %s;", table)
			_, err := db.Exec(deleteQuery)
			if err != nil {
				log.Printf("Failed to execute delete statement for table (%s): %v\n", table, err)
			} else {
				log.Printf("Successfully cleared table: %s\n", table)
			}
		} else {
			log.Printf("Table does not exist, skipping deletion: %s\n", table)
		}
	}

	return nil
}

// ResetDayStartData truncates specific transaction tables and updates the 'tables' status.
// This is typically used for preparing the system for a new operational day.
func ResetPendingOrderData(db *sql.DB) error {
	// Tables to be truncated (cleared completely)
	tablesToTruncate := []string{"order_items", "table_kot", "invoice_master"}

	// --- Truncate Tables ---
	for _, table := range tablesToTruncate {
		exists, err := tableExists(db, table)
		if err != nil {
			return fmt.Errorf("failed to check if table exists (%s) for truncation: %v", table, err)
		}

		if exists {
			// Use DELETE FROM for maximum compatibility (works for all SQL DBs)
			deleteQuery := fmt.Sprintf("DELETE FROM %s;", table)
			_, err := db.Exec(deleteQuery)
			if err != nil {
				// Log the error but continue to try clearing other tables
				log.Printf("ERROR: Failed to delete all rows from table '%s': %v\n", table, err)
			} else {
				log.Printf("Successfully cleared table: %s\n", table)

				// This is equivalent to TRUNCATE's auto-increment reset behavior.
				resetSequenceQuery := fmt.Sprintf("DELETE FROM sqlite_sequence WHERE name='%s';", table)
				_, err := db.Exec(resetSequenceQuery)
				if err != nil {
					log.Printf("WARNING: Failed to reset auto-increment sequence for SQLite table '%s': %v\n", table, err)
				} else {
					log.Printf("Successfully reset auto-increment sequence for SQLite table: %s\n", table)
				}
			}
		} else {
			log.Printf("Table '%s' does not exist, skipping clearing.\n", table)
		}
	}

	// --- Update 'tables' table status ---
	tableName := "tables"
	exists, err := tableExists(db, tableName)
	if err != nil {
		return fmt.Errorf("failed to check if table exists (%s) for update: %v", tableName, err)
	}

	if exists {
		// Update 'status' column to 1 for all rows in the 'tables' table.
		updateQuery := fmt.Sprintf(`UPDATE %s SET tab_status = 1, inv_id = -1`, tableName)
		_, err := db.Exec(updateQuery)
		if err != nil {
			return fmt.Errorf("failed to update status in table '%s': %v", tableName, err)
		}
		log.Printf("Successfully updated all rows in table '%s' to status = 1.\n", tableName)
	} else {
		log.Printf("Table '%s' does not exist, skipping status update.\n", tableName)
	}

	return nil // All operations attempted, return nil on overall success
}

type InvoiceData struct {
	PendingCollectionInvoices []InvoiceMaster
	RunningInvoices           []InvoiceMaster
}

func CheckForLocalPendingData(db *sql.DB) (InvoiceData, error) {
	var data InvoiceData

	// Query for pending invoices
	pendingQuery := `
		SELECT * FROM invoice_master 
		WHERE inv_status = 9 AND inv_flag = 9 AND pymt_status = 0
	`
	pendingRows, err := db.Query(pendingQuery)
	if err != nil {
		return data, fmt.Errorf("error querying pending invoices: %v", err)
	}
	defer pendingRows.Close()

	// Query for running invoices
	runningQuery := `
		SELECT * FROM invoice_master 
		WHERE inv_status = 0 AND inv_flag = 0
	`
	runningRows, err := db.Query(runningQuery)
	if err != nil {
		return data, fmt.Errorf("error querying running invoices: %v", err)
	}
	defer runningRows.Close()

	// Process pending invoices
	for pendingRows.Next() {
		var invoice InvoiceMaster
		err := scanInvoice(pendingRows, &invoice)
		if err != nil {
			log.Printf("Error scanning pending invoice: %v", err)
			continue
		}
		//fmt.Println("Pending Invoice: ", invoice)
		data.PendingCollectionInvoices = append(data.PendingCollectionInvoices, invoice)
	}

	// Process running invoices
	for runningRows.Next() {
		var invoice2 InvoiceMaster
		err := scanInvoice(runningRows, &invoice2)
		if err != nil {
			log.Printf("Error scanning running invoice: %v", err)
			continue
		}
		//fmt.Println("Running Invoice: ", invoice2)
		data.RunningInvoices = append(data.RunningInvoices, invoice2)
	}

	return data, nil
}

type PendingInvoiceData struct {
	PendingCollectionCount int `json:"pending_collection_inv"`
	RunningInvoicesCount   int `json:"running_inv"`
}

func CountLocalPendingData(db *sql.DB) (PendingInvoiceData, error) {
	var data PendingInvoiceData

	// Query for count of pending invoices
	pendingQuery := `
        SELECT COUNT(*) FROM invoice_master
        WHERE inv_status = 9 AND inv_flag = 9 AND pymt_status = 0
    `
	err := db.QueryRow(pendingQuery).Scan(&data.PendingCollectionCount)
	if err != nil {
		return data, fmt.Errorf("error counting pending invoices: %v", err)
	}

	// Query for count of running invoices
	runningQuery := `
        SELECT COUNT(*) FROM invoice_master
        WHERE inv_status = 0 AND inv_flag = 0
    `
	err = db.QueryRow(runningQuery).Scan(&data.RunningInvoicesCount)
	if err != nil {
		return data, fmt.Errorf("error counting running invoices: %v", err)
	}

	return data, nil
}

func CountPendingSyncInvoices(db *sql.DB) (int, error) {
	var count int

	query := `
        SELECT COUNT(*) FROM invoice_master
        WHERE inv_status = 9 AND inv_flag = 9
    `
	err := db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("error counting pending sync invoices: %v", err)
	}

	return count, nil
}

func scanInvoice(rows *sql.Rows, invoice *InvoiceMaster) error {
	return rows.Scan(
		&invoice.Id, &invoice.InvFlag, &invoice.InvTmplId, &invoice.Invoicing,
		&invoice.InvSrNo, &invoice.InvId, &invoice.InvNo, &invoice.OmsDate,
		&invoice.OmsDateId, &invoice.LastInstance, &invoice.TableId, &invoice.TabLabel,
		&invoice.InvDate, &invoice.UserId, &invoice.CustName, &invoice.CustAdd,
		&invoice.CustMobile, &invoice.NoOfPpl, &invoice.CustGstNo, &invoice.InvNcv,
		&invoice.InvDiscCodeId, &invoice.InvDiscType, &invoice.DiscountPercentage,
		&invoice.InvDisc, &invoice.InvAmtBfTax, &invoice.InvTax, &invoice.InvTaxAmt,
		&invoice.ItemTotalAmt, &invoice.InvTotalAmt, &invoice.RoundOff, &invoice.InvStatus,
		&invoice.PymtStatus, &invoice.Updated, &invoice.InvType, &invoice.Receipt,
		&invoice.CustCatId, &invoice.OrderClosed, &invoice.OrderClosedBy, &invoice.InvById,
		&invoice.PymtRcvdById, &invoice.ShortName, &invoice.InvBy, &invoice.PymtRcvdBy,
		&invoice.CreatedBy, &invoice.UpdatedBy, &invoice.UpdatedAt, &invoice.CreatedAt,
		&invoice.SoftDelete, &invoice.SoftDeleteAt, &invoice.SoftDeleteBy,
	)
}

func StoreInoviceSettingsinDB(db *sql.DB, data map[string]interface{}) error {
	// Create tables if they don't exist
	createInvoiceSettingsTable := `
        CREATE TABLE IF NOT EXISTS invoice_settings (
            id INTEGER PRIMARY KEY,
            def_inv_tmpl INTEGER,
            en_token INTEGER,
            fssi_lic_no TEXT,
            inv_template TEXT,
            resto_gst_no TEXT,
            resto_gst_type TEXT,
            sac_code TEXT
        )
    `
	_, err := db.Exec(createInvoiceSettingsTable)
	if err != nil {
		return fmt.Errorf("failed to create invoice_settings table: %v", err)
	}

	createInvoiceTemplatesTable := `
        CREATE TABLE IF NOT EXISTS invoice_templates (
            id INTEGER PRIMARY KEY,
            cgst TEXT,
            igst TEXT,
            inv_foot_note TEXT,
            inv_no_len INTEGER,
            inv_no_start INTEGER,
            inv_prfx TEXT,
            inv_sufx TEXT,
            inv_template TEXT,
            inv_title TEXT,
            inv_top_note TEXT,
            invoicing INTEGER,
            pos_id INTEGER,
            pymt_qrc TEXT,
            sgst TEXT,
            show_tip INTEGER
        )
    `
	_, err = db.Exec(createInvoiceTemplatesTable)
	if err != nil {
		return fmt.Errorf("failed to create invoice_templates table: %v", err)
	}

	// Extract invoice_settings data
	invoiceSettings := data["invoice_settings"].(map[string]interface{})
	invSettings := invoiceSettings["inv_settings"].(map[string]interface{})

	// Insert or replace data into invoice_settings table
	insertOrReplaceInvSettings := `
        INSERT OR REPLACE INTO invoice_settings (id, def_inv_tmpl, en_token, fssi_lic_no, inv_template, resto_gst_no, resto_gst_type, sac_code)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?)
    `
	_, err = db.Exec(insertOrReplaceInvSettings,
		invSettings["id"],
		invSettings["def_inv_tmpl"],
		invSettings["en_token"],
		invSettings["fssi_lic_no"],
		invSettings["inv_template"],
		invSettings["resto_gst_no"],
		invSettings["resto_gst_type"],
		invSettings["sac_code"],
	)
	if err != nil {
		return fmt.Errorf("failed to insert or replace into invoice_settings table: %v", err)
	}

	// Extract invoice_templates data
	invoiceTemplates := invoiceSettings["invoice_templates"].([]interface{})

	// Insert or replace data into invoice_templates table
	insertOrReplaceInvTemplates := `
        INSERT OR REPLACE INTO invoice_templates (id, cgst, igst, inv_foot_note, inv_no_len, inv_no_start, inv_prfx, inv_sufx, inv_template, inv_title, inv_top_note, invoicing, pos_id, pymt_qrc, sgst, show_tip)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `
	for _, template := range invoiceTemplates {
		tmpl := template.(map[string]interface{})
		_, err = db.Exec(insertOrReplaceInvTemplates,
			tmpl["id"],
			tmpl["cgst"],
			tmpl["igst"],
			tmpl["inv_foot_note"],
			tmpl["inv_no_len"],
			config.LatestLisn,
			tmpl["inv_prfx"],
			tmpl["inv_sufx"],
			tmpl["inv_template"],
			tmpl["inv_title"],
			tmpl["inv_top_note"],
			tmpl["invoicing"],
			tmpl["pos_id"],
			tmpl["pymt_qrc"],
			tmpl["sgst"],
			tmpl["show_tip"],
		)
		if err != nil {
			return fmt.Errorf("failed to insert or replace into invoice_templates table: %v", err)
		}
	}

	//fmt.Println("Data successfully stored in database")
	return nil
}

func StoreOmsUserInDatabase(db *sql.DB, data map[string]interface{}) error {

	// Create oms_user table if it doesn't exist
	createOmsUserTable := `
        CREATE TABLE IF NOT EXISTS oms_user (
            user_id INTEGER PRIMARY KEY,
            role_name TEXT,
            name TEXT,
            role_id INTEGER,
            short_name TEXT,
            user_name TEXT
        )
    `
	_, err := db.Exec(createOmsUserTable)
	if err != nil {
		return fmt.Errorf("failed to create oms_user table: %v", err)
	}

	// Extract oms_user data
	omsUsers := data["oms_user"].([]interface{})

	// Insert or replace data into oms_user table
	insertOrReplaceOmsUser := `
        INSERT OR REPLACE INTO oms_user (user_id, role_name, name, role_id, short_name, user_name)
        VALUES (?, ?, ?, ?, ?, ?)
    `
	for _, user := range omsUsers {
		usr := user.(map[string]interface{})
		_, err = db.Exec(insertOrReplaceOmsUser,
			usr["user_id"],
			usr["role_name"],
			usr["name"],
			usr["role_id"],
			usr["short_name"],
			usr["user_name"],
		)
		if err != nil {
			return fmt.Errorf("failed to insert or replace into oms_user table: %v", err)
		}
	}

	fmt.Println("OMS user data successfully stored in database")
	return nil
}

func StoreRcptChannelsInDatabase(db *sql.DB, data map[string]interface{}) error {

	// Create rcpt_channels table if it doesn't exist
	createRcptChannelsTable := `
        CREATE TABLE IF NOT EXISTS rcpt_channels (
            id INTEGER PRIMARY KEY,
            is_show INTEGER,
            rcpt_ch TEXT
        )
    `
	_, err := db.Exec(createRcptChannelsTable)
	if err != nil {
		return fmt.Errorf("failed to create rcpt_channels table: %v", err)
	}

	// Extract rcpt_channels data
	rcptChannelsData, exists := data["rcpt_channels"]
	if !exists {
		return fmt.Errorf("rcpt_channels data not found")
	}

	// Insert or replace data into rcpt_channels table
	insertOrReplaceRcptChannels := `
        INSERT OR REPLACE INTO rcpt_channels (id, is_show, rcpt_ch)
        VALUES (?, ?, ?)
    `
	rcptChannels := rcptChannelsData.([]interface{})
	for _, channel := range rcptChannels {
		ch := channel.(map[string]interface{})
		_, err = db.Exec(insertOrReplaceRcptChannels,
			ch["id"],
			ch["is_show"],
			ch["rcpt_ch"],
		)
		if err != nil {
			return fmt.Errorf("failed to insert or replace into rcpt_channels table: %v", err)
		}
	}

	//fmt.Println("rcpt_channels data successfully stored in database")
	return nil
}

func StoreKichenCategoryInDatabase(db *sql.DB, data map[string]interface{}) error {

	// Create rcpt_channels table if it doesn't exist
	createKitCatTable := `
        CREATE TABLE IF NOT EXISTS kitchen_category (
            id INTEGER PRIMARY KEY,
            kitchen_cat_name Text,
            printer_name TEXT
        )
    `
	_, err := db.Exec(createKitCatTable)
	if err != nil {
		return fmt.Errorf("failed to create rcpt_channels table: %v", err)
	}

	// Extract rcpt_channels data
	kitCatData, exists := data["item_kitchen_cat"]
	if !exists {
		return fmt.Errorf("kitchen category data not found")
	}

	// Insert or replace data into rcpt_channels table
	insertOrReplaceKitCat := `
        INSERT OR REPLACE INTO kitchen_category (id, kitchen_cat_name)
        VALUES (?, ?)
    `
	kitCategoryData := kitCatData.([]interface{})
	for _, cat := range kitCategoryData {
		ch := cat.(map[string]interface{})
		_, err = db.Exec(insertOrReplaceKitCat,
			ch["id"],
			ch["item_kitchen_cat"],
		)
		if err != nil {
			return fmt.Errorf("failed to insert or replace into kitchen Category table: %v", err)
		}
	}

	// Ensure the "other" category with ID 0 is always present
	_, err = db.Exec(insertOrReplaceKitCat, 0, "Other")
	if err != nil {
		return fmt.Errorf("failed to insert or replace 'other' category: %v", err)
	}

	//fmt.Println("Kitchen category data successfully stored in database")
	return nil
}

func StoreRestoProfileInDatabase(db *sql.DB, data map[string]interface{}) error {

	// Create rcpt_channels table if it doesn't exist
	createRestoProfileTable := `
        CREATE TABLE IF NOT EXISTS resto_profile (
            id INTEGER PRIMARY KEY,
            resto_type INTEGER,
            resto_name TEXT,
			resto_cp_mobile TEXT,
			resto_add TEXT,
			resto_cp TEXT,
			resto_pin TEXT,
			resto_city
        )
    `
	_, err := db.Exec(createRestoProfileTable)
	if err != nil {
		return fmt.Errorf("failed to create resto_profile table: %v", err)
	}

	// Extract rcpt_channels data
	restoProfileData, exists := data["resto_profile"].(map[string]interface{})
	//fmt.Println("Resto name is: ", restoProfileData["resto_name"])
	if !exists {
		return fmt.Errorf("resto_profile data not found")
	}

	// Insert or replace data into rcpt_channels table
	insertOrReplaceRestoProfile := `
        INSERT OR REPLACE INTO resto_profile (id, resto_type, resto_name,resto_cp_mobile,resto_add,resto_cp,resto_pin,resto_city)
        VALUES (?, ?, ?, ?, ?,?,?,?)
    `
	_, err = db.Exec(insertOrReplaceRestoProfile, restoProfileData["id"], restoProfileData["resto_type"], restoProfileData["resto_name"], restoProfileData["resto_cp_mobile"], restoProfileData["resto_add"], restoProfileData["resto_cp"], restoProfileData["resto_pin"], restoProfileData["resto_city"])
	if err != nil {
		return fmt.Errorf("failed to insert or replace into resto_profile table: %v", err)
	}
	//fmt.Println("rcpt_channels data successfully stored in database")
	return nil
}

func StoreMenuInDatabase(db *sql.DB, dataArr []interface{}) error {

	fmt.Println("Start Stored Menu Items in Data===> ", dataArr)

	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS item_category (
		id INTEGER PRIMARY KEY,
		category_name TEXT UNIQUE
	)`)
	if err != nil {
		return fmt.Errorf("failed to create item_category table: %v", err)
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS items (
		id INTEGER PRIMARY KEY,
		item_cat_id INTEGER,
		is_nonveg INTEGER,
		item_name TEXT,
		item_price REAL,
		kitchen_cat_id INTEGER,
		menu_type INTEGER,
		sp_inst TEXT,
		price_tmpl TEXT,
		is_fsi INTEGER,
		item_tax TEXT,
		tax_ids TEXT,
		tax_tmpl_id INTEGER,
		tax_tmpl_mast_id INTEGER,
		delivery_time INTEGER,
		is_na INTEGER DEFAULT 0
	)`)
	if err != nil {
		return fmt.Errorf("failed to create items table: %v", err)
	}

	convertedData, err := utils.ConvertToOutputMenuCategory(dataArr)
	if err != nil {
		return fmt.Errorf("failed to convert menu category: %v", err)
	}

	for _, category := range convertedData {

		_, err = db.Exec(`
			INSERT OR IGNORE INTO item_category (id, category_name) VALUES (?, ?)
		`, category.ItemCatID, category.CategoryName)
		if err != nil {
			return fmt.Errorf("failed to insert item_category: %v", err)
		}

		for _, item := range category.Items {

			taxIDsStr := ""

			_, err = db.Exec(`
				INSERT OR REPLACE INTO items (
					id, item_cat_id, is_nonveg, item_name, item_price, kitchen_cat_id,
					menu_type, sp_inst, price_tmpl, is_fsi, item_tax, tax_ids,
					tax_tmpl_id, tax_tmpl_mast_id, delivery_time, is_na
				) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`,
				item.ID, category.ItemCatID, item.IsNonVeg, item.ItemName, item.ItemPrice,
				item.KitchenCatID, item.MenuType, item.SpInst, item.PriceTmpl, item.IsFsi, item.ItemTax,
				taxIDsStr, item.TaxTmplID, item.TaxTmplMastID, item.DeliveryTime, item.IsNotAvailable)
			if err != nil {
				return fmt.Errorf("failed to insert item: %v", err)
			}
		}
	}

	return nil
}

func StoreNewTablesInDatabase(db *sql.DB, dataArr map[string]interface{}) error {

	// Create the tables table if not exists
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS tables (
		id INTEGER PRIMARY KEY,
		tab_label TEXT,
		tab_type INTEGER,
		tab_status INTEGER,
		seating INTEGER,
		section_id INTEGER,
		order_type INTEGER,
		inv_id INTEGER DEFAULT -1,
		oiid INTEGER DEFAULT 0
	)`)
	if err != nil {
		return fmt.Errorf("failed to create tables StoreNewTablesInDatabase: %v", err)
	}

	// Iterate over data and insert into the tables table
	tables := dataArr["tables"].([]interface{})
	for _, item := range tables {
		data, ok := item.(map[string]interface{})
		if !ok {
			return fmt.Errorf("unexpected data format")
		}

		idFloat, ok := data["id"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse id as float64")
		}
		id := int(idFloat)

		tabLabel, ok := data["tab_label"].(string)
		if !ok {
			return fmt.Errorf("failed to parse tab_label as string")
		}

		tabTypeFloat, ok := data["tab_type"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse tab_type as float64")
		}
		tabType := int(tabTypeFloat)

		/* tabStatusInt, ok := data["tab_status"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse tab-status as float64")
		} */
		tabStatusInt := 1

		seating, ok := data["seating"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse seating as int")
		}

		section_id, ok := data["section_id"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse section_id as int")
		}

		order_type, ok := data["order_type"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse order_type as int")
		}
		// Insert data into tables table

		_, err := db.Exec("INSERT OR REPLACE INTO tables (id, tab_label, tab_type,tab_status,seating,section_id,order_type) VALUES (?, ?, ?,?,?,?,?)", id, tabLabel, tabType, tabStatusInt, int(seating), int(section_id), int(order_type))
		if err != nil {
			return fmt.Errorf("failed to insert data into tables table: %v", err)
		}
	}

	//fmt.Println("New Tables inserted successfully into the tables table.")

	tabSections := dataArr["tab_sections"].([]interface{})

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS table_section (
		id INTEGER PRIMARY KEY,
		section TEXT,
		order_type INTEGER,
		tab_type INTEGER,
		pt_id INTEGER,
		disp_order INTEGER
	)`)
	if err != nil {
		return fmt.Errorf("failed to create table_section table: %v", err)
	}

	for _, section := range tabSections {
		data, ok := section.(map[string]interface{})
		if !ok {
			return fmt.Errorf("unexpected data format")
		}

		id, ok := data["id"].(float64) // JSON numbers are typically parsed as float64
		if !ok {
			return fmt.Errorf("failed to parse id as number")
		}

		section, ok := data["section"].(string)
		if !ok {
			return fmt.Errorf("failed to parse section as string")
		}

		orderType, ok := data["order_type"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse order_type as number")
		}

		tabType, ok := data["tab_type"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse tab_type as number")
		}

		ptId, ok := data["pt_id"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse pt_id as number")
		}

		dispOrder, ok := data["disp_order"].(float64)
		if !ok {
			return fmt.Errorf("failed to parse disp_order as number")
		}

		_, err = db.Exec(`INSERT OR REPLACE INTO table_section (id, section, order_type, tab_type, pt_id, disp_order) 
						VALUES (?, ?, ?, ?, ?, ?)`,
			int(id), section, int(orderType), int(tabType), int(ptId), int(dispOrder))
		if err != nil {
			return fmt.Errorf("failed to insert data into table_section: %v", err)
		}

	}

	return nil
}

func StoreCaptainVersionInDatabase(db *sql.DB, dataArr []interface{}) error {
	if dataArr == nil || len(dataArr) == 0 {
		log.Println("INFO: No Captain version data provided to store. Skipping.")
		return nil
	}

	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS cap_version (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ver_name TEXT NOT NULL,
			ver_date TEXT NOT NULL,
			ver_code TEXT NOT NULL,
			product_id INTEGER NOT NULL,
			forced INTEGER NOT NULL DEFAULT 0,
			dwn_link TEXT NOT NULL,
			ver_msg TEXT, 
			created_at TEXT NOT NULL
		)`)
	if err != nil {
		return fmt.Errorf("failed to create cap_version table: %w", err)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction for cap_version: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`INSERT OR REPLACE INTO cap_version 
	(ver_name, ver_date, ver_code, product_id, forced, dwn_link, ver_msg, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare insert statement for cap_version: %w", err)
	}
	defer stmt.Close()

	for i, item := range dataArr {
		versionMap, ok := item.(map[string]interface{})
		if !ok {
			log.Printf("WARNING: Data item at index %d is not a map[string]interface{}. Skipping.", i)
			continue
		}

		verName, ok := versionMap["ver_name"].(string)
		if !ok {
			log.Printf("WARNING: Missing or invalid 'ver_name' for item at index %d. Skipping.", i)
			continue
		}

		verDate, ok := versionMap["ver_date"].(string)
		if !ok {
			log.Printf("WARNING: Missing or invalid 'ver_date' for item at index %d. Skipping.", i)
			continue
		}

		verCode, ok := versionMap["ver_code"].(string)
		if !ok {
			log.Printf("WARNING: Missing or invalid 'ver_code' for item at index %d. Skipping.", i)
			continue
		}

		productIDFloat, ok := versionMap["product_id"].(float64)
		if !ok {
			log.Printf("WARNING: Missing or invalid 'product_id' for item at index %d. Skipping.", i)
			continue
		}
		productID := int64(productIDFloat)

		forcedFloat, ok := versionMap["forced"].(float64)
		if !ok {
			log.Printf("WARNING: Missing or invalid 'forced' for item at index %d. Defaulting to 0.", i)
			forcedFloat = 0 // Default
		}
		forced := int64(forcedFloat)

		dwnLink, ok := versionMap["dwn_link"].(string)
		if !ok {
			log.Printf("WARNING: Missing or invalid 'dwn_link' for item at index %d. Skipping.", i)
			continue
		}

		verMsg, ok := versionMap["ver_msg"].(string)
		if !ok {
			// If it's an array of strings, you might need to json.Marshal it back to string
			if msgArr, isArr := versionMap["ver_msg"].([]interface{}); isArr {
				msgJSON, err := json.Marshal(msgArr)
				if err == nil {
					verMsg = string(msgJSON)
				} else {
					log.Printf("WARNING: Failed to marshal 'ver_msg' array to JSON for item at index %d.", i)
					verMsg = ""
				}
			} else {
				log.Printf("WARNING: Missing or invalid 'ver_msg' for item at index %d. Defaulting to empty string.", i)
				verMsg = ""
			}
		}

		createdAt := time.Now().Format("2006-01-02 15:04:05") // Current timestamp

		_, err = stmt.Exec(verName, verDate, verCode, productID, forced, dwnLink, verMsg, createdAt)
		if err != nil {
			log.Printf("ERROR: Failed to insert/replace Captain version for '%s' (index %d): %v", verName, i, err)
			return fmt.Errorf("failed to insert Captain version: %w", err) // Rollback will be handled by defer
		}
	}

	err = tx.Commit() // Commit the transaction
	if err != nil {
		return fmt.Errorf("failed to commit transaction for cap_version: %w", err)
	}

	log.Println("Captain version data inserted/updated successfully into 'cap_version' table.")
	return nil
}

func StorePOSDevicesInDatabase(db *sql.DB, dataArr []interface{}) error {
	if dataArr == nil {
		return fmt.Errorf("no pos devices in database")
	}

	// Create the pos_devices table
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS pos_devices (
        def_inv_tmpl_id INTEGER,
        en INTEGER,
        id INTEGER PRIMARY KEY,
        pos_device_id TEXT,
        pos_name TEXT
    )`)
	if err != nil {
		return fmt.Errorf("failed to create pos_devices table: %v", err)
	}
	// Iterate over the dataArr and insert each device into the pos_devices table
	for _, device := range dataArr {
		deviceMap, ok := device.(map[string]interface{})
		if !ok {
			return fmt.Errorf("failed to assert device as map[string]interface{}")
		}

		defInvTmplID, ok := deviceMap["def_inv_tmpl_id"].(float64)
		if !ok {
			return fmt.Errorf("failed to assert def_inv_tmpl_id as float64")
		}

		en, ok := deviceMap["en"].(float64)
		if !ok {
			return fmt.Errorf("failed to assert en as float64")
		}

		id, ok := deviceMap["id"].(float64)
		if !ok {
			return fmt.Errorf("failed to assert id as float64")
		}

		posDeviceID, ok := deviceMap["pos_device_id"].(string)
		if !ok {
			return fmt.Errorf("failed to assert pos_device_id as string")
		}

		posName, ok := deviceMap["pos_name"].(string)
		if !ok {
			return fmt.Errorf("failed to assert pos_name as string")
		}

		// Insert the device into the pos_devices table
		_, err = db.Exec(`INSERT OR REPLACE INTO pos_devices (def_inv_tmpl_id, en, id, pos_device_id, pos_name)
            VALUES (?, ?, ?, ?, ?)`,
			int(defInvTmplID), int(en), int(id), posDeviceID, posName)
		if err != nil {
			return fmt.Errorf("failed to insert device into pos_devices table: %v", err)
		}
	}

	return nil
}

func StorePromoDiscInDatabase(db *sql.DB, dataArr []interface{}) error {

	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS promo_disc (
        coupon_code TEXT,
        coupon_name TEXT,
        disc INTEGER,
        disc_type INTEGER,
        id INTEGER PRIMARY KEY,
        status INTEGER
    )`)
	if err != nil {
		return fmt.Errorf("failed to create promo_disc table: %v", err)
	}

	if dataArr == nil {
		log.Println("promo_disc: No data in promo disc, no need to worry.")
		return nil
	}
	for _, promo := range dataArr {
		promoMap, ok := promo.(map[string]interface{})
		if !ok {
			return fmt.Errorf("failed to assert promo as map[string]interface{}")
		}

		couponCode, ok := promoMap["coupon_code"].(string)
		if !ok {
			return fmt.Errorf("failed to assert coupon_code as string")
		}

		couponName, ok := promoMap["coupon_name"].(string)
		if !ok {
			return fmt.Errorf("failed to assert coupon_name as string")
		}

		disc, ok := promoMap["disc"].(float64)
		if !ok {
			return fmt.Errorf("failed to assert disc as float64")
		}

		discType, ok := promoMap["disc_type"].(float64)
		if !ok {
			return fmt.Errorf("failed to assert disc_type as float64")
		}

		id, ok := promoMap["id"].(float64)
		if !ok {
			return fmt.Errorf("failed to assert id as float64")
		}

		status, ok := promoMap["status"].(float64)
		if !ok {
			return fmt.Errorf("failed to assert status as float64")
		}

		_, err = db.Exec(`INSERT OR REPLACE INTO promo_disc (coupon_code, coupon_name, disc, disc_type, id, status)
            VALUES (?, ?, ?, ?, ?, ?)`,
			couponCode, couponName, int(disc), int(discType), int(id), int(status))
		if err != nil {
			return fmt.Errorf("failed to insert promo into promo_disc table: %v", err)
		}
	}

	//fmt.Println("Data inserted successfully into the promo_disc table.")
	return nil
}

// ConvertRowsToJSONArray takes raw SQL rows and returns JSON-serializable []map[string]interface{}
func ConvertRowsToJSONArray(rows *sql.Rows) ([]map[string]interface{}, error) {
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("columns error: %v", err)
	}

	result := []map[string]interface{}{}

	// Create slice of interface{} to scan into
	for rows.Next() {
		columnPointers := make([]interface{}, len(columns))
		columnValues := make([]interface{}, len(columns))

		for i := range columnPointers {
			columnPointers[i] = &columnValues[i]
		}

		if err := rows.Scan(columnPointers...); err != nil {
			return nil, fmt.Errorf("scan error: %v", err)
		}

		rowMap := make(map[string]interface{})
		for i, colName := range columns {
			val := columnValues[i]

			// Clean nil/sql.Null* types
			switch v := val.(type) {
			case nil:
				rowMap[colName] = nil
			case []byte:
				rowMap[colName] = string(v) // convert []byte (e.g., TEXT) to string
			default:
				rowMap[colName] = v
			}
		}

		result = append(result, rowMap)
	}

	return result, nil
}

func CalculateInvoice(db database.DBExecutor, tableId int) error {
	//fmt.Println("Inside calculate invoice CalculateInvoice===========+++++")

	var err error
	var table Table

	table, err = GetTableByID(db, tableId)
	if err != nil {
		return err
	}
	invId := table.InvId

	return CalculateInvoiceByInvId(db, invId)
}

func CalculateInvoiceByInvId(db database.DBExecutor, invId int) error {
	kots, err := GetKotsByInvId(db, invId, false)
	if err != nil {
		return err
	}
	invDetails, _ := GetInvoiceByID(db, invId)

	invoicing := invDetails.Invoicing // 2 for Inclusive, 1 for Exclusive
	//fmt.Println("Inside calculate invoicing Type : ", invoicing)

	// 1. Calculate the initial gross total (sum of itemPrice * itemQty)
	// This variable will be used for `item_total_amt` in the database.
	var grossTotalBeforeDiscountAndTax float64 = 0

	for _, kot := range kots {

		// Skip KOTs marked as soft deleted
		if kot.SoftDelete.Valid && kot.SoftDelete.Int64 != 0 {
			continue
		}
		for _, item := range kot.Item {
			// Only include non-complimentary (NCV) items in the gross total
			if item.KotNcv == 0 && item.SoftDelete == 0 {
				grossTotalBeforeDiscountAndTax += item.ItemPrice * float64(item.ItemQty)
			}
		}
	}
	//fmt.Printf("Gross Total (before discount & tax): %.2f\n", grossTotalBeforeDiscountAndTax)

	// 2. Calculate the discount percentage
	var discountPercentage float64 = 0
	var discountAmount float64 = 0
	discountVal := invDetails.DiscountPercentage.Float64
	discountType := invDetails.InvDiscType.Int64

	switch discountType {
	case 1: // Flat amount discount
		if grossTotalBeforeDiscountAndTax > 0 { // Avoid division by zero
			discountPercentage = (discountVal / grossTotalBeforeDiscountAndTax) * 100
			discountAmount = discountVal
		}
	case 2: // Percentage discount
		discountPercentage = discountVal
		discountAmount = ((grossTotalBeforeDiscountAndTax * discountPercentage) / 100)
	default: // No discount
		discountPercentage = 0
		discountAmount = 0
	}

	if invDetails.InvNcv != 0 && invDetails.InvDiscType.Int64 == 9 {
		// fmt.Println("Customer is not regular")
		discountPercentage = 100
		discountType = 2
		discountAmount = grossTotalBeforeDiscountAndTax
	}

	//fmt.Printf("Discount Percentage: %.2f%%\n", discountPercentage)

	// 3. Calculate totals after discount and taxes
	var totalAmountAfterDiscount float64 = 0 // This will be the base for tax calculation
	var totalTaxesCalculated float64 = 0     // Accumulates all taxes
	var numOrders int = 0                    // Total number of items/orders

	TotalTaxesByTaxID := make(map[int]float64)
	TotalTaxesByTaxRate := make(map[int]float64)
	TotalTaxesByTaxName := make(map[int]string)

	for _, kot := range kots {

		// Skip KOTs marked as soft deleted
		if kot.SoftDelete.Valid && kot.SoftDelete.Int64 != 0 {
			continue
		}

		for i, item := range kot.Item {
			if item.SoftDelete != 0 {
				continue
			}
			numOrders += item.ItemQty // Increment order count by item quantity

			itemTotalOriginal := item.ItemPrice * float64(item.ItemQty) // Total for this item before any discount

			// Apply discount to non-complimentary items
			var itemRateAfterDiscount float64
			var itemDiscAmt float64

			if item.KotNcv == 0 { // Apply discount only if not a complimentary item
				itemRateAfterDiscount = itemTotalOriginal * (1 - (discountPercentage / 100))
				itemDiscAmt = itemTotalOriginal - itemRateAfterDiscount
			} else { // Complimentary item, no discount, no price contribution
				itemRateAfterDiscount = 0
				itemDiscAmt = itemTotalOriginal // Full original amount is the discount
				kot.Item[i].ItemDiscType = 9    // Assuming 9 means complimentary/NCV discount type
				kot.Item[i].ItemDiscPct = 100   // 100% discount for NCV
			}

			// Accumulate the amount after discount for non-complimentary items
			totalAmountAfterDiscount += itemRateAfterDiscount

			// Update KotItemJson with calculated discount (if needed, though it's not used later)
			kot.Item[i].ItemDiscAmt = itemDiscAmt

			// Fetch tax IDs for the current menu item (only if not NCV)
			if item.KotNcv == 0 {
				itemTaxes, taxErr := GetTaxMenuItem(db, item.ItemId)
				if taxErr != nil {
					log.Printf("Error fetching taxes for item %d: %v\n", item.ItemId, taxErr)
					continue // Skip tax calculation for this item if error
				}

				for _, tax := range itemTaxes {
					var currentItemTaxAmt float64

					switch invoicing {
					case 2: // Inclusive Tax: Tax is part of itemRateAfterDiscount

						// Handle SGST/CGST special case for inclusive tax if they are combined
						if tax.Name == "SGST" || tax.Name == "CGST" {
							combinedRate := tax.Rate * 2
							if (100 + combinedRate) != 0 { // Avoid division by zero
								currentItemTaxAmt = (itemRateAfterDiscount * combinedRate) / (100 + combinedRate) / 2
							}
						} else {
							if (100 + tax.Rate) != 0 { // Avoid division by zero
								currentItemTaxAmt = (itemRateAfterDiscount * tax.Rate) / (100 + tax.Rate)
							}
						}
					case 1: // Exclusive Tax: Tax is added on top of itemRateAfterDiscount
						// Correct formula for exclusive tax
						currentItemTaxAmt = (itemRateAfterDiscount * tax.Rate) / 100
					}
					TotalTaxesByTaxID[tax.TaxID] += currentItemTaxAmt
					TotalTaxesByTaxRate[tax.TaxID] = tax.Rate
					TotalTaxesByTaxName[tax.TaxID] = tax.Name
					totalTaxesCalculated += currentItemTaxAmt
				}
			}
		}
	}

	// 4. Determine final totals based on invoicing type
	var grandTotal float64 = 0
	var totalBeforeTax float64 = 0

	switch invoicing {
	case 2: // Inclusive Tax
		grandTotal = totalAmountAfterDiscount
		totalBeforeTax = grandTotal - totalTaxesCalculated
	case 1: // Exclusive Tax
		grandTotal = totalAmountAfterDiscount + totalTaxesCalculated
		totalBeforeTax = totalAmountAfterDiscount
	}

	// 5. Apply Round Off
	roundOffAmount := math.Abs(grandTotal - math.Round(grandTotal))
	grandTotal = math.Round(grandTotal)

	/* fmt.Printf("Calculations Summary:\n")
	fmt.Printf("  Total Amount Before Tax (inv_amt_bf_tax): %.2f\n", totalBeforeTax)
	fmt.Printf("  Total Taxes (inv_tax_amt): %.2f\n", totalTaxesCalculated)
	fmt.Printf("  Item Total Amount (item_total_amt - original gross): %.2f\n", grossTotalBeforeDiscountAndTax)
	fmt.Printf("  Grand Total (inv_total_amt): %.2f\n", grandTotal)
	fmt.Printf("  Round Off Amount: %.2f\n", roundOffAmount)
	fmt.Printf("  Invoice ID: %d\n", invId)
	*/

	// Create a slice to hold the tax details
	var invTaxDetails []map[string]interface{}

	// Populate the slice with tax details
	for taxID, taxAmount := range TotalTaxesByTaxID {
		taxRate, err := TotalTaxesByTaxRate[taxID]
		taxName, err := TotalTaxesByTaxName[taxID]
		if !err {
			return fmt.Errorf("failed to TotalTaxesByTaxRate :%v", err)
		}
		taxDetail := map[string]interface{}{
			"tax_id":   taxID,
			"tax_rate": fmt.Sprintf("%.2f", taxRate),
			"tax":      taxName,
			"tax_amt":  fmt.Sprintf("%.2f", taxAmount),
		}

		invTaxDetails = append(invTaxDetails, taxDetail)
	}
	//fmt.println("END FOR TotalTaxesByTaxID")

	// Convert the slice to a JSON string
	invTaxJSON, err := json.Marshal(invTaxDetails)
	if err != nil {
		return fmt.Errorf("failed to marshal inv_tax:%v", err)
	}
	InvTaxJSON := string(invTaxJSON)

	// 6. Update Invoice Master

	if invId != -1 { // Changed from `== -1` to `!= -1` to allow updates for valid IDs
		_, err = db.Exec("UPDATE invoice_master set inv_disc = ?, inv_amt_bf_tax = ?, inv_tax_amt = ?, item_total_amt = ?, inv_total_amt = ?, round_off = ?, inv_tax = ?  WHERE id = ?",
			discountAmount, totalBeforeTax, totalTaxesCalculated, grossTotalBeforeDiscountAndTax, grandTotal, roundOffAmount, InvTaxJSON, invId)
		if err != nil {
			log.Printf("Error updating invoice_master for invId %d: %v\n", invId, err)
			return err
		}
	} else {
		log.Println("Warning: Invoice ID is -1. Skipping invoice_master update.")
	}

	//fmt.Println("End calculate invoice CalculateInvoice===========+++++")
	return nil
}

func CreateInvoice(db database.DBExecutor, table Table, invTmpl InvoiceTemplate, createdBy int) (int, string, error) {
	user, err := GetUserInfos(db) // Assuming GetUserInfos is in your models package
	if err != nil {
		log.Printf("Error getting user infos: %v", err)
		// Handle user info retrieval error, perhaps return or halt.
		return 0, "", fmt.Errorf("Error getting user infos: %w", err)
	}
	log.Println("user: ", user)

	if createdBy == 0 {
		createdBy = user.UserId
	}
	invDateTime := time.Now().Format("2006-01-02 15:04:05")
	res, err := db.Exec(`INSERT INTO invoice_master (
		inv_tmpl_id, invoicing, oms_date, oms_date_id, table_id, tab_label, inv_date, no_of_ppl,
		user_id, inv_type, inv_by_id, short_name, inv_by,
		created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		invTmpl.Id,
		invTmpl.Invoicing,
		user.OmsDate,
		user.OmsDateId,
		table.Id,
		table.TabLabel,
		invDateTime,
		1,
		createdBy,
		table.TabType,
		createdBy,
		user.ShortName,
		user.ShortName,
		createdBy,
		invDateTime,
	)
	if err != nil {
		log.Printf("Failed to insert invoice: %v", err)
		return 0, "", fmt.Errorf("Failed to insert invoice: %w", err)
	}
	newID, _ := res.LastInsertId()
	invID := int(newID)
	// Initialize last_instance as "invID_tableID_1"
	lastInstance := fmt.Sprintf("%d_%d_1", invID, table.Id)
	if _, err = db.Exec(`UPDATE invoice_master SET inv_id=?, last_instance=? WHERE id=?`, invID, lastInstance, invID); err != nil {
		log.Printf("Failed to update invoice last_instance: %v", err)
		return invID, lastInstance, fmt.Errorf("Failed to update invoice last_instance: %w", err)
	}

	// Mark table
	if _, err = db.Exec(`UPDATE tables SET tab_status=2, inv_id=? WHERE id=?`, invID, table.Id); err != nil {
		log.Printf("Failed to update table status: %v", err)
		return invID, lastInstance, fmt.Errorf("Failed to update table status: %w", err)
	}
	return invID, lastInstance, nil
}

func CreateInvoiceforCaptain(db database.DBExecutor, table Table, createdBy int) (int, string) {

	invTmpl, err := GetDefaultInvoiceTemplate(db)
	if err != nil {
		log.Println("failed to fetch Default Invoice Template: %w", err)
	}

	user, err := GetUserInfos(db)
	if err != nil {
		log.Println("Failed to retrieve user info", err)
	}

	invNcv := 0
	DiscountType := 0
	invDateTime := time.Now().Format("2006-01-02 15:04:05")
	res, err := db.Exec(`INSERT INTO invoice_master (
	inv_tmpl_id, invoicing, oms_date, oms_date_id, table_id,tab_label,inv_date,user_id,inv_type,inv_by_id,short_name,inv_by,created_by,created_at,inv_ncv, inv_disc_type, no_of_ppl) VALUES 
	(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?, ?)`, invTmpl.Id, invTmpl.Invoicing, user.OmsDate, user.OmsDateId, table.Id, table.TabLabel, invDateTime, createdBy, table.TabType, createdBy, user.ShortName, user.ShortName, createdBy, invDateTime, invNcv, DiscountType, 1)

	if err != nil {
		log.Println("Failed to insert new invoice", err)
	}
	newId, err := res.LastInsertId()
	if err != nil {
		log.Println("Failed to find last insert Id", err)
	}
	kotNum := 1
	lastInstance := fmt.Sprintf("%d_%d_%d", newId, table.Id, kotNum)
	_, err = db.Exec(`UPDATE invoice_master SET inv_id = ? ,last_instance = ? WHERE id = ?`, newId, lastInstance, newId)
	if err != nil {
		log.Println("Failed to update invoce with last instance", err)
	}
	//fmt.Println("New Invoice ID:- ", newId)
	_, err = db.Exec(`UPDATE tables SET tab_status = 2,inv_id=? WHERE id = ?`, newId, table.Id)
	if err != nil {
		log.Println("Failed to update table invoice id,", err)
	}
	return int(newId), lastInstance

}

func UpdateCustomerDetails(db *sql.DB, invoiceID int, customerName string, customerMobile string, numberOfPersons int, customerGSTNo string) error {
	tx, err := db.Begin()
	if err != nil {
		log.Println("ERROR: failed to begin transaction for customer details update: ", err)
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var existingNumPersons int
	var existingCustName, existingCustMobile, existingCustGSTNo sql.NullString
	err = tx.QueryRow(`
        SELECT 
            COALESCE(no_of_ppl, 1), 
            cust_name, 
            cust_mobile, 
            cust_gst_no 
        FROM invoice_master 
        WHERE id = ?`, invoiceID).Scan(&existingNumPersons, &existingCustName, &existingCustMobile, &existingCustGSTNo)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Printf("WARNING: Invoice with ID %d not found for customer details update.", invoiceID)
			return fmt.Errorf("invoice with ID %d not found", invoiceID)
		}
		log.Println("ERROR: failed to fetch existing customer details for invoice: ", err)
		return fmt.Errorf("failed to fetch existing customer details for invoice: %w", err)
	}

	log.Println("existingNumPersons: ", existingNumPersons, ", numberOfPersons : ", numberOfPersons)
	numPersonsToUpdate := existingNumPersons
	if numberOfPersons != 0 {
		numPersonsToUpdate = numberOfPersons
	}
	log.Println("numPersonsToUpdate: ", numPersonsToUpdate)

	custNameToUpdate := existingCustName.String
	if customerName != "" {
		custNameToUpdate = customerName
	}

	custMobileToUpdate := existingCustMobile.String
	if customerMobile != "" {
		custMobileToUpdate = customerMobile
	}

	custGSTNoToUpdate := existingCustGSTNo.String
	if customerGSTNo != "" {
		custGSTNoToUpdate = customerGSTNo
	}

	_, err = tx.Exec(`
        UPDATE invoice_master 
        SET no_of_ppl = ?, 
            cust_name = ?,
            cust_mobile = ?,
            cust_gst_no = ?
        WHERE id = ?`,
		numPersonsToUpdate,
		custNameToUpdate,
		custMobileToUpdate,
		custGSTNoToUpdate,
		invoiceID)
	if err != nil {
		log.Println("ERROR: failed to update invoice_master customer details: ", err)
		return fmt.Errorf("failed to update invoice_master customer details: %w", err)
	} else {
		log.Printf("INFO: Invoice (ID: %d) customer details updated successfully.", invoiceID)
	}

	if err = tx.Commit(); err != nil {
		log.Println("ERROR: failed to commit transaction for customer details update: ", err)
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func DeleteInvoice(db *sql.DB, invId int) error {

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Get a list of KOT IDs for this invoice
	rows, err := tx.Query("SELECT id FROM table_kot WHERE inv_id = ?", invId)
	if err != nil {
		return fmt.Errorf("failed to get KOT IDs for invoice %d: %w", invId, err)
	}
	defer rows.Close()

	var kotIds []int
	for rows.Next() {
		var kotId int
		if err := rows.Scan(&kotId); err != nil {
			return fmt.Errorf("failed to scan KOT ID: %w", err)
		}
		kotIds = append(kotIds, kotId)
	}

	// Hard delete all order items for the KOTs
	if len(kotIds) > 0 {
		var softDeletedKotItems string
		for i, kotId := range kotIds {
			if i > 0 {
				softDeletedKotItems += ","
			}
			softDeletedKotItems += fmt.Sprintf("%d", kotId)
		}

		deleteItemsQuery := fmt.Sprintf(`
			DELETE FROM order_items
			WHERE kot_id IN (%s)`, softDeletedKotItems)

		_, err := tx.Exec(deleteItemsQuery)
		if err != nil {
			return fmt.Errorf("failed to hard delete order items for invoice %d: %w", invId, err)
		}
	}

	// Hard delete all KOTs for the invoice
	deleteKotsQuery := `
		DELETE FROM table_kot
		WHERE inv_id = ?`

	_, err = tx.Exec(deleteKotsQuery, invId)
	if err != nil {
		return fmt.Errorf("failed to hard delete KOTs for invoice %d: %w", invId, err)
	}

	// Hard delete the invoice itself
	deleteInvoiceQuery := `
		DELETE FROM invoice_master
		WHERE id = ?`

	_, err = tx.Exec(deleteInvoiceQuery, invId)
	if err != nil {
		return fmt.Errorf("failed to hard delete invoice %d: %w", invId, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func PendingCollectionOnlineOrderByInvId(db database.DBExecutor, localInvId int, onlineInvId int, checkTabStatusPaid bool) error {

	// Get a list of KOT IDs for this invoice
	tableRow := db.QueryRow("SELECT table_id FROM invoice_master WHERE id = ?", localInvId)

	var tableId int
	if err := tableRow.Scan(&tableId); err != nil {
		return fmt.Errorf("failed to scan Table ID: %w", err)
	}

	var updateStatusStmt string
	if checkTabStatusPaid {
		updateStatusStmt = `UPDATE tables SET inv_id = -1, oiid = ? WHERE tab_status = 5 AND id = ?`
	} else {
		updateStatusStmt = `UPDATE tables SET inv_id = -1, tab_status = 1,  oiid = ? WHERE id = ?`
	}
	_, err := db.Exec(updateStatusStmt, onlineInvId, tableId)
	if err != nil {
		return fmt.Errorf("failed to update tab_status PendingCollectionOnlineOrderByInvId time : %v", err)
	}

	return nil
}

func GetDefaultInvoiceTemplate(db database.DBExecutor) (InvoiceTemplate, error) {

	POSId, err := GetPOSId(db)
	if err != nil {
		return InvoiceTemplate{}, fmt.Errorf("failed to fetch POS ID: %w", err)
	}

	POSDeviceDetails, err := GetPosDevicesById(database.DB, POSId)
	if err != nil {
		return InvoiceTemplate{}, fmt.Errorf("failed to fetch POS Device: %w", err)
	}

	DefaultPosTempl, err := GetInvoiceTemplateById(db, POSDeviceDetails.DefInvTmplId)
	if err != nil {
		return InvoiceTemplate{}, fmt.Errorf("failed to fetch Invoice Template: %w", err)
	}
	return DefaultPosTempl, nil
}
