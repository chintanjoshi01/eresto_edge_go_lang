package models

import (
	"database/sql"
	"fmt"
)

type RestoProfile struct {
	Id            int            `db:"id"`
	RestoType     int            `db:"resto_type"`
	RestoName     string         `db:"resto_name"`
	RestoCpMobile string         `db:"resto_cp_mobile"`
	RestoAdd      sql.NullString `db:"resto_add"`
	RestoCp       string         `db:"resto_cp"`
	RestoPin      string         `db:"resto_pin"`
	RestoCity     string         `db:"resto_city"`
}

func GetRestoProfiles(db *sql.DB) ([]RestoProfile, error) {
	rows, err := db.Query(`SELECT id, resto_type, resto_name, resto_cp_mobile, resto_add, resto_cp, resto_pin, resto_city FROM resto_profile`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []RestoProfile
	for rows.Next() {
		var obj RestoProfile
		err = rows.Scan(&obj.Id, &obj.RestoType, &obj.RestoName, &obj.RestoCpMobile, &obj.RestoAdd, &obj.RestoCp, &obj.RestoPin, &obj.RestoCity)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

func GetRestoProfileById(db *sql.DB, restoId int) (RestoProfile, error) {
	var obj RestoProfile

	// QueryRow is used for queries that are expected to return at most one row.
	row := db.QueryRow(`SELECT id, resto_type, resto_name, resto_cp_mobile, resto_add, resto_cp, resto_pin FROM resto_profile WHERE id = ?`, restoId)

	// Scan directly into the struct fields.
	err := row.Scan(&obj.Id, &obj.RestoType, &obj.RestoName, &obj.RestoCpMobile, &obj.RestoAdd, &obj.RestoCp, &obj.RestoPin)

	if err != nil {
		// Handle the case where no rows are found specifically if needed
		if err == sql.ErrNoRows {
			// For example, return an empty profile and a specific error
			return RestoProfile{}, fmt.Errorf("restaurant with ID %d not found", restoId)
		}
		// Handle other potential errors during scan
		return RestoProfile{}, err
	}

	return obj, nil
}
