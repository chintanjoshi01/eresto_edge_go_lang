package models

import (
	"database/sql"
	"fmt"

	"eresto_pos/backend/database"
)

type InvoiceSettings struct {
	Id           int            `db:"id"`
	DefInvTmpl   int            `db:"def_inv_tmpl"`
	EnToken      int            `db:"en_token"`
	FssiLicNo    sql.NullString `db:"fssi_lic_no"`
	InvTemplate  sql.NullString `db:"inv_template"`
	RestoGstNo   sql.NullString `db:"resto_gst_no"`
	RestoGstType sql.NullString `db:"resto_gst_type"`
	SacCode      sql.NullString `db:"sac_code"`
}

// GetInvoiceSettings retrieves default invoice settings (limit 1)
func GetInvoiceSettings(db database.DBExecutor) (InvoiceSettings, error) {
	// NOTE: typo fixed from LIMMT to LIMIT
	row := db.QueryRow(`SELECT id, def_inv_tmpl, en_token, fssi_lic_no, inv_template, resto_gst_no, resto_gst_type, sac_code FROM invoice_settings LIMIT 1`)
	var result InvoiceSettings
	err := row.Scan(
		&result.Id,
		&result.DefInvTmpl,
		&result.EnToken,
		&result.FssiLicNo,
		&result.InvTemplate,
		&result.RestoGstNo,
		&result.RestoGstType,
		&result.SacCode,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return result, sql.ErrNoRows
		}
		return result, fmt.Errorf("GetInvoiceSettings query failed: %w", err)
	}
	return result, nil
}

func GetInvoiceSettingsJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT id, def_inv_tmpl, en_token, fssi_lic_no, inv_template, resto_gst_no, resto_gst_type, sac_code FROM invoice_settings`)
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
