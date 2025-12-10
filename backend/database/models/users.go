package models

import (
	"database/sql"
	"fmt"
	"log"

	"eresto_pos/backend/database"
)

type Users struct {
	Id           int            `db:"id"`
	RoleId       int            `db:"role_id"`
	RoleName     string         `db:"role_name"`
	Notification sql.NullString `db:"notification"`
	UserName     string         `db:"user_name"`
	Name         string         `db:"name"`
	ShortName    string         `db:"short_name"`
	Email        string         `db:"email"`
	Mobile       string         `db:"mobile"`
	Imei         sql.NullString `db:"IMEI"`
	Status       int            `db:"status"`
	Aa           int            `db:"aa"`
	AppGf        string         `db:"app_gf"`
	DeviceLock   int            `db:"device_lock"`
	UserTimeOut  int            `db:"user_time_out"`
	CanDayEnd    int            `db:"can_day_end"`
}

func GetUsersList(db *sql.DB) ([]Users, error) {
	rows, err := db.Query(`SELECT id, role_id, role_name, notification, user_name, name, COALESCE(short_name, '--'), email, mobile, IMEI, status, aa, app_gf, device_lock, user_time_out, can_day_end FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Users
	for rows.Next() {
		var obj Users
		err := rows.Scan(&obj.Id, &obj.RoleId, &obj.RoleName, &obj.Notification, &obj.UserName, &obj.Name, &obj.ShortName, &obj.Email, &obj.Mobile, &obj.Imei, &obj.Status, &obj.Aa, &obj.AppGf, &obj.DeviceLock, &obj.UserTimeOut, &obj.CanDayEnd)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

type CaptainUser struct {
	Id           int            `db:"id" json:"id"`
	RoleId       int            `db:"role_id" json:"role_id"`
	RoleName     string         `db:"role_name" json:"role_name"`
	Notification sql.NullString `db:"notification" json:"notification"`
	UserName     string         `db:"user_name" json:"user_name"`
	Name         string         `db:"name" json:"name"`
	ShortName    string         `db:"short_name" json:"short_name"`
	Email        string         `db:"email" json:"email"`
	Mobile       string         `db:"mobile" json:"mobile"`
	Imei         sql.NullString `db:"IMEI" json:"imei"`
	Status       int            `db:"status" json:"status"`
	Aa           int            `db:"aa" json:"aa"`
	AppGf        string         `db:"app_gf" json:"app_gf"`
	DeviceLock   int            `db:"device_lock" json:"device_lock"`
	UserTimeOut  int            `db:"user_time_out" json:"user_time_out"`
	CanDayEnd    int            `db:"can_day_end" json:"can_day_end"`
	IsConnected  bool           `db:"is_connected" json:"is_connected"`
	DeviceInfo   sql.NullString `db:"device_info" json:"device_info"`
	LastSync     string         `db:"last_sync" json:"last_sync"`
	IsVisible    bool           `db:"is_visible" json:"is_visible"`
	QrImage      string         `db:"qr_image" json:"qr_image"`
	IPAddress    string         `db:"ip_address" json:"ip_address"`
	Port         int            `db:"port" json:"port"`
	WifiSSID     string         `db:"wifi_ssid" json:"wifi_ssid"`
	WifiPWD      string         `db:"wifi_pwd" json:"wifi_pwd"`
}

func FetchAllUsers(db *sql.DB) ([]CaptainUser, error) {

	query := `SELECT id, role_id, role_name, notification, user_name, name, COALESCE(short_name, '--'), email, mobile, IMEI, status, aa, app_gf, device_lock, user_time_out, can_day_end FROM users`
	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error fetching users: %v", err)
	}
	defer rows.Close()

	allUsers := make([]CaptainUser, 0) // Initialize or clear the slice
	for rows.Next() {
		var user CaptainUser
		user.IsVisible = true
		err := rows.Scan(&user.Id, &user.RoleId, &user.RoleName, &user.Notification, &user.UserName, &user.Name, &user.ShortName, &user.Email, &user.Mobile, &user.Imei, &user.Status, &user.Aa, &user.AppGf, &user.DeviceLock, &user.UserTimeOut, &user.CanDayEnd)
		if err != nil {
			return nil, fmt.Errorf("error scanning user: %v", err)
		}

		// Check if the user ID exists in the captain_master table
		var exists int
		err = db.QueryRow("SELECT COUNT(*) FROM captain_master WHERE user_id = ?", user.Id).Scan(&exists)
		if err != nil {
			return nil, fmt.Errorf("error checking captain_master: %v", err)
		}
		if exists > 0 {
			var lastSyncStr string // Temporary variable to hold the date/time as a string
			err = db.QueryRow("SELECT device_info,last_sync FROM captain_master WHERE user_id = ?", user.Id).Scan(&user.DeviceInfo, &lastSyncStr)
			if err != nil {
				return nil, fmt.Errorf("error checking captain_master: %v", err)
			}
			user.LastSync = lastSyncStr

			user.IsConnected = true
		} else {
			user.IsConnected = false
		}

		/* fmt.Print("user Details One by obe: ", user) */
		allUsers = append(allUsers, user)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating through rows: %v", err)
	}
	//log.Println("allUsers: ", allUsers)

	return allUsers, nil
}

func GetUserById(db *sql.DB, userId int) (CaptainUser, error) {
	var user CaptainUser

	err := db.QueryRow(`
		SELECT id, role_id, role_name, notification, user_name, name, COALESCE(short_name, '--'), email, mobile, IMEI, status, aa, app_gf, device_lock, user_time_out, can_day_end
		FROM users
		WHERE id = ?
	`, userId).Scan(
		&user.Id, &user.RoleId, &user.RoleName, &user.Notification,
		&user.UserName, &user.Name, &user.ShortName, &user.Email, &user.Mobile,
		&user.Imei, &user.Status, &user.Aa, &user.AppGf,
		&user.DeviceLock, &user.UserTimeOut, &user.CanDayEnd,
	)

	if err != nil {
		return user, err
	}

	// Check if the user ID exists in the captain_master table
	var exists int
	err = db.QueryRow("SELECT COUNT(*) FROM captain_master WHERE user_id = ?", user.Id).Scan(&exists)
	if err != nil {
		return user, fmt.Errorf("error checking captain_master: %v", err)
	}
	if exists > 0 {
		var lastSyncStr string // Temporary variable to hold the date/time as a string
		err = db.QueryRow("SELECT device_info,last_sync FROM captain_master WHERE user_id = ?", user.Id).Scan(&user.DeviceInfo, &lastSyncStr)
		if err != nil {
			return user, fmt.Errorf("error checking captain_master: %v", err)
		}
		/* const layout = "2006-01-02 15:04:05" // Adjust this layout to match the format stored in your database
		user.LastSync, err = time.Parse(layout, lastSyncStr)
		if err != nil {
			return user, fmt.Errorf("error parsing last_sync: %v", err)
		} */
		user.LastSync = lastSyncStr

		user.IsConnected = true
	} else {
		user.IsConnected = false
	}

	return user, nil
}

// Write a function which returns true or false based on the number of captain_master records are more than 2 or not.
func IsCaptainMasterMoreThanTwo(db *sql.DB) bool {
	var count int = 0
	err := db.QueryRow("SELECT COUNT(*) FROM captain_master").Scan(&count)
	if err != nil {
		log.Fatalf("Error counting captain_master records: %v", err)
	}

	return count >= 2
}

// SaveUser stores user information locally in SQLite
func SaveUser(db *sql.DB, restoID, userName, password, loginTime string) error {
	_, _ = db.Exec(`DELETE FROM users WHERE id = 1`)
	_, err := db.Exec(`INSERT INTO users (id, name, pin, role, status) VALUES (?, ?, ?, ?, ?)`, 1, userName, password, "POS", 1)
	return err
}

// GetSavedUser returns saved user information from SQLite
func GetSavedUser(db *sql.DB) (userName, password string, err error) {
	row := db.QueryRow(`SELECT name, pin FROM users WHERE id = 1`)
	err = row.Scan(&userName, &password)
	return
}

func StoreUsers(db *sql.DB, dataArr []interface{}) error { //dataArr []interface{}
	// Establish connection to the SQLite database

	// Create the users table if not exists
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY,
        role_id INTEGER,
		role_name TEXT,
        notification TEXT,
        user_name TEXT,
        name TEXT,
        short_name TEXT,
        email TEXT,
        mobile TEXT,
        IMEI TEXT,
        status INTEGER,
        aa INTEGER,
        app_gf TEXT,
        device_lock INTEGER,
        user_time_out INTEGER,
        can_day_end INTEGER
    )`)
	if err != nil {
		return fmt.Errorf("failed to create users table: %v", err)
	}

	// Prepare the insert statement to avoid SQL injection and improve performance
	stmt, err := db.Prepare(`INSERT INTO users (id, role_id, role_name, notification, user_name, name, short_name, email, mobile, IMEI, status, aa, app_gf, device_lock, user_time_out, can_day_end) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET role_id=excluded.role_id, role_name=excluded.role_name, notification=excluded.notification, user_name=excluded.user_name, name=excluded.name, short_name=excluded.short_name, email=excluded.email, mobile=excluded.mobile, IMEI=excluded.IMEI, status=excluded.status, aa=excluded.aa, app_gf=excluded.app_gf, device_lock=excluded.device_lock, user_time_out=excluded.user_time_out, can_day_end=excluded.can_day_end`)
	if err != nil {
		return fmt.Errorf("failed to prepare insert statement: %v", err)
	}
	defer stmt.Close()

	// Iterate over data and insert into the users table
	for _, data := range dataArr {

		datamap := data.(map[string]interface{})
		_, err := stmt.Exec(datamap["id"], datamap["role_id"], datamap["role_name"], datamap["notification"], datamap["user_name"], datamap["name"], datamap["short_name"], datamap["email"], datamap["mobile"], datamap["IMEI"], datamap["status"], datamap["aa"], datamap["app_gf"], datamap["device_lock"], datamap["user_time_out"], datamap["can_day_end"])
		if err != nil {
			return fmt.Errorf("failed to insert data into users table: %v", err)
		}
		//log.Println("user datamap : ", datamap)
	}
	fmt.Println("Data inserted successfully into the users table.")
	return nil
}

func CheckUserExists(db *sql.DB, UserID int) bool {
	var exists int
	query := "SELECT COUNT(*) FROM users WHERE id = ?" // Assuming 'id' is the user ID column
	err := db.QueryRow(query, UserID).Scan(&exists)
	if err != nil {
		log.Printf("Error executing query to check user existence: %v", err)
		return false
	}
	return exists > 0
}

func GetUserShortNameById(db database.DBExecutor, userId int) (User, error) {
	var user User

	err := db.QueryRow(`
		SELECT id, COALESCE(short_name, '--')
		FROM users
		WHERE id = ?
	`, userId).Scan(
		&user.UserId, &user.UserShortName,
	)
	if err != nil {
		return user, err
	}

	return user, nil
}
