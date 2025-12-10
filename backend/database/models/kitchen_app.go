package models

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"eresto_pos/backend/utils"
)

type TableKitchen struct {
	ID        int
	TabLabel  string
	SectionID int
	TabStatus int
	TabType   int
	OrderType int
}

func GetTablesFromDB(db *sql.DB) ([]string, error) {

	rows, err := db.Query("SELECT id, tab_label, section_id, tab_status, tab_type, order_type FROM tables")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var table TableKitchen
		err = rows.Scan(&table.ID, &table.TabLabel, &table.SectionID, &table.TabStatus, &table.TabType, &table.OrderType)
		if err != nil {
			return nil, err
		}
		tables = append(tables, fmt.Sprintf("%d~%s~%d~%d~%d~%d", table.ID, table.TabLabel, table.SectionID, table.TabStatus, table.TabType, table.OrderType))
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tables, nil
}

type PendingItemTill struct {
	KotID int    `json:"kot_id"`
	I     string `json:"i"`
	SPI   string `json:"spi"`
}

type PendingItem struct {
	KotItemID int     `json:"kot_item_id"`
	ItemID    int     `json:"item_id"`
	ItemQty   float64 `json:"item_qty"`
	Captain   string  `json:"captain"`
	TableID   int     `json:"table_id"`
	CreatedAt string  `json:"created_at"`
	IsEdited  int     `json:"is_edited"`
	SpInst    string  `json:"sp_inst"`
}

// KitchenPendingItemsResponse represents the final data to be returned.
type KitchenPendingItemsResponse struct {
	Updated      int               `json:"updated"`
	PendingItems []PendingItemTill `json:"pending_items"`
	EditedItems  string            `json:"edited_items"`
	DeletedItems string            `json:"deleted_items"`
	Lst          int64             `json:"lst"`
}

func GetKitchenPendingItems(db *sql.DB, lts int64) (KitchenPendingItemsResponse, error) {

	ltsDateTime := time.Unix(lts, 0).Format("2006-01-02 15:04:05")

	query := `
		SELECT
			ok.id as kot_item_id,
			tk.inv_id,
			im.table_id,
			ok.item_id,
			ok.item_qty,
			ok.sp_inst,
			ok.created_at,
			ok.is_edited,
			ok.soft_delete,
			IFNULL(u.short_name, '--') as captain
		FROM order_items ok
		LEFT JOIN table_kot tk ON tk.id = ok.kot_id
		LEFT JOIN users u ON u.id = ok.created_by
		JOIN invoice_master im ON im.id = tk.inv_id
		AND ok.isd = 0`

	//log.Println("Pending Items ltsDateTime:", query, lts, ltsDateTime)
	//fmt.Println("query ltsDateTime:", query, lts, ltsDateTime)
	rows, err := db.Query(query)
	if err != nil {
		return KitchenPendingItemsResponse{}, fmt.Errorf("error fetching order items: %v", err)
	}
	defer rows.Close()

	var pendingItems []PendingItemTill

	for rows.Next() {
		var kotItemID, orderID, itemID, isEdited, softDelete int
		var tableID int
		var itemQty float64
		var spInst, captain sql.NullString
		var createdAt time.Time

		err := rows.Scan(&kotItemID, &orderID, &tableID, &itemID, &itemQty, &spInst, &createdAt, &isEdited, &softDelete, &captain)
		if err != nil {
			return KitchenPendingItemsResponse{}, fmt.Errorf("error scanning row: %v", err)
		}

		isEditedDeleted := isEdited
		if softDelete == 1 {
			isEditedDeleted = -1
		}
		iString := fmt.Sprintf("%d~%f~%s~%d~%s~%d",
			itemID,
			itemQty,
			captain.String,
			tableID,
			createdAt.Format("2006-01-02 15:04:05"),
			isEditedDeleted,
		)

		pendingItems = append(pendingItems, PendingItemTill{
			KotID: kotItemID,
			I:     iString,
			SPI:   spInst.String,
		})
	}
	if err = rows.Err(); err != nil {
		return KitchenPendingItemsResponse{}, fmt.Errorf("error during row iteration: %v", err)
	}

	// Step 3: Get recently edited KOT item IDs
	var editedItemIDs []string
	editedRows, err := db.Query("SELECT id FROM order_items WHERE is_edited > 0 AND updated_at > ?", ltsDateTime)
	if err != nil {
		return KitchenPendingItemsResponse{}, fmt.Errorf("error fetching edited items: %v", err)
	}
	defer editedRows.Close()
	for editedRows.Next() {
		var id int
		if err := editedRows.Scan(&id); err != nil {
			return KitchenPendingItemsResponse{}, fmt.Errorf("error scanning edited item ID: %v", err)
		}
		editedItemIDs = append(editedItemIDs, fmt.Sprint(id))
	}
	if err = editedRows.Err(); err != nil {
		return KitchenPendingItemsResponse{}, fmt.Errorf("error during edited row iteration: %v", err)
	}

	// Step 4: Get recently deleted KOT item IDs
	var deletedItemIDs []string
	deletedRows, err := db.Query("SELECT id FROM order_items WHERE soft_delete = 1 AND updated_at > ?", ltsDateTime)
	if err != nil {
		return KitchenPendingItemsResponse{}, fmt.Errorf("error fetching deleted items: %v", err)
	}
	defer deletedRows.Close()
	for deletedRows.Next() {
		var id int
		if err := deletedRows.Scan(&id); err != nil {
			return KitchenPendingItemsResponse{}, fmt.Errorf("error scanning deleted item ID: %v", err)
		}
		deletedItemIDs = append(deletedItemIDs, fmt.Sprint(id))
	}
	if err = deletedRows.Err(); err != nil {
		return KitchenPendingItemsResponse{}, fmt.Errorf("error during deleted row iteration: %v", err)
	}

	updatedStatus := 0
	if len(pendingItems) > 0 || len(editedItemIDs) > 0 || len(deletedItemIDs) > 0 {
		updatedStatus = 1
	}

	response := KitchenPendingItemsResponse{
		Updated:      updatedStatus,
		PendingItems: pendingItems,
		EditedItems:  strings.Join(editedItemIDs, ","),
		DeletedItems: strings.Join(deletedItemIDs, ","),
		Lst:          time.Now().Unix(),
	}

	return response, nil
}

