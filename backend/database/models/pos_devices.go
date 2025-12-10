package models

import "database/sql"

type PosDevices struct {
	DefInvTmplId int    `db:"def_inv_tmpl_id"`
	En           int    `db:"en"`
	Id           int    `db:"id"`
	PosDeviceId  string `db:"pos_device_id"`
	PosName      string `db:"pos_name"`
}

func GetPosDevices(db *sql.DB) ([]PosDevices, error) {
	rows, err := db.Query(`SELECT def_inv_tmpl_id, en, id, pos_device_id, pos_name FROM pos_devices`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []PosDevices
	for rows.Next() {
		var obj PosDevices
		err := rows.Scan(&obj.DefInvTmplId, &obj.En, &obj.Id, &obj.PosDeviceId, &obj.PosName)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

func GetPosDevicesById(db *sql.DB, id int) (*PosDevices, error) {
	row := db.QueryRow(`SELECT def_inv_tmpl_id, en, id, pos_device_id, pos_name FROM pos_devices WHERE id = ?`, id)
	var obj PosDevices
	err := row.Scan(&obj.DefInvTmplId, &obj.En, &obj.Id, &obj.PosDeviceId, &obj.PosName)
	if err != nil {
		return nil, err
	}
	return &obj, nil
}
