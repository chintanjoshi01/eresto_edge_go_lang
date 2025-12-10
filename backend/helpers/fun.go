package helpers

import "database/sql"

func GetOrDefaultinArray(settings map[string]string, key string, defaultValue string) string {
	if val, ok := settings[key]; ok && val != "" {
		return val
	}
	return defaultValue
}

// Converts sql.NullString to a string or nil
func GetValueOrDefault(ns sql.NullString, defaultValue string) interface{} {
	if ns.Valid {
		return ns.String
	}
	return defaultValue
}

// Converts sql.NullInt16 to an int or nil
func GetIntOrDefault(ni sql.NullInt16, defaultValue int) interface{} {
	if ni.Valid {
		return ni.Int16
	}
	return defaultValue
}

// Converts sql.NullFloat64 to an Float or default value
func GetFloatOrDefault(ni sql.NullFloat64, defaultValue float64) interface{} {
	if ni.Valid {
		return ni.Float64
	}
	return defaultValue
}