func GetKitchenDeliveredItems(db *sql.DB) ([]PendingItemTill, error) {

	query := `
		SELECT
			ok.id as kot_item_id,
			tk.inv_id,
			im.table_id,
			ok.item_id,
			ok.item_qty,
			ok.sp_inst,
			ok.created_at,
			ok.is_edited,
			ok.soft_delete,
			IFNULL(u.short_name, '--') as captain,
			ok.dtd
		FROM order_items ok
		LEFT JOIN table_kot tk ON tk.id = ok.kot_id
		LEFT JOIN users u ON u.id = ok.created_by
		JOIN invoice_master im ON im.id = tk.inv_id
		AND ok.isd > 0
		AND ok.soft_delete = 0`

	var pendingItems []PendingItemTill

	rows, err := db.Query(query)
	if err != nil {
		return pendingItems, fmt.Errorf("error fetching order items: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var kotItemID, orderID, tableID, itemID, isEdited, softDelete, dtd int
		//var dtd sql.NullInt
		var itemQty float64
		var spInst, captain sql.NullString
		var createdAt time.Time

		err := rows.Scan(&kotItemID, &orderID, &tableID, &itemID, &itemQty, &spInst, &createdAt, &isEdited, &softDelete, &captain, &dtd)
		if err != nil {
			return pendingItems, fmt.Errorf("error scanning row: %v", err)
		}

		iString := fmt.Sprintf("%d~%f~%s~%d~%s~%d~%d",
			itemID,
			itemQty,
			captain.String,
			tableID,
			createdAt.Format("2006-01-02 15:04:05"),
			isEdited,
			utils.ToInt(dtd),
		)

		pendingItems = append(pendingItems, PendingItemTill{
			KotID: kotItemID,
			I:     iString,
			SPI:   spInst.String,
		})
	}
	if err = rows.Err(); err != nil {
		return pendingItems, fmt.Errorf("error during row iteration: %v", err)
	}

	return pendingItems, nil
}

func GetKitchenDeletedItems(db *sql.DB) ([]PendingItemTill, error) {

	query := `
		SELECT
			ok.id as kot_item_id,
			tk.inv_id,
			im.table_id,
			ok.item_id,
			ok.item_qty,
			ok.sp_inst,
			ok.created_at,
			ok.is_edited,
			ok.soft_delete,
			IFNULL(u.short_name, '--') as captain
		FROM order_items ok
		LEFT JOIN table_kot tk ON tk.id = ok.kot_id
		LEFT JOIN users u ON u.id = ok.created_by
		JOIN invoice_master im ON im.id = tk.inv_id
		AND ok.soft_delete > 0`

	var pendingItems []PendingItemTill

	rows, err := db.Query(query)
	if err != nil {
		return pendingItems, fmt.Errorf("error fetching order items: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var kotItemID, orderID, tableID, itemID, isEdited, softDelete int
		var itemQty float64
		var spInst, captain sql.NullString
		var createdAt time.Time

		err := rows.Scan(&kotItemID, &orderID, &tableID, &itemID, &itemQty, &spInst, &createdAt, &isEdited, &softDelete, &captain)
		if err != nil {
			return pendingItems, fmt.Errorf("error scanning row: %v", err)
		}

		iString := fmt.Sprintf("%d~%f~%s~%d~%s~%d",
			itemID,
			itemQty,
			captain.String,
			tableID,
			createdAt.Format("2006-01-02 15:04:05"),
			isEdited,
		)

		pendingItems = append(pendingItems, PendingItemTill{
			KotID: kotItemID,
			I:     iString,
			SPI:   spInst.String,
		})
	}
	if err = rows.Err(); err != nil {
		return pendingItems, fmt.Errorf("error during row iteration: %v", err)
	}

	return pendingItems, nil
}

func UpdateKitchenItemStatus(db *sql.DB, kotItemIDs []int, status int, deliveredBy int) ([]int, error) {
	if len(kotItemIDs) == 0 {
		return nil, nil
	}

	// !! IMPORTANT: Replace "Asia/Kolkata" with your server's actual timezone !!
	// This must match the timezone of the timestamps stored in your database.
	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		log.Printf("CRITICAL: Could not load server timezone: %v", err)
		return nil, fmt.Errorf("could not load server timezone: %v", err)
	}

	var failedIDs []int

	// STEP 1: Get the current time as a time.Time object in UTC.
	nowUTC := time.Now()

	for _, id := range kotItemIDs {
		var item struct {
			Id             int
			CreatedAt      sql.NullString
			EstServiceTime int
		}
		err := db.QueryRow("SELECT oi.id, oi.created_at, itm.delivery_time FROM order_items oi JOIN items itm ON itm.id = oi.item_id WHERE oi.id = ?", id).Scan(&item.Id, &item.CreatedAt, &item.EstServiceTime)
		if err != nil {
			failedIDs = append(failedIDs, id)
			log.Printf("Error fetching item %d: %v", id, err)
			continue
		}

		if !item.CreatedAt.Valid {
			failedIDs = append(failedIDs, id)
			log.Printf("Item %d has a NULL created_at timestamp", id)
			continue
		}

		// STEP 2: Convert the database string into a correct time.Time object.
		createdAt, err := time.ParseInLocation("2006-01-02T15:04:05Z", item.CreatedAt.String, location)
		if err != nil {
			failedIDs = append(failedIDs, id)
			log.Printf("Error parsing time for item %d: %v", id, err)
			continue
		}

		var isdStatus int
		var dtd int64

		if status == 0 {
			isdStatus = 0
			dtd = 0
		} else {

			//fmt.Println("createdAt: ", createdAt, "nowUTC: ", nowUTC)
			// STEP 3: Calculate the duration using the two time.Time objects.
			duration := nowUTC.Sub(createdAt)
			dtd = int64(duration.Minutes())

			if dtd < 0 {
				dtd = 0
			}

			isdStatus = 3
			if dtd < int64(item.EstServiceTime) {
				isdStatus = 1
			} else if dtd <= int64(item.EstServiceTime*2) {
				isdStatus = 2
			} else if dtd > 120 {
				isdStatus = 9
			}
		}

		_, err = db.Exec(
			"UPDATE order_items SET isd = ?, dtd = ?, dlvr_by = ?, updated_at = ? WHERE id = ?",
			isdStatus, dtd, deliveredBy, nowUTC, id,
		)
		if err != nil {
			failedIDs = append(failedIDs, id)
			log.Printf("Error updating item %d: %v", id, err)
		}
	}

	var finalErr error
	if len(failedIDs) > 0 {
		finalErr = fmt.Errorf("some KOT items could not be updated")
	}
	return failedIDs, finalErr
}

type ActiveKot struct {
	Kot   string            `json:"kot"`
	Items []PendingItemTill `json:"items"`
}

func GetActiveItemsKotWise(db *sql.DB) ([]ActiveKot, error) {

	var activeKots []ActiveKot
	// Step 1: Get undelivered KOT instance IDs.
	queryIDs := `
		SELECT DISTINCT ok.kot_id
		FROM order_items ok
		WHERE ok.isd = 0`

	rowsIDs, err := db.Query(queryIDs)
	if err != nil {
		return activeKots, fmt.Errorf("error fetching undelivered KOT instance IDs: %v", err)
	}
	defer rowsIDs.Close()

	var kotItemIDs []int
	for rowsIDs.Next() {
		var id int
		if err := rowsIDs.Scan(&id); err != nil {
			return activeKots, fmt.Errorf("error scanning KOT item ID: %v", err)
		}
		kotItemIDs = append(kotItemIDs, id)
	}

	if len(kotItemIDs) == 0 {
		return activeKots, nil
	}

	// Step 2: Fetch all items for the identified KOTs.
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(kotItemIDs)), ",")
	queryItems := fmt.Sprintf(`
		SELECT
			ok.id as kot_item_id,
			ok.kot_id,
			tk.inv_id,
			im.table_id,
			ok.item_name,
			ok.item_qty,
			itm.delivery_time,
			ok.sp_inst,
			ok.created_at,
			ok.isd,
			ok.is_edited,
			ok.soft_delete,
			IFNULL(u.short_name, '--') as captain
		FROM order_items ok
		JOIN table_kot tk ON tk.id = ok.kot_id
		LEFT JOIN users u ON u.id = ok.created_by
		JOIN items itm ON itm.id = ok.item_id
		JOIN invoice_master im ON im.id = tk.inv_id
		WHERE ok.soft_delete = 0 AND ok.kot_id IN (%s)
		ORDER BY ok.kot_id, ok.created_at`, placeholders)

	args := []interface{}{}
	for _, id := range kotItemIDs {
		args = append(args, id)
	}

	rowsItems, err := db.Query(queryItems, args...)
	if err != nil {
		return activeKots, fmt.Errorf("error fetching active KOT items: %v", err)
	}
	defer rowsItems.Close()

	// Use a map to group items by their kot_instance_id.
	groupedKots := make(map[int]struct {
		firstItem struct {
			InvID     int
			TableID   sql.NullInt64
			Captain   string
			CreatedAt time.Time
		}
		items     []PendingItemTill
		delivered int
		pending   int
	})

	for rowsItems.Next() {
		var kotID, kotItemID, invID, deliveryTime, isd, isEdited, softDelete int
		var tableID sql.NullInt64
		var itemName, spInst, captain sql.NullString
		var qty float64
		var createdAt time.Time

		err := rowsItems.Scan(&kotItemID, &kotID, &invID, &tableID, &itemName, &qty, &deliveryTime, &spInst, &createdAt, &isd, &isEdited, &softDelete, &captain)
		if err != nil {
			return activeKots, fmt.Errorf("error scanning active KOT item row: %v", err)
		}

		isEditedDeleted := isEdited
		if softDelete > 0 {
			isEditedDeleted = -1
		}

		// Create the concatenated 'i' string.
		iString := fmt.Sprintf("%s~%.2f~%d~%d~%d", itemName.String, qty, deliveryTime, isd, isEditedDeleted)
		item := PendingItemTill{
			KotID: kotID,
			I:     iString,
			SPI:   spInst.String,
		}

		group, ok := groupedKots[kotID]
		if !ok {
			// This is the first item of a new KOT, initialize the group.
			group = struct {
				firstItem struct {
					InvID     int
					TableID   sql.NullInt64
					Captain   string
					CreatedAt time.Time
				}
				items     []PendingItemTill
				delivered int
				pending   int
			}{
				firstItem: struct {
					InvID     int
					TableID   sql.NullInt64
					Captain   string
					CreatedAt time.Time
				}{
					InvID:     invID,
					TableID:   tableID,
					Captain:   captain.String,
					CreatedAt: createdAt,
				},
				items: []PendingItemTill{},
			}
		}

		// Append item and update counts.
		group.items = append(group.items, item)
		if isd > 0 {
			group.delivered++
		} else {
			group.pending++
		}
		groupedKots[kotID] = group
	}

	// Step 3: Build the final response array.

	for _, group := range groupedKots {
		total := group.delivered + group.pending
		kotString := fmt.Sprintf("%d~%d~%s~%d~%d~%d~%s",
			group.firstItem.InvID,
			int(group.firstItem.TableID.Int64),
			group.firstItem.Captain,
			total,
			group.delivered,
			group.pending,
			group.firstItem.CreatedAt.Format("2006-01-02 15:04:05"),
		)
		activeKots = append(activeKots, ActiveKot{
			Kot:   kotString,
			Items: group.items,
		})
	}

	return activeKots, nil
}

