package models

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"eresto_pos/backend/database"
)

type TableKot struct {
	Id            int    `db:"id"`
	OrderInstance int    `db:"order_instance"`
	OrderDate     string `db:"order_date"`
	KotInstanceId string `db:"kot_instance_id"`
	//Item          string         `db:"item"`
	Item         []OrderItem    `json:"item"`
	InvId        int            `db:"inv_id"`
	KotNcv       int            `db:"kot_ncv"`
	IsEdited     int            `db:"is_edited"`
	EditedBy     sql.NullInt64  `db:"edited_by"`
	ShortName    string         `db:"short_name"`
	CreatedAt    sql.NullString `db:"created_at"`
	CreatedBy    int            `db:"created_by"`
	UpdatedAt    sql.NullString `db:"updated_at"`
	UpdatedBy    sql.NullInt64  `db:"updated_by"`
	SoftDelete   sql.NullInt64  `db:"soft_delete"`
	SoftDeleteBy sql.NullInt64  `db:"soft_delete_by"`
	SoftDeleteAt sql.NullString `db:"soft_delete_at"`
}

type KotItemJson struct {
	ItemID          int            `db:"item_id" json:"item_id"`
	ItemName        string         `db:"item_name" json:"item_name"`
	ItemPrice       float64        `db:"item_price" json:"item_price"`
	ItemQty         int            `db:"item_qty" json:"item_qty"`
	SpInst          string         `db:"sp_inst" json:"sp_inst"`
	KotNcv          int            `db:"kot_ncv" json:"kot_ncv"`
	SoftDelete      int            `db:"soft_delete" json:"soft_delete"`
	SoftDeleteAt    sql.NullString `db:"soft_delete_at" json:"soft_delete_at"`
	SoftDeleteBy    sql.NullInt64  `db:"soft_delete_by" json:"soft_delete_by"`
	IsEdited        int            `db:"is_edited" json:"is_edited"`
	ItemDiscType    int            `db:"item_disc_type" json:"item_disc_type"`
	ItemDiscPerc    float64        `db:"item_disc_pct" json:"item_disc_pct"`
	ItemDiscAmt     float64        `db:"item_disc_amt" json:"item_disc_amt"`
	KitchenCategory int            `db:"kit_cat" json:"kit_cat"`
}

