package models

import "database/sql"

type TableSection struct {
	Id        int    `db:"id"`
	Section   string `db:"section"`
	OrderType int    `db:"order_type"`
	TabType   int    `db:"tab_type"`
	PtId      int    `db:"pt_id"`
	DispOrder int    `db:"disp_order"`
}

func GetTableSections(db *sql.DB) ([]TableSection, error) {
	rows, err := db.Query(`SELECT id, section, order_type, tab_type, pt_id, disp_order FROM table_section`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []TableSection
	for rows.Next() {
		var obj TableSection
		err := rows.Scan(&obj.Id, &obj.Section, &obj.OrderType, &obj.TabType, &obj.PtId, &obj.DispOrder)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

func GetTableSectionsJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT id, section, order_type, tab_type, pt_id, disp_order FROM table_section`)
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
