package models

import "database/sql"

type RcptChannels struct {
	Id     int    `db:"id"`
	IsShow int    `db:"is_show"`
	RcptCh string `db:"rcpt_ch"`
}

func GetRcptChannels(db *sql.DB) ([]RcptChannels, error) {
	rows, err := db.Query(`SELECT id, is_show, rcpt_ch FROM rcpt_channels`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []RcptChannels
	for rows.Next() {
		var obj RcptChannels
		err := rows.Scan(&obj.Id, &obj.IsShow, &obj.RcptCh)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

func GetRcptChannelsJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT id, is_show, rcpt_ch FROM rcpt_channels`)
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