func GetTableKotsByInvId(db database.DBExecutor, invId int) ([]TableKot, error) {
	rows, err := db.Query(`SELECT id, order_instance, order_date, kot_instance_id, inv_id, kot_ncv, is_edited, edited_by, COALESCE(short_name, '--'), created_at, created_by, updated_at, updated_by, soft_delete, soft_delete_by, soft_delete_at FROM table_kot WHERE inv_id = ?`, invId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kots []TableKot
	for rows.Next() {
		var kot TableKot
		err := rows.Scan(&kot.Id, &kot.OrderInstance, &kot.OrderDate, &kot.KotInstanceId, &kot.InvId, &kot.KotNcv, &kot.IsEdited, &kot.EditedBy, &kot.ShortName, &kot.CreatedAt, &kot.CreatedBy, &kot.UpdatedAt, &kot.UpdatedBy, &kot.SoftDelete, &kot.SoftDeleteBy, &kot.SoftDeleteAt)
		if err != nil {
			return nil, err
		}
		// Fetch the associated order items for this KOT
		orderItems, err := GetOrderItemsByKotId(db, kot.Id)
		if err != nil {
			// You can choose to log the error and continue, or return it.
			// Returning the error here ensures data consistency.
			return nil, fmt.Errorf("failed to get order items for KOT %d: %w", kot.Id, err)
		}
		kot.Item = orderItems
		kots = append(kots, kot)
	}
	return kots, nil
}

// GetKotsByInvId fetches all KOTs for an invoice and includes their associated order items.
func GetKotsByInvId(db database.DBExecutor, invId int, nonNOC bool) ([]TableKot, error) {
	var query string
	if nonNOC {
		query = `
		SELECT id, order_instance, kot_instance_id, kot_ncv, order_date, created_at, COALESCE(short_name, '--'), soft_delete
		FROM table_kot
		WHERE inv_id = ? AND kot_ncv = 0 AND soft_delete=0`
	} else {
		query = `
		SELECT id, order_instance, kot_instance_id, kot_ncv, order_date, created_at, COALESCE(short_name, '--'), soft_delete
		FROM table_kot
		WHERE inv_id = ? AND soft_delete=0`
	}

	rows, err := db.Query(query, invId)
	if err != nil {
		return nil, fmt.Errorf("failed to query table_kot: %w", err)
	}
	defer rows.Close()

	var kots []TableKot
	for rows.Next() {
		var kot TableKot
		// We no longer scan the 'item' field from table_kot
		err := rows.Scan(
			&kot.Id, &kot.OrderInstance, &kot.KotInstanceId,
			&kot.KotNcv, &kot.OrderDate, &kot.CreatedAt, &kot.ShortName, &kot.SoftDelete,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan table_kot row: %w", err)
		}

		// Fetch the associated order items for this KOT
		orderItems, err := GetOrderItemsByKotId(db, kot.Id)
		if err != nil {
			// You can choose to log the error and continue, or return it.
			// Returning the error here ensures data consistency.
			return nil, fmt.Errorf("failed to get order items for KOT %d: %w", kot.Id, err)
		}
		kot.Item = orderItems
		kots = append(kots, kot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return kots, nil
}

func GetKotsByKotId(db database.DBExecutor, kotId int64) (TableKot, error) {
	query := `
		SELECT id, order_instance, kot_instance_id, kot_ncv, inv_id,  created_at, COALESCE(short_name, '--'), soft_delete
		FROM table_kot
		WHERE id = ? LIMIT 1`
	row := db.QueryRow(query, kotId)

	var kot TableKot
	err := row.Scan(&kot.Id, &kot.OrderInstance, &kot.KotInstanceId, &kot.KotNcv, &kot.InvId, &kot.CreatedAt, &kot.ShortName, &kot.SoftDelete)
	if err != nil {
		return kot, fmt.Errorf("failed to scan table_kot: %v", err)
	}

	// Fetch the associated order items for this KOT
	orderItems, err := GetOrderItemsByKotId(db, kot.Id)
	if err != nil {
		// You can choose to log the error and continue, or return it.
		// Returning the error here ensures data consistency.
		return kot, fmt.Errorf("failed to get order items for KOT %d: %w", kot.Id, err)
	}
	kot.Item = orderItems

	return kot, nil
}

func InsertTableKOT(db database.DBExecutor, items []OrderItem, invID int, instanceID string, kotNCV int, userId int) (int, error) {
	var currentKotNum int
	parts := strings.Split(instanceID, "_")
	if len(parts) != 3 {
		log.Println("Invalid format for last_instance:", instanceID)
		return -1, fmt.Errorf("invalid format for last_instance")
	}

	var err error
	currentKotNum, err = strconv.Atoi(parts[2])
	if err != nil {
		log.Println("Failed to parse KOT number from last_instance", err)
		return -1, fmt.Errorf("invalid KOT number in instanceID: %w", err)
	}

	orderDate := time.Now().Format("2006-01-02 15:04:05")

	user := User{}
	if userId == 0 {
		user, err = GetUserInfo(db)
		if err != nil {
			return -1, fmt.Errorf("failed to get user info: %w", err)
		}
		userId = user.UserId
	} else {
		user, err = GetUserShortNameById(db, userId)
		if err != nil {
			return -1, fmt.Errorf("failed to get user short name: %w", err)
		}
	}

	res, err := db.Exec(`INSERT INTO table_kot (
		order_instance, order_date, kot_instance_id, item,
		inv_id, kot_ncv, short_name, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		currentKotNum, orderDate, instanceID, "",
		invID, kotNCV, user.UserShortName, user.UserId, orderDate,
	)
	if err != nil {
		return -1, fmt.Errorf("insert table_kot: %w", err)
	}

	kotId, err := res.LastInsertId()
	if err != nil {
		return -1, fmt.Errorf("get last table_kot id: %w", err)
	}

	//fmt.Println("itemsitemsitemsitemsitems ===== ", items)
	for _, item := range items {
		//fmt.Println("item ====> ", item)
		orderItem := OrderItem{
			KotId:          int(kotId),
			ItemDiscAmt:    item.ItemDiscAmt,
			ItemDiscPct:    item.ItemDiscPct,
			ItemDiscType:   item.ItemDiscType,
			ItemId:         item.ItemId,
			ItemName:       item.ItemName,
			ItemPrice:      item.ItemPrice,
			ItemQty:        item.ItemQty,
			KitCat:         item.KitCat,
			KotNcv:         item.KotNcv,
			SpInst:         item.SpInst,
			IsEdited:       item.IsEdited,
			SoftDelete:     item.SoftDelete,
			SoftDeleteAt:   sql.NullString{}, // Set to NullString since the JSON field is nullable
			SoftDeleteBy:   sql.NullInt64{},
			EditedBy:       sql.NullInt64{},
			CreatedAt:      sql.NullString{String: orderDate, Valid: true},
			CreatedBy:      user.UserId,
			UpdatedAt:      sql.NullString{String: orderDate, Valid: true},
			UpdatedBy:      sql.NullInt64{},
			IsDelivered:    0, // Default for new items
			EstServiceTime: 0,
			DeliveredAt:    sql.NullInt64{},
			DeliveredBy:    sql.NullInt64{},
		}

		//fmt.Println("orderItem ====> ", orderItem)
		_, err := InsertOrderItem(db, orderItem)
		if err != nil {
			fmt.Printf("Failed to insert item %d for KOT ITEM %d: %v", item.ItemId, kotId, err)
			// You may choose to return an error or log it and continue
		}
	}

	return int(kotId), nil
}

func UpdateTableKOT(db database.DBExecutor, kotId int, invID int, instanceID string) error {
	var currentKotNum int
	parts := strings.Split(instanceID, "_")
	if len(parts) != 3 {
		log.Println("Invalid format for last_instance:", instanceID)
		return fmt.Errorf("invalid format for last_instance")
	}

	var err error
	currentKotNum, err = strconv.Atoi(parts[2])
	if err != nil {
		log.Println("Failed to parse KOT number from last_instance", err)
		return fmt.Errorf("invalid KOT number in instanceID: %w", err)
	}

	res, err := db.Exec(`UPDATE table_kot SET
		order_instance = ?, kot_instance_id = ?, inv_id = ?
		WHERE id = ?`,
		currentKotNum, instanceID, invID, kotId,
	)
	if err != nil {
		return fmt.Errorf("failed to execute update on table_kot: %w", err)
	}

	// --- IMPROVEMENT: Check if any row was actually updated ---
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected for table_kot update: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	// --- END IMPROVEMENT ---

	return nil
}

func SoftDeleteKot(db *sql.DB, invId int, kotId int) error {
	user, err := GetUserInfo(db)
	if err != nil {
		log.Println("Failed to get user info")
	}
	deletedAt := time.Now().Format("2006-01-02 15:04:05")
	_, err = db.Exec(`UPDATE table_kot SET soft_delete = 1,soft_delete_by = ?,soft_delete_at = ? WHERE inv_id = ? AND id = ?`, user.UserId, deletedAt, invId, kotId)
	if err != nil {
		return fmt.Errorf("failed to soft delete existing KOT record: %v", err)
	}

	oldDeleteKotItemsQuery := `UPDATE order_items SET is_edited = 0 WHERE is_edited = -1 AND kot_id = ?`
	if _, err := db.Exec(oldDeleteKotItemsQuery, kotId); err != nil {
		return fmt.Errorf("failed to soft delete existing KOT ITEMS record: %w", err)
	}

	deleteKotItemsQuery := `UPDATE order_items SET is_edited = -1, soft_delete = 1, soft_delete_by = ?, soft_delete_at = ? WHERE kot_id = ?`
	if _, err := db.Exec(deleteKotItemsQuery, user.UserId, deletedAt, kotId); err != nil {
		return fmt.Errorf("failed to soft delete existing KOT ITEMS record: %w", err)
	}

	return nil
}

func DeleteKotByID(db database.DBExecutor, kotId int) error {
	// First, delete the associated order items.
	// The column name is corrected to `table_kot_id` to match the schema.
	deleteKotItemsQuery := `DELETE FROM order_items WHERE kot_id = ?`
	if _, err := db.Exec(deleteKotItemsQuery, kotId); err != nil {
		return fmt.Errorf("failed to delete existing KOT ITEMS record: %w", err)
	}

	// Then, delete the main KOT record.
	deleteKotQuery := `DELETE FROM table_kot WHERE id = ?`
	if _, err := db.Exec(deleteKotQuery, kotId); err != nil {
		return fmt.Errorf("failed to delete existing KOT record: %w", err)
	}

	return nil
}

// DeleteKotByInstanceId deletes a KOT record and all its associated order items
// by the invoice ID and KOT instance ID.
func DeleteKotByInstanceId(db *sql.DB, invId int, kotInstanceId string) error {
	// It's a good practice to first find the kotId to delete all related order_items
	var kotId int
	err := db.QueryRow(`SELECT id FROM table_kot WHERE inv_id = ? AND kot_instance_id = ?`, invId, kotInstanceId).Scan(&kotId)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("KOT record not found for invoice ID %d and instance ID %s", invId, kotInstanceId)
		}
		return fmt.Errorf("failed to find KOT ID: %w", err)
	}

	// First, delete the associated order items using the found kotId.
	deleteKotItemsQuery := `DELETE FROM order_items WHERE kot_id = ?`
	if _, err := db.Exec(deleteKotItemsQuery, kotId); err != nil {
		return fmt.Errorf("failed to delete existing KOT ITEMS record: %w", err)
	}

	// Then, delete the main KOT record.
	deleteKotQuery := `DELETE FROM table_kot WHERE id = ?`
	if _, err := db.Exec(deleteKotQuery, kotId); err != nil {
		return fmt.Errorf("failed to delete existing KOT record: %w", err)
	}

	return nil
}

// MoveKot moves a single KOT line from one table/invoice to another
func MoveKot(db *sql.DB, fromInvoiceID int, fromInstanceID string, fromTableID, toTableID int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("starting move kot transaction: %w", err)
	}
	defer tx.Rollback()

	// 1. Load source KOT record
	var kotID, kotIndex, kotNCV int
	var kotItemsJSON string
	query := `SELECT id, order_instance, item, kot_ncv
              FROM table_kot
              WHERE inv_id = ? AND kot_instance_id = ?`
	if err := tx.QueryRow(query, fromInvoiceID, fromInstanceID).
		Scan(&kotID, &kotIndex, &kotItemsJSON, &kotNCV); err != nil {
		return fmt.Errorf("fetch source KOT: %w", err)
	}

	kotItems, err := GetOrderItemsByKotId(tx, kotID)
	if err != nil {
		return fmt.Errorf("load kot items table %d: %w", fromTableID, err)
	}

	// 2. Load source & destination table metadata
	_, err = GetTableByID(tx, fromTableID)
	if err != nil {
		return fmt.Errorf("load source table %d: %w", fromTableID, err)
	}
	dstTable, err := GetTableByID(tx, toTableID)
	if err != nil {
		return fmt.Errorf("load destination table %d: %w", toTableID, err)
	}

	// 3. How many KOTs remain on the source invoice?
	kots, err := GetKotsByInvId(tx, fromInvoiceID, false)
	if err != nil {
		return fmt.Errorf("fetch KOT list for invoice %d: %w", fromInvoiceID, err)
	}

	// Helper to re-calc invoice totals
	recalc := func(tableID int) error {
		if err := CalculateInvoice(tx, tableID); err != nil {
			return fmt.Errorf("recalculate invoice for table %d: %w", tableID, err)
		}
		return nil
	}

	// Cases:
	// A) Source had only one KOT (kotIndex==1 && len(kots)==1)
	if kotIndex == 1 && len(kots) == 1 {
		// A1) Destination empty
		if dstTable.TabStatus == 1 {
			// Move invoice header and KOT instance to the new table
			newInstance := fmt.Sprintf("%d_%d_%d", fromInvoiceID, toTableID, kotIndex)
			if _, err := tx.Exec(`UPDATE invoice_master 
                                  SET table_id=?, tab_label=?, last_instance=?
                                  WHERE id=?`,
				toTableID, dstTable.TabLabel, newInstance, fromInvoiceID,
			); err != nil {
				return fmt.Errorf("move invoice to table %d: %w", toTableID, err)
			}
			if _, err := tx.Exec(`UPDATE table_kot 
                                  SET kot_instance_id=?
                                  WHERE id=?`,
				newInstance, kotID,
			); err != nil {
				return fmt.Errorf("update KOT instance: %w", err)
			}
			if _, err := tx.Exec(`UPDATE tables 
                                  SET inv_id=?, tab_status=2 
                                  WHERE id=?`,
				fromInvoiceID, toTableID,
			); err != nil {
				return fmt.Errorf("assign invoice to dest table %d: %w", toTableID, err)
			}

			// A2) Destination running
		} else {
			newInst, err := UpdateInvoiceLastInstance(tx, dstTable.InvId)
			if err != nil {
				return fmt.Errorf("bump dest invoice instance: %w", err)
			}
			if _, err := InsertTableKOT(tx, kotItems, dstTable.InvId, newInst, kotNCV, 0); err != nil {
				return fmt.Errorf("insert KOT into dest invoice: %w", err)
			}
			if err := DeleteKotByID(tx, kotID); err != nil {
				return fmt.Errorf("delete original KOT %d: %w", kotID, err)
			}
			// And remove the now-empty source invoice entirely
			if err := DeleteInvoiceByID(tx, fromInvoiceID); err != nil {
				return fmt.Errorf("delete empty invoice %d: %w", fromInvoiceID, err)
			}
		}

		// In both A1/A2 we end with dest table active and source table cleared
		if err := UpdateTableStatus(tx, fromTableID, 1); err != nil {
			return fmt.Errorf("clear source table status: %w", err)
		}
		if err := UpdateTableStatus(tx, toTableID, 2); err != nil {
			return fmt.Errorf("activate dest table status: %w", err)
		}
		if err := recalc(toTableID); err != nil {
			return err
		}
		return tx.Commit()
	}

	// B) Source had multiple KOTs
	// B1) Destination empty: clone invoice header
	if dstTable.TabStatus == 1 {
		/* invSettings, err := GetInvoiceSettings(tx)
		if err != nil {
			return err
		}
		tmpl, err := GetInvoiceTemplateById(tx, invSettings.DefInvTmpl)
		if err != nil {
			return err
		} */
		defaultPosTempl, err := GetDefaultInvoiceTemplate(tx)
		if err != nil {
			return fmt.Errorf("failed to fetch Default Invoice Template: %w", err)
		}

		newInvID, newInst, err := CreateInvoice(tx, dstTable, defaultPosTempl, 0)
		if err != nil {
			return fmt.Errorf("failed to create Invoice Time: %w", err)
		}

		if _, err := InsertTableKOT(tx, kotItems, newInvID, newInst, kotNCV, 0); err != nil {
			return fmt.Errorf("insert KOT into new invoice %d: %w", newInvID, err)
		}

		// B2) Destination running: reassign into same invoice
	} else {
		newInst, err := UpdateInvoiceLastInstance(tx, dstTable.InvId)
		if err != nil {
			return fmt.Errorf("bump instance on dest invoice: %w", err)
		}
		if _, err := InsertTableKOT(tx, kotItems, dstTable.InvId, newInst, kotNCV, 0); err != nil {
			return fmt.Errorf("insert KOT into dest invoice %d: %w", dstTable.InvId, err)
		}
	}

	// Finally remove the moved KOT and recalc both tables
	if err := DeleteKotByID(tx, kotID); err != nil {
		return fmt.Errorf("delete original KOT %d: %w", kotID, err)
	}
	if err := recalc(toTableID); err != nil {
		return err
	}
	if err := recalc(fromTableID); err != nil {
		return err
	}

	return tx.Commit()
}

// MoveKot moves a single KOT to a new table. It is designed to be called within an existing transaction.
func MoveKotTableNew(tx database.DBExecutor, fromInvoiceID int, kots []TableKot, fromTableID, toTableID int) error {

	// 1. Get the destination table's details to determine if it's empty or running.
	dstTable, err := GetTableByID(tx, toTableID)
	if err != nil {
		return fmt.Errorf("failed to load destination table %d: %w", toTableID, err)
	}

	var newInvID int
	var newInst string

	// 2. Determine the destination invoice and new KOT instance ID.
	if dstTable.TabStatus == 1 { // Destination table is empty.
		// Create a new invoice for the destination table.
		/* invSettings, err := GetInvoiceSettings(tx)
		if err != nil {
			return fmt.Errorf("failed to get GetInvoiceSettings Time: %w", err)
		}
		tmpl, err := GetInvoiceTemplateById(tx, invSettings.DefInvTmpl)
		if err != nil {
			return fmt.Errorf("failed to get GetInvoiceTemplateById Time: %w", err)
		} */
		defaultPosTempl, err := GetDefaultInvoiceTemplate(tx)
		if err != nil {
			return fmt.Errorf("failed to fetch Default Invoice Template: %w", err)
		}

		newInvID, newInst, err = CreateInvoice(tx, dstTable, defaultPosTempl, 0)
		if err != nil {
			return fmt.Errorf("failed to CreateInvoice Time: %w", err)
		}
	} else { // Destination table is already running.
		// Use the existing invoice on the destination table.
		newInvID = dstTable.InvId
		newInst, err = UpdateInvoiceLastInstance(tx, dstTable.InvId)
		if err != nil {
			return fmt.Errorf("failed to update instance on destination invoice: %w", err)
		}
	}

	// 3. Insert the KOT into the destination invoice.
	for _, kot := range kots {
		if err := UpdateTableKOT(tx, kot.Id, newInvID, newInst); err != nil {
			return fmt.Errorf("failed to insert KOT into destination invoice %d: %w", newInvID, err)
		}
	}

	// 4. Recalculate totals for both the source and destination tables/invoices.
	if err := CalculateInvoice(tx, toTableID); err != nil {
		return fmt.Errorf("failed to recalculate invoice for destination table %d: %w", toTableID, err)
	}

	return nil
}
