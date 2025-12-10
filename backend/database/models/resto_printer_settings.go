package models

import (
	"database/sql"
	"log"
	"strconv"

	"eresto_pos/backend/helpers"
	"eresto_pos/backend/utils"
)

type RestoPrinterSettings struct {
	Id           int    `db:"id"`
	SettingName  string `db:"setting_name"`
	SettingValue string `db:"setting_value"`
}

type PrinterSettings struct {
	KOTPrintType        int    `json:"kot_print_type"` // 1: category-wise, 0: normal
	KOTPrinter          string `json:"kot_printer"`
	KOTPrintOption      int    `json:"kot_print_option"` // 1 or 2
	KOTCopies           int    `json:"kot_copies"`
	InvoicePrinter      string `json:"invoice_printer"`
	InvoicePrintSize    string `json:"invoice_print_size"`
	InvoiceCopies       int    `json:"invoice_copies"`
	PrintKOTEnabled     bool   `json:"print_kot_enabled"`
	PrintInvoiceEnabled bool   `json:"print_invoice_enabled"`
	SavedSettings       bool   `json:"saved_settings"`
}

func GetRestoPrinterSettings(db *sql.DB) ([]RestoPrinterSettings, error) {
	rows, err := db.Query(`SELECT id, setting_name, setting_value FROM resto_printer_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []RestoPrinterSettings
	for rows.Next() {
		var obj RestoPrinterSettings
		err := rows.Scan(&obj.Id, &obj.SettingName, &obj.SettingValue)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

func GetRestoPrinterSettingsJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT id, setting_name, setting_value FROM resto_printer_settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jsonData, err := ConvertRowsToJSONArray(rows)
	if err != nil {
		return nil, err
	}

	return jsonData, nil
}

func LoadPrinterSettings(db *sql.DB) (*PrinterSettings, error) {
	rows, err := db.Query("SELECT setting_name, setting_value FROM resto_printer_settings")
	if err != nil {
		log.Println("Failed to load printer settings:", err)
		return nil, err
	}
	defer rows.Close()

	settingsMap := make(map[string]string)
	for rows.Next() {
		var name, value string
		if err := rows.Scan(&name, &value); err != nil {
			log.Println("Failed to read printer setting:", err)
			return nil, err
		}
		settingsMap[name] = value
	}

	printKOT, _ := strconv.ParseBool(settingsMap["isPrintKOTClicked"])
	printInvoice, _ := strconv.ParseBool(settingsMap["isPrintInvoiceClicked"])
	savedSettings, _ := strconv.ParseBool(settingsMap["SavedSettings"])

	settings := &PrinterSettings{
		KOTPrinter:          settingsMap["SelectedKOTPrinter"],
		KOTPrintOption:      utils.ToInt(settingsMap["SelectedKOTPrintOption"]),
		KOTCopies:           utils.ToInt(helpers.GetOrDefaultinArray(settingsMap, "KOTCopies", "1")),
		InvoicePrinter:      settingsMap["SelectedInvoicePrinter"],
		InvoicePrintSize:    settingsMap["SelectedInvoicePrintSize"],
		InvoiceCopies:       utils.ToInt(helpers.GetOrDefaultinArray(settingsMap, "InvoiceCopies", "1")),
		PrintKOTEnabled:     printKOT,
		PrintInvoiceEnabled: printInvoice,
		SavedSettings:       savedSettings,
	}

	return settings, nil
}

func SavePrinterSettings(db *sql.DB, settings PrinterSettings) error {
	stmt, err := db.Prepare(`
		INSERT INTO resto_printer_settings (setting_name, setting_value) 
		VALUES (?, ?) 
		ON CONFLICT(setting_name) DO UPDATE 
		SET setting_value=excluded.setting_value`)
	if err != nil {
		log.Println("Failed to prepare printer settings statement:", err)
		return err
	}
	defer stmt.Close()

	settingMap := map[string]string{
		"SelectedKOTPrinter":       settings.KOTPrinter,
		"SelectedKOTPrintOption":   utils.ToString(settings.KOTPrintOption),
		"KOTCopies":                utils.ToString(settings.KOTCopies),
		"SelectedInvoicePrinter":   settings.InvoicePrinter,
		"SelectedInvoicePrintSize": settings.InvoicePrintSize,
		"InvoiceCopies":            utils.ToString(settings.InvoiceCopies),
		"isPrintKOTClicked":        strconv.FormatBool(settings.PrintKOTEnabled),
		"isPrintInvoiceClicked":    strconv.FormatBool(settings.PrintInvoiceEnabled),
		"SavedSettings":            strconv.FormatBool(true),
	}

	for name, value := range settingMap {
		if _, err := stmt.Exec(name, value); err != nil {
			log.Printf("Failed to save printer setting [%s]: %v", name, err)
			return err
		}
	}

	return nil
}
