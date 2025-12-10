package database

import (
	"database/sql"
	"fmt"
)

func GetSchemaSQL() string {
	return `
		CREATE TABLE IF NOT EXISTS cap_version (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ver_name STRING,
			ver_date INTEGER,
			ver_code string,
			product_id INTEGER,
			forced INTEGER,
			dwn_link TEXT,
			ver_msg TEXT,
			created_at STRING
		);  

		CREATE TABLE IF NOT EXISTS captain_master (
			session_id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER,
			pid INTEGER,
			last_login string,
			last_sync string,
			imei TEXT,
			device_info TEXT
		);

		CREATE TABLE IF NOT EXISTS invoice_master(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			inv_flag INTEGER DEFAULT 0,
			inv_tmpl_id INTEGER,
			invoicing INTEGER,
			inv_sr_no INTEGER,
			inv_id INTEGER,
			inv_no TEXT,
			oms_date TEXT,
			oms_date_id INTEGER,
			last_instance TEXT,
			table_id INTEGER,
			tab_label TEXT,
			inv_date TEXT,
			user_id INTEGER,
			cust_name TEXT,
			cust_add TEXT,
			cust_mobile TEXT,
			no_of_ppl INTEGER DEFAULT 1,
			cust_gst_no TEXT,
			inv_ncv INTEGER DEFAULT 0,
			inv_disc_code_id INTEGER,
			inv_disc_type INTEGER,
			discount_percentage REAL,
			inv_disc REAL,
			inv_amt_bf_tax REAL,
			inv_tax TEXT,
			inv_tax_amt REAL,
			item_total_amt REAL,
			inv_total_amt REAL,
			round_off REAL,
			inv_status INTEGER DEFAULT 0,
			pymt_status INTEGER DEFAULT 0,
			updated INTEGER DEFAULT 0,
			inv_type INTEGER,
			receipt TEXT,
			rcpt_amt REAL,
			cust_cat_id INTEGER,
			order_closed INTEGER DEFAULT 0,
			order_closed_by INTEGER,
			inv_by_id INTEGER,
			pymt_rcvd_by_id INTEGER,
			short_name TEXT,
			inv_by TEXT,
			pymt_rcvd_by TEXT,
			pre_order_id TEXT DEFAULT NULL,
			created_by INTEGER,
			updated_by INTEGER,
			updated_at TEXT,
			created_at TEXT,
			soft_delete INTEGER DEFAULT 0,
			soft_delete_at DATETIME,
			soft_delete_by INTEGER
		);

		CREATE TABLE IF NOT EXISTS invoice_settings (
			id INTEGER PRIMARY KEY,
			def_inv_tmpl INTEGER,
			en_token INTEGER,
			fssi_lic_no TEXT,
			inv_template TEXT,
			resto_gst_no TEXT,
			resto_gst_type TEXT,
			sac_code TEXT
		);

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
		);

		CREATE TABLE IF NOT EXISTS kitchen_category (
			id INTEGER PRIMARY KEY,
			kitchen_cat_name Text,
			printer_name TEXT
		);

		CREATE TABLE IF NOT EXISTS item_category (
			id INTEGER PRIMARY KEY,
			category_name TEXT UNIQUE
		);

		CREATE TABLE IF NOT EXISTS items (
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
		);

		CREATE TABLE IF NOT EXISTS oms_user (
			user_id INTEGER PRIMARY KEY,
			role_name TEXT,
			name TEXT,
			role_id INTEGER,
			short_name TEXT,
			user_name TEXT
		);

		CREATE TABLE IF NOT EXISTS pos_devices (
			def_inv_tmpl_id INTEGER,
			en INTEGER,
			id INTEGER PRIMARY KEY,
			pos_device_id TEXT,
			pos_name TEXT
		);

		CREATE TABLE IF NOT EXISTS rcpt_channels (
			id INTEGER PRIMARY KEY,
			is_show INTEGER,
			rcpt_ch TEXT
		);

		CREATE TABLE IF NOT EXISTS resto_printer_settings (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			setting_name TEXT UNIQUE,
			setting_value TEXT
		);

		CREATE TABLE IF NOT EXISTS resto_profile (
			id INTEGER PRIMARY KEY,
			resto_type INTEGER,
			resto_name TEXT,
			resto_cp_mobile TEXT,
			resto_add TEXT,
			resto_cp TEXT,
			resto_pin TEXT,
			resto_city
		);

		CREATE TABLE IF NOT EXISTS table_kot (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_instance INTEGER,
			order_date TEXT,
			kot_instance_id TEXT,
			item TEXT,
			inv_id INTEGER NOT NULL,
			kot_ncv INTEGER,
			is_edited INTEGER DEFAULT 0,
			edited_by INTEGER,
			short_name TEXT,
			created_at TEXT,
			created_by INTEGER,
			updated_at TEXT,
			updated_by INTEGER,
			soft_delete INTEGER DEFAULT 0,
			soft_delete_by INTEGER,
			soft_delete_at TEXT,
			FOREIGN KEY (inv_id) REFERENCES invoice_master(id)
		);

		CREATE TABLE IF NOT EXISTS order_items (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			kot_id INTEGER,
			item_id INTEGER,
			item_name TEXT,
			item_price REAL,
			item_qty INTEGER,
			sp_inst TEXT,
			kit_cat INTEGER,
			kot_ncv INTEGER DEFAULT 0,			
			item_disc_amt INTEGER DEFAULT 0,
			item_disc_pct INTEGER DEFAULT 0,
			item_disc_type INTEGER DEFAULT 0,
			is_edited INTEGER DEFAULT 0,
			soft_delete INTEGER DEFAULT 0,
			soft_delete_at DATETIME NULL,
			soft_delete_by INT NULL,
			edited_by INTEGER NULL,
			created_at DATETIME NULL,
			created_by INTEGER,
			updated_at DATETIME NULL,
			updated_by INTEGER NULL,
			isd INTEGER DEFAULT 0,
			est INTEGER DEFAULT 0,
			dtd INTEGER DEFAULT NULL,
			dlvr_by INTEGER NULL,
			FOREIGN KEY (kot_id) REFERENCES table_kot(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS table_section (
			id INTEGER PRIMARY KEY,
			section TEXT,
			order_type INTEGER,
			tab_type INTEGER,
			pt_id INTEGER,
			disp_order INTEGER
		);

		CREATE TABLE IF NOT EXISTS tables (
			id INTEGER PRIMARY KEY,
			tab_label TEXT,
			tab_type INTEGER,
			tab_status INTEGER,
			seating INTEGER,
			section_id INTEGER,
			order_type INTEGER,
			inv_id INTEGER DEFAULT -1,
			oiid INTEGER DEFAULT 0
		);

		CREATE TABLE IF NOT EXISTS user_info (
			session_id INTEGER UNIQUE,
			can_day_end INTEGER,
			resto_type INTEGER,
			is_day_close INTEGER,
			oms_date STRING,
			oms_date_id INTEGER,
			lisn INTEGER,
			mods TEXT,
			mop INTEGER,
			notification TEXT,
			pin TEXT,
			pos_id INTEGER,
			pos INTEGER,
			resto_id INTEGER,
			short_name TEXT,
			token TEXT,
			user_id INTEGER PRIMARY KEY,
			user_name TEXT,
			user_role_id INTEGER,
			validity TEXT,
			isdt INTEGER,
			tat INTEGER,
			no_of_captains INTEGER,
			no_of_kds INTEGER,
			upi_qrc TEXT
		);

		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY,
			role_id INTEGER,
			role_name TEXT,
			notification TEXT,
			user_name TEXT,
			name TEXT,
			short_name TEXT,
			email TEXT,
			mobile TEXT,
			IMEI TEXT,
			status INTEGER,
			aa INTEGER,
			app_gf TEXT,
			device_lock INTEGER,
			user_time_out INTEGER,
			can_day_end INTEGER
		);

		CREATE TABLE IF NOT EXISTS ws_msg_dedupe (
		msg_id TEXT PRIMARY KEY,
		received_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_ws_msg_dedupe_received_at ON ws_msg_dedupe(received_at); 
	`
}

func CreateTable(db *sql.DB) error {
	// Execute the table creation query
	_, err := db.Exec(GetSchemaSQL())
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}

	return nil
}
