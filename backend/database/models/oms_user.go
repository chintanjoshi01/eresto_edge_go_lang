package models

import "database/sql"

type OmsUser struct {
	UserId    int    `db:"user_id"`
	roleName  string `db:"role_name"`
	Name      string `db:"name"`
	RoleId    int    `db:"role_id"`
	ShortName string `db:"short_name"`
	UserName  string `db:"user_name"`
}

func GetOmsUsers(db *sql.DB) ([]OmsUser, error) {
	rows, err := db.Query(`SELECT user_id, role_name, name, role_id, COALESCE(short_name, '--'), user_name FROM oms_user`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []OmsUser
	for rows.Next() {
		var obj OmsUser
		err := rows.Scan(&obj.UserId, &obj.roleName, &obj.Name, &obj.RoleId, &obj.ShortName, &obj.UserName)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}