/*Kitchen Dashboard Used*/
type PendingKot struct {
	KotItemID int     `json:"kot_item_id"`
	ItemID    int     `json:"item_id"`
	ItemQty   float64 `json:"item_qty"`
	Captain   string  `json:"captain,omitempty"`
	TableID   int     `json:"table_id"`
	CreatedAt string  `json:"created_at"`
	IsEdited  int     `json:"is_edited"`
	SpInst    string  `json:"sp_inst,omitempty"`
}

func GetKitchenPendingKots(db *sql.DB) ([]PendingKot, error) {

	var pendingKots []PendingKot

	query := `
		SELECT
			ok.id,
			im.table_id,
			ok.item_id,
			ok.item_qty,
			ok.sp_inst,
			ok.created_at,
			ok.is_edited,
			ok.soft_delete,
			IFNULL(u.short_name, '--') as captain
		FROM order_items ok
		LEFT JOIN table_kot tk ON tk.id = ok.kot_id
		LEFT JOIN users u ON u.id = ok.created_by
		JOIN invoice_master im ON im.id = tk.inv_id
		WHERE ok.isd = 0
		AND ok.soft_delete = 0`

	rows, err := db.Query(query)
	if err != nil {
		return pendingKots, fmt.Errorf("error fetching order items: %v", err)
	}
	defer rows.Close()

	for rows.Next() {
		var kotItemID, itemID, isEdited, softDelete int
		var tableID sql.NullInt64   // Use sql.NullInt64 to handle NULL
		var itemQty sql.NullFloat64 // Use sql.NullFloat64 to handle NULL
		var spInst, captain sql.NullString
		var createdAt time.Time

		err := rows.Scan(&kotItemID, &tableID, &itemID, &itemQty, &spInst, &createdAt, &isEdited, &softDelete, &captain)
		if err != nil {
			return pendingKots, fmt.Errorf("error scanning row: %v", err)
		}

		// Fill the PendingKot struct with the scanned values, checking for nulls
		pendingKots = append(pendingKots, PendingKot{
			KotItemID: kotItemID,
			ItemID:    itemID,
			ItemQty:   itemQty.Float64,
			Captain:   captain.String,
			TableID:   int(tableID.Int64), // Convert to int
			CreatedAt: createdAt.Format("2006-01-02 15:04:05"),
			IsEdited:  isEdited,
			SpInst:    spInst.String,
		})
	}
	if err = rows.Err(); err != nil {
		return pendingKots, fmt.Errorf("error during row iteration: %v", err)
	}

	return pendingKots, nil
}

func CheckPendingDeliveryKots(db *sql.DB, invId int) ([]PendingKot, error) {
	var kots []PendingKot
	query := `
		SELECT oi.id,
			oi.item_id,
			oi.item_qty,
			oi.sp_inst,
			oi.created_at,
			oi.is_edited
		FROM table_kot tk
		JOIN order_items oi ON oi.kot_id = tk.id
		WHERE tk.inv_id = ? AND oi.isd = 0 AND oi.soft_delete = 0`
	rows, err := db.Query(query, invId)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch pending delivery KOTs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var kot PendingKot
		var createdAt time.Time
		if err := rows.Scan(&kot.KotItemID, &kot.ItemID, &kot.ItemQty, &kot.SpInst, &createdAt, &kot.IsEdited); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		kot.CreatedAt = createdAt.Format("2006-01-02 15:04:05")
		kots = append(kots, kot)
	}

	return kots, nil
}
