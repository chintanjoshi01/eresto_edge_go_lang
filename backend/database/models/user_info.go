package models

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"

	"eresto_pos/backend/database"
)

type UserInfo struct {
	SessionId    int            `db:"session_id"`
	CanDayEnd    int            `db:"can_day_end"`
	IsDayClose   int            `db:"is_day_close"`
	OmsDate      string         `db:"oms_date"`
	OmsDateId    int            `db:"oms_date_id"`
	Lisn         int            `db:"lisn"`
	Mods         string         `db:"mods"`
	Mop          int            `db:"mop"`
	Notification sql.NullString `db:"notification"`
	Pin          string         `db:"pin"`
	PosId        int            `db:"pos_id"`
	Pos          int            `db:"pos"`
	RestoId      int            `db:"resto_id"`
	ShortName    string         `db:"short_name"`
	Token        string         `db:"token"`
	UserId       int            `db:"user_id"`
	UserName     string         `db:"user_name"`
	UserRoleId   int            `db:"user_role_id"`
	Validity     string         `db:"validity"`
	Isdt         int            `db:"isdt"`
	TAT          int            `db:"tat"`
	NoOfCaptains int            `db:"no_of_captains"`
	NoOfKds      int            `db:"no_of_kds"`
	RestoType    int            `db:"resto_type"`
	UPIQRC       sql.NullString `db:"upi_qrc"`
}

func InsertUserInfoData(db *sql.DB, data map[string]interface{}) error {
	// Get the next session_id
	sessionID, err := GetNextSessionID(db)
	if err != nil {
		return err
	}
	query := `
    INSERT OR REPLACE INTO user_info (
        session_id,can_day_end, is_day_close, oms_date, oms_date_id, lisn, mods, mop,
        notification, pin, pos_id,pos, resto_id, short_name,
        token, user_id, user_name, user_role_id, validity, isdt, tat, no_of_captains, no_of_kds, resto_type
    ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`

	_, err = db.Exec(query, sessionID,
		data["can_day_end"], data["is_day_close"], data["oms_date"], data["oms_date_id"],
		data["lisn"], data["mods"], data["mop"], data["notification"], data["pin"],
		data["pos_id"], data["pos"], data["resto_id"],
		data["short_name"], data["token"], data["user_id"],
		data["user_name"], data["user_role_id"], data["validity"], data["isdt"], data["tat"], data["no_of_captains"], data["no_of_kds"], data["resto_type"])
	return err
}

func UpdateUserUPIQR(db database.DBExecutor, upiQRC string) error {
	_, err := db.Exec("UPDATE user_info SET upi_qrc = ? WHERE session_id = (SELECT session_id FROM user_info LIMIT 1)", upiQRC)
	return err
}

func GetNextSessionID(db *sql.DB) (int, error) {
	var nextID int
	err := db.QueryRow("SELECT COALESCE(MAX(session_id), 0) + 1 FROM user_info").Scan(&nextID)
	if err != nil {
		return 0, fmt.Errorf("failed to get next session_id: %w", err)
	}
	return nextID, nil
}

func GetUserInfos(db database.DBExecutor) (UserInfo, error) {
	rows := db.QueryRow(`SELECT session_id, can_day_end, is_day_close, oms_date, oms_date_id, lisn, mods, mop, notification, pin, pos_id, pos, resto_id, resto_type, COALESCE(short_name, '--'), token, user_id, user_name, user_role_id, validity, isdt, tat, no_of_captains, no_of_kds, upi_qrc FROM user_info LIMIT 1`)

	var obj UserInfo
	err := rows.Scan(&obj.SessionId, &obj.CanDayEnd, &obj.IsDayClose, &obj.OmsDate, &obj.OmsDateId, &obj.Lisn, &obj.Mods, &obj.Mop, &obj.Notification, &obj.Pin, &obj.PosId, &obj.Pos, &obj.RestoId, &obj.RestoType, &obj.ShortName, &obj.Token, &obj.UserId, &obj.UserName, &obj.UserRoleId, &obj.Validity, &obj.Isdt, &obj.TAT, &obj.NoOfCaptains, &obj.NoOfKds, &obj.UPIQRC)
	if err != nil {
		// Handle specific errors for better debugging
		if err == sql.ErrNoRows {
			// If no row is found, it's not strictly an error,
			// but an empty UserInfo is returned.
			// You might want to log this or return a custom error like fmt.Errorf("no user info found").
			return UserInfo{}, fmt.Errorf("no user information found in the database")
		}
		// For other database errors (e.g., connection issues, permissions)
		return UserInfo{}, fmt.Errorf("failed to scan user info: %w", err)
	}
	return obj, nil
}

func GetUserInfosJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT session_id, can_day_end, oms_date, oms_date_id, is_day_close, lisn, mods, mop, notification, pin, pos_id, pos, resto_id, resto_type, COALESCE(short_name, '--'), token, user_id, user_name, user_role_id, validity, isdt, tat, no_of_captains, no_of_kds, upi_qrc FROM user_info`)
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

func GetRestoMods(db *sql.DB) ([]int, error) {

	// Variable to store the comma-separated integers as text
	var modsText string

	query := "SELECT mods FROM user_info LIMIT 1"
	err := db.QueryRow(query).Scan(&modsText)
	if err != nil {
		return nil, err
	}

	// Split the text by commas into a slice of strings
	modsStrs := strings.Split(modsText, ",")

	// Prepare a slice to hold the converted integers
	mods := make([]int, 0, len(modsStrs))

	// Convert each string in the slice to an integer
	for _, modStr := range modsStrs {
		modInt, err := strconv.Atoi(modStr)
		if err != nil {
			// Handle the error or skip the invalid entry
			continue
		}
		mods = append(mods, modInt)
	}

	return mods, nil
}

type User struct {
	UserId        int
	UserShortName sql.NullString
}

func GetUserInfo(db database.DBExecutor) (User, error) {
	row := db.QueryRow("SELECT user_id, COALESCE(short_name, '--') FROM user_info LIMIT 1")
	var user User
	err := row.Scan(&user.UserId, &user.UserShortName)
	if err != nil {
		return user, err
	}
	return user, nil
}

func GetPOSId(db database.DBExecutor) (int, error) {
	row := db.QueryRow("SELECT pos_id FROM user_info LIMIT 1")
	var posId int
	err := row.Scan(&posId)
	if err != nil {
		return posId, err
	}
	return posId, nil
}

func UpdateOMSDate(db database.DBExecutor, omsDate string, omsDateId int) (bool, error) {
	fmt.Println("omsDate : ", omsDate)
	posId, err := GetPOSId(db)
	if err != nil {
		return false, err
	}
	// Use db.Exec() for UPDATE queries
	result, err := db.Exec("UPDATE user_info SET oms_date = ?, oms_date_id = ? WHERE pos_id = ?", omsDate, omsDateId, posId)
	if err != nil {
		return false, fmt.Errorf("error executing update query: %w", err)
	}

	// Check the number of rows affected to confirm the update
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("error getting rows affected: %w", err)
	}

	if rowsAffected == 0 {
		// This means no row matched the WHERE clause (pos_id not found)
		// Depending on your logic, you might want to return an error or just true.
		// For an update, 0 rows affected usually means the target wasn't found.
		return false, fmt.Errorf("no user_info found with pos_id %s to update", posId)
	}
	return true, nil
}
