package models

import "database/sql"

type KitchenCategory struct {
	Id             int    `db:"id"`
	KitchenCatName string `db:"kitchen_cat_name"`
	PrinterName    string `db:"printer_name"`
}

func GetKitchenCategories(db *sql.DB) ([]KitchenCategory, error) {
	rows, err := db.Query(`SELECT id, kitchen_cat_name FROM kitchen_category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []KitchenCategory
	for rows.Next() {
		var obj KitchenCategory
		err := rows.Scan(&obj.Id, &obj.KitchenCatName)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}
