package models

import (
	"database/sql"
	"fmt"
	"time"

	"eresto_pos/backend/database"
)

// OrderItem represents a row in the order_items database table, with JSON tags added.
type OrderItem struct {
	Id           int            `db:"id" json:"id"`
	KotId        int            `db:"kot_id" json:"kot_id"` // Foreign key to the table_kot table
	ItemDiscAmt  float64        `db:"item_disc_amt" json:"item_disc_amt"`
	ItemDiscPct  float64        `db:"item_disc_pct" json:"item_disc_pct"`
	ItemDiscType int            `db:"item_disc_type" json:"item_disc_type"`
	ItemId       int            `db:"item_id" json:"item_id"`
	ItemName     string         `db:"item_name" json:"item_name"`
	ItemPrice    float64        `db:"item_price" json:"item_price"`
	ItemQty      int            `db:"item_qty" json:"item_qty"`
	KitCat       int            `db:"kit_cat" json:"kit_cat"`
	KotNcv       int            `db:"kot_ncv" json:"kot_ncv"`
	SpInst       string         `db:"sp_inst" json:"sp_inst"`
	IsEdited     int            `db:"is_edited" json:"is_edited"`
	SoftDelete   int            `db:"soft_delete" json:"soft_delete"`
	SoftDeleteAt sql.NullString `db:"soft_delete_at" json:"soft_delete_at"`
	SoftDeleteBy sql.NullInt64  `db:"soft_delete_by" json:"soft_delete_by"`
	EditedBy     sql.NullInt64  `db:"edited_by" json:"edited_by"`
	CreatedAt    sql.NullString `db:"created_at" json:"created_at"`
	CreatedBy    int            `db:"created_by" json:"created_by"`
	UpdatedAt    sql.NullString `db:"updated_at" json:"updated_at"`
	UpdatedBy    sql.NullInt64  `db:"updated_by" json:"updated_by"`

	// New fields for kitchen implementation
	IsDelivered    int           `db:"isd" json:"isd"`
	EstServiceTime int           `db:"est" json:"est"`
	DeliveredAt    sql.NullInt64 `db:"dtd" json:"dtd"`
	DeliveredBy    sql.NullInt64 `db:"dlvr_by" json:"dlvr_by"`
}

// GetOrderItemsByTableKotID fetches all order items for a specific KOT ID.
func GetOrderItemsByKotId(db database.DBExecutor, tableKotID int) ([]OrderItem, error) {
	query := `
		SELECT
			id, kot_id, item_disc_amt, item_disc_pct, item_disc_type,
			item_id, item_name, item_price, item_qty, kit_cat, kot_ncv, sp_inst,
			is_edited, soft_delete, soft_delete_at, soft_delete_by, edited_by,
			created_at, created_by, updated_at, updated_by,
			isd, est, dtd, dlvr_by
		FROM order_items
		WHERE kot_id = ?`

	rows, err := db.Query(query, tableKotID)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var items []OrderItem
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(
			&item.Id, &item.KotId, &item.ItemDiscAmt, &item.ItemDiscPct, &item.ItemDiscType,
			&item.ItemId, &item.ItemName, &item.ItemPrice, &item.ItemQty, &item.KitCat, &item.KotNcv, &item.SpInst,
			&item.IsEdited, &item.SoftDelete, &item.SoftDeleteAt, &item.SoftDeleteBy, &item.EditedBy,
			&item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy,
			&item.IsDelivered, &item.EstServiceTime, &item.DeliveredAt, &item.DeliveredBy,
		); err != nil {
			return nil, fmt.Errorf("scanning row failed: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return items, nil
}

// InsertOrderItem inserts a new OrderItem into the database.
func InsertOrderItem(db database.DBExecutor, item OrderItem) (int64, error) {
	// SQL INSERT statement with placeholders for all fields.
	query := `
		INSERT INTO order_items (
			kot_id, item_disc_amt, item_disc_pct, item_disc_type, item_id,
			item_name, item_price, item_qty, kit_cat, kot_ncv, sp_inst, is_edited,
			soft_delete, soft_delete_at, soft_delete_by, edited_by, created_at,
			created_by, updated_at, updated_by, isd, est, dtd, dlvr_by
		) VALUES (
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?, ?, 
			?, ?, ?, ?, ?,
			?, ?, ?, ?, ?, ?, ?
		)`

	// Use the current time for created_at and updated_at if they are not set.
	if !item.CreatedAt.Valid {
		item.CreatedAt = sql.NullString{String: time.Now().Format("2006-01-02 15:04:05"), Valid: true}
	}
	if !item.UpdatedAt.Valid {
		item.UpdatedAt = sql.NullString{String: time.Now().Format("2006-01-02 15:04:05"), Valid: true}
	}

	result, err := db.Exec(
		query,
		item.KotId, item.ItemDiscAmt, item.ItemDiscPct, item.ItemDiscType, item.ItemId,
		item.ItemName, item.ItemPrice, item.ItemQty, item.KitCat, item.KotNcv, item.SpInst, item.IsEdited,
		item.SoftDelete, item.SoftDeleteAt, item.SoftDeleteBy, item.EditedBy, item.CreatedAt,
		item.CreatedBy, item.UpdatedAt, item.UpdatedBy,
		item.IsDelivered, item.EstServiceTime, item.DeliveredAt, item.DeliveredBy,
	)
	if err != nil {
		return 0, fmt.Errorf("insertion failed: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert ID: %w", err)
	}

	return id, nil
}

func GetOrderItemsByInvId(db database.DBExecutor, invId int) ([]OrderItem, error) {
	query := `
		SELECT
			oi.id, oi.kot_id, oi.item_disc_amt, oi.item_disc_pct, oi.item_disc_type,
			oi.item_id, oi.item_name, oi.item_price, oi.item_qty, oi.kit_cat, oi.kot_ncv, oi.sp_inst,
			oi.is_edited, oi.soft_delete, oi.soft_delete_at, oi.soft_delete_by, oi.edited_by,
			oi.created_at, oi.created_by, oi.updated_at, oi.updated_by,
			oi.isd, oi.est, oi.dtd, oi.dlvr_by
		FROM order_items oi
		JOIN table_kot tk ON tk.id = oi.kot_id 
		WHERE inv_id = ?`

	rows, err := db.Query(query, invId)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var items []OrderItem
	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(
			&item.Id, &item.KotId, &item.ItemDiscAmt, &item.ItemDiscPct, &item.ItemDiscType,
			&item.ItemId, &item.ItemName, &item.ItemPrice, &item.ItemQty, &item.KitCat, &item.KotNcv, &item.SpInst,
			&item.IsEdited, &item.SoftDelete, &item.SoftDeleteAt, &item.SoftDeleteBy, &item.EditedBy,
			&item.CreatedAt, &item.CreatedBy, &item.UpdatedAt, &item.UpdatedBy,
			&item.IsDelivered, &item.EstServiceTime, &item.DeliveredAt, &item.DeliveredBy,
		); err != nil {
			return nil, fmt.Errorf("scanning row failed: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return items, nil
}

func GetCountItemsByInvID(db database.DBExecutor, invId int) (int, error) {
	query := `
		SELECT count(oi.id)
		FROM order_items oi
		JOIN table_kot tk ON tk.id = oi.kot_id 
		WHERE inv_id = ?`
	var count int
	err := db.QueryRow(query, invId).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("query failed: %w", err)
	}
	return count, nil
}
