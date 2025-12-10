package models

import "database/sql"

type ItemCategory struct {
	Id           int    `db:"id"`
	CategoryName string `db:"category_name"`
}

func GetItemCategories(db *sql.DB) ([]ItemCategory, error) {
	rows, err := db.Query(`SELECT id, category_name FROM item_category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []ItemCategory
	for rows.Next() {
		var obj ItemCategory
		err := rows.Scan(&obj.Id, &obj.CategoryName)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}
