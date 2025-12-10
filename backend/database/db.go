package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"reflect"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// QueryRower abstracts *sql.DB and *sql.Tx for QueryRow
// both *sql.DB and *sql.Tx implement this interface
type QueryRower interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

// DBExecutor abstracts *sql.DB and *sql.Tx for Exec and QueryRow
// both *sql.DB and *sql.Tx implement this interface
type DBExecutor interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

// InitDB opens or creates the SQLite database at a given path
func InitDB(dbPath string) error {

	fmt.Println("Initializing SQLite DB at:", dbPath)
	if dbPath == "" {
		return fmt.Errorf("database path is empty")
	}
	// Ensure data directory exists
	dir := filepath.Dir(dbPath)
	_ = os.MkdirAll(dir, os.ModePerm)

	// Use a DSN to enable WAL mode and set a timeout
	dsn := fmt.Sprintf("file:%s?_journal_mode=WAL&_busy_timeout=5000", dbPath)
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return fmt.Errorf("failed to open SQLite DB: %v", err)
	}

	if err := db.Ping(); err != nil {
		return fmt.Errorf("DB connection failed: %v", err)
	}

	DB = db
	return nil
}

// CloseDB safely closes the SQLite connection
func CloseDB() {
	if DB != nil {
		_ = DB.Close()
	}
}

// ConvertQueryRowToJSONMap runs a SQL query that returns exactly one row
// and converts it into a JSON-serializable map[string]interface{}.
// If no rows are returned, you get sql.ErrNoRows.
func ConvertQueryRowToJSONMap(query string, args ...interface{}) (map[string]interface{}, error) {
	if DB == nil {
		return nil, fmt.Errorf("DB connection is nil")
	}
	if err := DB.Ping(); err != nil {
		return nil, fmt.Errorf("DB connection failed: %v", err)
	}

	// Run the query
	rows, err := DB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query error: %w", err)
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("columns error: %w", err)
	}

	// Only advance if there's a row
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("rows iteration error: %w", err)
		}
		// no rows
		return nil, sql.ErrNoRows
	}

	// Prepare containers for Scan
	columnPointers := make([]interface{}, len(columns))
	columnValues := make([]interface{}, len(columns))
	for i := range columnPointers {
		columnPointers[i] = &columnValues[i]
	}

	// Scan the single row
	if err := rows.Scan(columnPointers...); err != nil {
		return nil, fmt.Errorf("scan error: %w", err)
	}

	// Build the map
	rowMap := make(map[string]interface{}, len(columns))
	for i, col := range columns {
		v := columnValues[i]
		switch val := v.(type) {
		case nil:
			rowMap[col] = nil
		case []byte:
			// TEXT, BLOB, etc.
			rowMap[col] = string(val)
		default:
			rowMap[col] = val
		}
	}

	return rowMap, nil
}

// StructToMap converts any struct's exported fields into a map[string]interface{}
// using the 'db' tag as key (fallback to field name).
/* func StructToMap(src interface{}) (map[string]interface{}, error) {
	rv := reflect.ValueOf(src)
	if rv.Kind() == reflect.Ptr && !rv.IsNil() {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("StructToMap: expected struct or pointer to struct, got %T", src)
	}
	rt := rv.Type()
	result := make(map[string]interface{})
	for i := 0; i < rv.NumField(); i++ {
		field := rt.Field(i)
		if !rv.Field(i).CanInterface() {
			continue
		}
		key := field.Name
		if tag := field.Tag.Get("db"); tag != "" && tag != "-" {
			key = tag
		}
		val := rv.Field(i).Interface()
		// Handle sql.Null* types
		switch v := val.(type) {
		case sql.NullString:
			if v.Valid {
				result[key] = v.String
			} else {
				result[key] = nil
			}
		case sql.NullInt64:
			if v.Valid {
				result[key] = v.Int64
			} else {
				result[key] = nil
			}
		case sql.NullFloat64:
			if v.Valid {
				result[key] = v.Float64
			} else {
				result[key] = nil
			}
		default:
			result[key] = val
		}
	}
	return result, nil
}
*/

// StructToMap converts a struct into a map[string]interface{}, handling nested structs and slices.
// It uses the "db" or "json" tag for map keys and correctly handles sql.Null* types.
func StructToMap(src interface{}) (map[string]interface{}, error) {
	rv := reflect.ValueOf(src)
	if rv.Kind() == reflect.Ptr && !rv.IsNil() {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("StructToMap: expected struct or pointer to struct, got %T", src)
	}
	rt := rv.Type()
	result := make(map[string]interface{})

	for i := 0; i < rv.NumField(); i++ {
		field := rt.Field(i)
		fieldValue := rv.Field(i)

		if !fieldValue.CanInterface() {
			continue
		}

		key := field.Name
		if tag := field.Tag.Get("db"); tag != "" && tag != "-" {
			key = tag
		} else if tag := field.Tag.Get("json"); tag != "" && tag != "-" {
			key = tag
		}

		val := fieldValue.Interface()

		// Handle nested structs and slices
		switch fieldValue.Kind() {
		case reflect.Struct:
			// Check if it's one of the sql.Null types
			if field.Type.String() == "sql.NullString" {
				if v := val.(sql.NullString); v.Valid {
					result[key] = v.String
				} else {
					result[key] = nil
				}
			} else if field.Type.String() == "sql.NullInt64" {
				if v := val.(sql.NullInt64); v.Valid {
					result[key] = v.Int64
				} else {
					result[key] = nil
				}
			} else if field.Type.String() == "sql.NullFloat64" {
				if v := val.(sql.NullFloat64); v.Valid {
					result[key] = v.Float64
				} else {
					result[key] = nil
				}
			} else {
				// Recursive call for nested structs
				nestedMap, err := StructToMap(val)
				if err != nil {
					return nil, fmt.Errorf("failed to convert nested struct for key %s: %w", key, err)
				}
				result[key] = nestedMap
			}
		case reflect.Slice, reflect.Array:
			// Handle slices of structs
			var sliceResult []map[string]interface{}
			for j := 0; j < fieldValue.Len(); j++ {
				subItem := fieldValue.Index(j).Interface()
				subMap, err := StructToMap(subItem)
				if err != nil {
					return nil, fmt.Errorf("failed to convert slice item at index %d for key %s: %w", j, key, err)
				}
				sliceResult = append(sliceResult, subMap)
			}
			result[key] = sliceResult
		default:
			result[key] = val
		}
	}
	return result, nil
}

// StructsToMapArray converts a slice or array of structs into
// a slice of map[string]interface{} by applying StructToMap on each element.
func StructsToMapArray(src interface{}) ([]map[string]interface{}, error) {
	rv := reflect.ValueOf(src)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, fmt.Errorf("StructsToMapArray: expected slice or array, got %T", src)
	}
	length := rv.Len()
	result := make([]map[string]interface{}, 0, length)
	for i := 0; i < length; i++ {
		elem := rv.Index(i).Interface()
		m, err := StructToMap(elem)
		if err != nil {
			return nil, err
		}
		result = append(result, m)
	}
	return result, nil
}
