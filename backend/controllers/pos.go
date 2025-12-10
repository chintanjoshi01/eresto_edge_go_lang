package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"eresto_pos/backend/api"
	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/print_pdf"
	"eresto_pos/backend/services"
)

type CustomerDetails struct {
	Name       string `json:"cust_name"`
	Mobile     string `json:"cust_mobile"`
	Address    string `json:"cust_address"`
	NumPersons int    `json:"no_of_persons"`
	GstNo      string `json:"cust_gst_no"`
}

type SubmitKotRequest struct {
	OrderDetails struct {
		OrderID    int    `json:"order_id"`
		TableID    int    `json:"table_id"`
		TabType    int    `json:"tab_type"`
		PreOrderId string `json:"pre_order_id"`
	} `json:"order_details"`
	CustDetails CustomerDetails    `json:"cust_details"`
	KotItems    []models.OrderItem `json:"kot"`
}

// SubmitKot orchestrates invoice creation/update, KOT insertion, and customer details update
func SubmitKot(db *sql.DB, req SubmitKotRequest) (int, error) {
	// 1. Fetch table metadata
	table, err := models.GetTableByID(db, req.OrderDetails.TableID)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch table: %w", err)
	}

	var invID int
	var instanceID string

	// 2. Create or update invoice
	if table.TabStatus == 1 {

		DefaultPosTempl, err := models.GetDefaultInvoiceTemplate(db)
		if err != nil {
			return 0, fmt.Errorf("failed to fetch Default Invoice Template: %w", err)
		}

		// No invoice yet: create a new one
		invID, instanceID, err = models.CreateInvoice(db, table, DefaultPosTempl, 0)
		if err != nil {
			return 0, fmt.Errorf("failed to create Invoice Time: %w", err)
		}
		// Update table status and invoice ID
		table.TabStatus = 2
		table.InvId = invID
	} else {
		// Invoice exists: bump the last_instance
		invID = table.InvId
		instanceID, err = models.UpdateInvoiceLastInstance(db, invID)
		if err != nil {
			log.Printf("warning: failed to update invoice last instance: %v", err)
			return 0, fmt.Errorf("failed to update invoice last instance: %w", err)
		}
	}

	// Compute fullKotNCV: first non-zero KotNCV if any
	fullKotNCV := 1
	for index, it := range req.KotItems {
		if it.KotNcv == 0 {
			fullKotNCV = it.KotNcv
			break
		} else {
			req.KotItems[index].ItemDiscAmt = (it.ItemPrice * float64(it.ItemQty))
			req.KotItems[index].ItemDiscPct = 100
			req.KotItems[index].ItemDiscType = 9
		}
	}

	// 4. Insert KOT record
	kotId, err := models.InsertTableKOT(db, req.KotItems, invID, instanceID, fullKotNCV, 0)
	if err != nil {
		return 0, fmt.Errorf("failed to insert KOT: %w", err)
	}

	err = models.CalculateInvoice(db, table.Id)
	if err != nil {
		log.Println("Failed to calculate invoice: ", err)
		return 0, fmt.Errorf("could not calculate invoice for table %d: %v", table.Id, err)
	}

	if table.TabStatus == 3 {
		if err := models.UpdateTableStatus(database.DB, table.Id, 2); err != nil {
			return 0, fmt.Errorf("faileed to update table status %d: %v", table.Id, err)
		}
	}

	// 5. Update customer details
	if err = models.UpdateCustomerDetails(db, invID, req.CustDetails.Name, req.CustDetails.Mobile, req.CustDetails.NumPersons, req.CustDetails.GstNo); err != nil {
		return 0, fmt.Errorf("failed to update customer details: %w", err)
	}

	if req.OrderDetails.PreOrderId != "" {
		if err = models.UpdateInvoicePreOrderIds(db, invID, req.OrderDetails.PreOrderId); err != nil {
			return 0, fmt.Errorf("failed to update customer details: %w", err)
		}
	}

	return kotId, nil
}

// EditKot updates a KOT and its associated order items using a database transaction.
func EditKot(db *sql.DB, kotId int, kotItems []models.OrderItem, userId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // The rollback will be ignored if the transaction is committed

	log.Println("Start EditKot fun and kot id: ", kotId)
	// Retrieve user information
	user := models.User{}
	if userId == 0 {
		user, err = models.GetUserInfo(tx) // Pass the transaction executor to GetUserInfo
		if err != nil {
			log.Println("Failed to get user info in EditKot time")
			return err
		}
	} else {
		user, err = models.GetUserShortNameById(tx, userId) // Pass the transaction executor to GetUserShortNameById
		if err != nil {
			return fmt.Errorf("failed to get user short name in EditKot time: %w", err)
		}
	}

	// Retrieve old items from the database
	oldItems, err := models.GetOrderItemsByKotId(tx, kotId) // Pass the transaction executor
	if err != nil {
		return err
	}

	// Use the new compareAndUpdateItems function to get a list of items to process
	updatedItems, isEdited := compareAndUpdateItems(oldItems, kotItems)

	if isEdited {
		for _, item := range updatedItems {
			if item.Id == 0 {
				// Insert new items
				insertQuery := `
					INSERT INTO order_items (
						kot_id, item_disc_amt, item_disc_pct, item_disc_type, item_id, item_name,
						item_price, item_qty, kit_cat, kot_ncv, sp_inst, is_edited,
						created_at, created_by, isd, est
					) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

				createdAt := time.Now().Format("2006-01-02 15:04:05")
				_, err := tx.Exec(insertQuery,
					kotId, item.ItemDiscAmt, item.ItemDiscPct, item.ItemDiscType, item.ItemId, item.ItemName,
					item.ItemPrice, item.ItemQty, item.KitCat, item.KotNcv, item.SpInst, item.IsEdited,
					createdAt, user.UserId, item.IsDelivered, item.EstServiceTime,
				)
				if err != nil {
					return fmt.Errorf("failed to insert new order item: %w", err)
				}
			} else {
				// Update existing items that have changed, including soft deletions
				updateQuery := `
					UPDATE order_items
					SET item_disc_amt = ?, item_disc_pct = ?, item_disc_type = ?,
						item_qty = ?, item_price = ?, sp_inst = ?, kot_ncv = ?, is_edited = ?,
						soft_delete = ?, soft_delete_at = ?, soft_delete_by = ?,
						updated_at = ?, updated_by = ?
					WHERE id = ?`

				updatedAt := time.Now().Format("2006-01-02 15:04:05")
				var softDeleteAt, softDeleteBy interface{}
				if item.SoftDelete == 1 {
					softDeleteAt = updatedAt
					softDeleteBy = user.UserId
				} else {
					// Set to NULL if not soft-deleted
					softDeleteAt = nil
					softDeleteBy = nil
				}

				_, err := tx.Exec(updateQuery,
					item.ItemDiscAmt, item.ItemDiscPct, item.ItemDiscType, item.ItemQty, item.ItemPrice, item.SpInst, item.KotNcv, item.IsEdited, item.SoftDelete, softDeleteAt, softDeleteBy, updatedAt, user.UserId, item.Id,
				)
				if err != nil {
					return fmt.Errorf("failed to update order item: %w", err)
				}
			}
		}

		// Update the main KOT record if any changes were made
		updateKotQuery := `UPDATE table_kot SET is_edited = 1, edited_by = ?, updated_at = ? WHERE id = ?`
		updatedAt := time.Now().Format("2006-01-02 15:04:05")
		_, err = tx.Exec(updateKotQuery, user.UserId, updatedAt, kotId)
		if err != nil {
			return fmt.Errorf("failed to update table_kot: %w", err)
		}

		var invID int
		err = tx.QueryRow("SELECT inv_id FROM table_kot WHERE id = ? LIMIT 1", kotId).Scan(&invID)
		if err != nil {
			log.Println("Failed to get invoice ID : Kot ID: ", kotId, err)
			return fmt.Errorf("failed to get invoice ID: %w", err)
		}

		log.Println("Editkot kotId And invID : ", kotId, invID)

		err = models.CalculateInvoiceByInvId(tx, invID)
		if err != nil {
			log.Println("Failed to calculate invoice Editkot Time: ", err)
			return fmt.Errorf("could not calculate invoice for table %d: %v", invID, err)
		}

	} else {
		log.Println("Not Edited Items Found: Kot ID: ", kotId, " | isEdited: ", isEdited)
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// compareAndUpdateItems compares old and new item lists and returns a list of items to be updated.
func compareAndUpdateItems(oldItems, newItems []models.OrderItem) ([]models.OrderItem, bool) {
	isEdited := false
	updatedItems := make([]models.OrderItem, 0)

	// Create a map of old items for easy lookup
	oldItemsMap := make(map[int]models.OrderItem)
	for _, item := range oldItems {
		oldItemsMap[item.Id] = item
	}

	log.Println("before old ItemsMap: ", oldItemsMap)
	log.Println("before new ItemsMap: ", oldItemsMap)

	// Process new items:
	// - If an item is new (ID = 0), mark it for insertion.
	// - If an item exists (ID != 0), check for changes and mark it for update.
	for _, newItem := range newItems {
		if newItem.Id == 0 {
			// This is a new item
			newItem.IsEdited = 9
			if newItem.KotNcv > 0 {
				newItem.ItemDiscType = 9
				newItem.ItemDiscPct = 100
				newItem.ItemDiscAmt = (newItem.ItemPrice * float64(newItem.ItemQty))
			}
			updatedItems = append(updatedItems, newItem)
			isEdited = true
		} else {
			if oldItem, found := oldItemsMap[newItem.Id]; found {
				if oldItem.ItemQty != newItem.ItemQty && oldItem.SpInst != newItem.SpInst {
					newItem.IsEdited = 3
					isEdited = true
				} else if oldItem.ItemQty != newItem.ItemQty {
					newItem.IsEdited = 1
					isEdited = true
				} else if oldItem.ItemPrice != newItem.ItemPrice {
					// Price change
					isEdited = true
				} else if oldItem.SpInst != newItem.SpInst {
					newItem.IsEdited = 2
					isEdited = true
				} else if oldItem.KotNcv != newItem.KotNcv { //If item becomes complementary or void then we have edited it.
					if newItem.KotNcv > 0 {
						newItem.ItemDiscType = 9
						newItem.ItemDiscPct = 100
						newItem.ItemDiscAmt = (newItem.ItemPrice * float64(newItem.ItemQty))
					} else {
						newItem.ItemDiscType = 0
						newItem.ItemDiscPct = 0
						newItem.ItemDiscAmt = 0
					}
					isEdited = true
				} else if oldItem.SoftDelete != newItem.SoftDelete {

					if newItem.SoftDelete == 0 {
						newItem.IsEdited = 9 // Item was soft-deleted and is now re-added
					} else {
						newItem.IsEdited = 0 // Item is being soft-deleted
					}
					isEdited = true
				}
				newItem.KotId = oldItem.KotId
				updatedItems = append(updatedItems, newItem)
				delete(oldItemsMap, newItem.Id)
			} else {
				log.Println("Not Found Item : ", newItem.Id)
			}
		}
	}

	log.Println("after Deleted ItemsMap: ", oldItemsMap)
	// Handle deleted items (items in old but not in new)
	for _, oldItem := range oldItemsMap {
		if oldItem.SoftDelete == 1 {
			oldItem.IsEdited = 0
		} else {
			oldItem.IsEdited = -1
		}
		oldItem.SoftDelete = 1 // Mark as soft deleted
		updatedItems = append(updatedItems, oldItem)
		isEdited = true
	}

	log.Println("after Updated  Items : ", isEdited, updatedItems)

	return updatedItems, isEdited
}

type GenerateInvoiceRequest struct {
	OrderDetails struct {
		InvId           int     `json:"inv_id"`
		TableID         int     `json:"table_id"`
		Discount        float64 `json:"disc_val"`
		DiscType        float64 `json:"disc_type"`
		DiscCodeID      float64 `json:"disc_code_id"`
		InvNcv          int     `json:"inv_ncv"`
		TotalRcptAmount float64 `json:"total_rcpt_amount"`
	} `json:"order_details"`
	CustDetails CustomerDetails     `json:"cust_details"`
	RcptData    []models.RcptDetail `json:"rcpt_data"`
}

func GenerateInvoice(invData GenerateInvoiceRequest, forcePrint bool, checkSettingPrint bool) (int, error) {
	db := database.DB

	table, err := models.GetTableByID(db, invData.OrderDetails.TableID)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch table %d: %w", invData.OrderDetails.TableID, err)
	}

	invId := table.InvId

	err = models.UpdateCustomerDetails(db, invId, invData.CustDetails.Name, invData.CustDetails.Mobile, invData.CustDetails.NumPersons, invData.CustDetails.GstNo)
	if err != nil {
		log.Println("Failed to update customer details: ", err)
		return 0, fmt.Errorf("could not update customer details for table %d and inv %d: %v", table.Id, invId, err)
	}

	err = models.UpdateInvoiceDiscounts(db, invId, int(invData.OrderDetails.DiscType), invData.OrderDetails.Discount, int(invData.OrderDetails.DiscCodeID), invData.OrderDetails.InvNcv)
	if err != nil {
		log.Println("Failed to update invoice discount: ", err)
		return 0, fmt.Errorf("could not update invoice discount for table %d: %v", invId, err)
	}

	if invData.OrderDetails.InvNcv != 0 {
		err = models.UpdateInvoiceNcv(db, invId, invData.OrderDetails.InvNcv)
		if err != nil {
			log.Println("Failed to update inv number ", err)
			return 0, fmt.Errorf("could not invoice Num for invoice %d: %v", invId, err)
		}
	}

	err = models.CalculateInvoice(db, table.Id)
	if err != nil {
		log.Println("Failed to calculate invoice: ", err)
		return 0, fmt.Errorf("could not calculate invoice for table %d: %v", table.Id, err)
	}

	receivedAmt := invData.OrderDetails.TotalRcptAmount

	RcptjsonData, err := json.Marshal(invData.RcptData)
	if err != nil {
		log.Println("Error marshalling data:", err)
		return 0, fmt.Errorf("Error marshalling data: %d: %v", invId, err)
	}

	models.UpdateInvoiceRcptChannel(db, invId, string(RcptjsonData), invData.OrderDetails.TotalRcptAmount)
	err = models.UpdateInvoiceFlag(db, invId)
	if err != nil {
		log.Println("Failed to update inv flag ", err)
		return 0, fmt.Errorf("could not calculate invoice for table %d: %v", table.Id, err)
	}
	err = models.UpdateInvoiceNum(db, invId)
	if err != nil {
		log.Println("Failed to update inv number ", err)
		return 0, fmt.Errorf("could not invoice Num for invoice %d: %v", invId, err)
	}

	inv, err := models.GetInvoiceByID(db, invId)
	if err != nil {
		log.Println(err)
		return 0, fmt.Errorf("could not get invoice of %d: %v", invId, err)
	}

	err = print_pdf.PrintInvoice(database.DB, invId, forcePrint, checkSettingPrint)
	if err != nil {
		fmt.Println("print Invoice Time Error: ", err)
	}

	if !config.Hasnet {
		log.Println("Hasnet False GererateInvoice time:", config.Hasnet)
		services.CheckOnlineStatus()
	}

	if config.Hasnet && config.AppModeStatus == 0 && inv.PymtStatus != 0 {
		kots, _ := models.GetKotsByInvId(db, invId, false)
		invJson, err := models.CreateInvoiceJSON(inv, kots)
		if err != nil {
			log.Println(err)
		}

		err = api.SendInvoice(db, invJson, invId)
		if err != nil {
			log.Println("Error in sending the invoice GenerateInvoice time: ", err)
		}
	} else {
		log.Println("Ofline Hasnet: ", config.Hasnet, " | config.AppModeStatus:", config.AppModeStatus)
	}

	if receivedAmt >= inv.InvTotalAmt.Float64 {
		err = models.UpdateTableStatus(db, table.Id, 1)
		if err != nil {
			return 0, fmt.Errorf("could not update Free table status for table %d: %v", table.Id, err)
		}
	} else if receivedAmt < inv.InvTotalAmt.Float64 {
		err = models.UpdateTableStatus(db, table.Id, 5)
		if err != nil {
			return 0, fmt.Errorf("could not update Pending Collection table status for table %d: %v", table.Id, err)
		}
	}

	return invId, nil
}

func UpdateInvoiceRcpt(db *sql.DB, invId int, rcptData []models.RcptDetail) error {
	var receivedAmt float64 = 0.0

	for _, rcpt := range rcptData {
		receivedAmt += rcpt.Amt
	}

	RcptjsonData, err := json.Marshal(rcptData)
	if err != nil {
		return fmt.Errorf("failed to marshal receipt data: %w", err)
	}

	err = models.UpdateInvoiceRcptChannel(db, invId, string(RcptjsonData), receivedAmt)
	if err != nil {
		return fmt.Errorf("failed to update invoice receipt channel for invoice %d: %w", invId, err)
	}

	inv, err := models.GetInvoiceByID(db, invId)
	if err != nil {
		log.Println(err)
		return fmt.Errorf("could not get invoice of %d: %v", invId, err)
	}

	err = models.UpdateInvoiceFlag(db, invId)
	if err != nil {
		return fmt.Errorf("failed to update invoice flag for invoice %d: %w", invId, err)
	}

	fmt.Println("receivedAmt: ", receivedAmt, " inv.InvTotalAmt.Float64: ", inv.InvTotalAmt.Float64)
	if inv.InvStatus == 9 {
		//if receivedAmt >= inv.InvTotalAmt.Float64 {

		if err := SyncInvoice(database.DB, invId); err != nil {
			return fmt.Errorf("failed to sync invoice %d: %w", invId, err)
		} else {
			err = models.UpdateTableStatusByInvId(db, invId, 1)
			if err != nil {
				return fmt.Errorf("failed to update tab_status UpdateInvoiceRcpt time : %v", err)
			}
		}
		//}
	}
	return nil
}

func MoveTable(db *sql.DB, srcTableId int, desTableId int, invId int) error {
	// Begin a transaction for the entire table move operation.
	tx, err := db.Begin()
	if err != nil {
		log.Printf("Error starting transaction for moving table: %v", err)
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	// Defer a rollback. If the transaction is successfully committed, this will do nothing.
	// If any error occurs, this will ensure the database is returned to its previous state.
	defer tx.Rollback()

	if invId == 0 {
		srcTableId, err := models.GetTableByID(tx, srcTableId)
		if err != nil {
			log.Printf("Error fetching Table from source table id %d: %v", srcTableId, err)
			return fmt.Errorf("failed to Table from source table id %d: %w", srcTableId, err)
		}
		invId = srcTableId.InvId
	}

	// Retrieve all KOTs associated with the source invoice.
	kots, err := models.GetTableKotsByInvId(tx, invId)
	if err != nil {
		log.Printf("Error fetching KOTs from source invoice %d: %v", invId, err)
		return fmt.Errorf("failed to fetch KOTs for invoice %d: %w", invId, err)
	}

	if len(kots) == 0 {
		log.Printf("No KOTs to move for invoice %d. Marking source table as free.", invId)
		// If there are no KOTs, just free the source table.
		if err := models.UpdateTableStatus(tx, srcTableId, 1); err != nil {
			log.Printf("Error could not make source table %d free: %v", srcTableId, err)
			return fmt.Errorf("could not make source table %d free: %w", srcTableId, err)
		}
		// Commit the transaction and return.
		return tx.Commit()
	}

	log.Printf("Found %d KOTs to move from table %d to table %d", len(kots), srcTableId, desTableId)

	if err := models.MoveKotTableNew(tx, invId, kots, srcTableId, desTableId); err != nil {
		log.Printf("Error moving KOTs from table %d to %d: %v", srcTableId, desTableId, err)
		return fmt.Errorf("could not move KOTs from table %d to %d: %w", srcTableId, desTableId, err)
	}

	// After all KOTs are moved, delete the now-empty source invoice.
	if err := models.DeleteInvoiceByID(tx, invId); err != nil {
		log.Printf("Error deleting empty source invoice %d: %v", invId, err)
		return fmt.Errorf("failed to delete empty source invoice %d: %w", invId, err)
	}

	// Mark the source table as free.
	if err := models.UpdateTableStatus(tx, srcTableId, 1); err != nil {
		log.Printf("Error could not make source table %d free: %v", srcTableId, err)
		return fmt.Errorf("could not make source table %d free: %w", srcTableId, err)
	}

	log.Printf("Successfully moved all KOTs from table %d to table %d for invoice %d", srcTableId, desTableId, invId)

	// Commit the transaction to finalize all changes.
	return tx.Commit()
}

type SubmitInvoiceRequest struct {
	OrderDetails struct {
		OrderID         int     `json:"order_id"`
		TableID         int     `json:"table_id"`
		Discount        float64 `json:"disc_val"`
		DiscType        float64 `json:"disc_type"`
		DiscCodeID      float64 `json:"disc_code_id"`
		InvNcv          int     `json:"inv_ncv"`
		TotalRcptAmount float64 `json:"total_rcpt_amount"`
		PreOrderId      string  `json:"pre_order_id"`
	} `json:"order_details"`
	CustDetails CustomerDetails     `json:"cust_details"`
	KotItems    []models.OrderItem  `json:"kot"`
	RcptData    []models.RcptDetail `json:"rcpt_data"`
}

// SubmitKot orchestrates invoice creation, KOT insertion, and customer details update
func SubmitInvoice(db *sql.DB, req SubmitInvoiceRequest, forcePrint bool, checkSettingPrint bool) (int, error) {
	// 1. Fetch table metadata
	table, err := models.GetTableByID(db, req.OrderDetails.TableID)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch table: %w", err)
	}

	// 2. Create or update invoice
	if table.TabStatus != 1 {
		return 0, fmt.Errorf("table status is not free Error : %w", err)
	}

	DefaultPosTempl, err := models.GetDefaultInvoiceTemplate(db)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch Default Invoice Template: %w", err)
	}

	// No invoice yet: create a new one
	invId, instanceID, err := models.CreateInvoice(db, table, DefaultPosTempl, 0)
	if err != nil {
		return 0, fmt.Errorf("failed to create Invoice Time: %w", err)
	}
	// Compute fullKotNCV: first non-zero KotNCV if any
	var fullKotNCV int
	for index, it := range req.KotItems {
		if it.KotNcv > 0 {
			fullKotNCV = it.KotNcv
			req.KotItems[index].ItemDiscAmt = (it.ItemPrice * float64(it.ItemQty))
			req.KotItems[index].ItemDiscPct = 100
			req.KotItems[index].ItemDiscType = 9
			break
		}
	}

	// 4. Insert KOT record
	kotId, err := models.InsertTableKOT(db, req.KotItems, invId, instanceID, fullKotNCV, 0)
	if err != nil {
		return 0, fmt.Errorf("failed to insert KOT: %w", err)
	}
	// 5. Update customer details
	err = models.UpdateCustomerDetails(db, invId, req.CustDetails.Name, req.CustDetails.Mobile, req.CustDetails.NumPersons, req.CustDetails.GstNo)
	if err != nil {
		log.Println("Failed to update customer details: ", err)
		return 0, fmt.Errorf("could not update customer details for table %d: %v", table.Id, err)
	}

	err = models.UpdateInvoiceDiscounts(db, invId, int(req.OrderDetails.DiscType), req.OrderDetails.Discount, int(req.OrderDetails.DiscCodeID), req.OrderDetails.InvNcv)
	if err != nil {
		log.Println("Failed to update invoice discount: ", err)
		return 0, fmt.Errorf("could not update invoice discount for table %d: %v", invId, err)
	}

	if req.OrderDetails.InvNcv != 0 {
		err = models.UpdateInvoiceNcv(db, invId, req.OrderDetails.InvNcv)
		if err != nil {
			log.Println("Failed to update inv number ", err)
			return 0, fmt.Errorf("could not invoice Num for invoice %d: %v", invId, err)
		}
	}

	if req.OrderDetails.PreOrderId != "" {
		if err = models.UpdateInvoicePreOrderIds(db, invId, req.OrderDetails.PreOrderId); err != nil {
			return 0, fmt.Errorf("failed to update customer details: %w", err)
		}
	}

	//Print KOT
	err = print_pdf.PrintKOT(database.DB, kotId, forcePrint, !forcePrint)
	if err != nil {
		log.Println("print Kot Time Error: ", err)
	}

	err = models.CalculateInvoice(db, table.Id)
	if err != nil {
		log.Println("Failed to calculate invoice: ", err)
		return 0, fmt.Errorf("could not calculate invoice for table %d: %v", table.Id, err)
	}

	RcptjsonData, err := json.Marshal(req.RcptData)
	if err != nil {
		log.Println("Error marshalling data:", err)
	}

	models.UpdateInvoiceRcptChannel(db, invId, string(RcptjsonData), req.OrderDetails.TotalRcptAmount)

	err = models.UpdateInvoiceFlag(db, invId)
	if err != nil {
		log.Println("Failed to update inv flag ", err)
		return 0, fmt.Errorf("could not calculate invoice for table %d: %v", table.Id, err)
	}
	err = models.UpdateInvoiceNum(db, invId)
	if err != nil {
		log.Println("Failed to update inv number ", err)
		return 0, fmt.Errorf("could not invoice Num for invoice %d: %v", invId, err)
	}

	inv, err := models.GetInvoiceByID(db, invId)
	if err != nil {
		log.Println(err)
		return 0, fmt.Errorf("could not get invoice of %d: %v", invId, err)
	}

	err = print_pdf.PrintInvoice(database.DB, invId, forcePrint, checkSettingPrint)
	if err != nil {
		log.Println("print Invoice Time Error: ", err)
	}

	if !config.Hasnet {
		log.Println("Hasnet False:", config.Hasnet)
		services.CheckOnlineStatus()
	}

	if config.Hasnet && config.AppModeStatus == 0 {
		kots, err := models.GetKotsByInvId(db, invId, false)
		if err != nil {
			log.Println("Error Fetch Kots GetKotsByInvId Time: ", err)
		}

		invJson, err := models.CreateInvoiceJSON(inv, kots)
		if err != nil {
			log.Println("Error Created Invoice Json Time: ", err)
		}
		err = api.SendInvoice(db, invJson, invId)
		if err != nil {
			log.Println("Error in sending the invoice SuubmitInvoice time: ", err)
		}
	} else {
		log.Println("Ofline Hasnet: ", config.Hasnet, " | config.AppModeStatus:", config.AppModeStatus)
	}

	err = models.UpdateTableStatus(db, table.Id, 1)
	if err != nil {
		return 0, fmt.Errorf("could not update table status for table %d: %v", table.Id, err)
	}

	return invId, nil
}

func FreeTableNUploadInv(db *sql.DB, tableId int) error {
	if config.Hasnet && config.AppModeStatus == 0 {
		table, err := models.GetTableByID(db, tableId)
		if err != nil {
			return fmt.Errorf("failed to fetch table %d: %w", tableId, err)
		}
		invId := table.InvId

		// Sync invoice
		if err := SyncInvoice(db, invId); err != nil {
			return fmt.Errorf("failed to sync invoice %d: %w", invId, err)
		}
	}

	err := models.UpdateTableStatus(db, tableId, 1)
	if err != nil {
		return fmt.Errorf("could not update Free table status for table %d: %v", tableId, err)
	}

	return nil
}

func SyncInvoice(db *sql.DB, invId int) error {
	if config.Hasnet && config.AppModeStatus == 0 {
		inv, err := models.GetInvoiceByID(db, invId)
		if err != nil {
			log.Println("Fetch Invoicce GetInvoiceByID time: ", err)
			return fmt.Errorf("could not get invoice of %d: %v", invId, err)
		}
		kots, _ := models.GetKotsByInvId(db, invId, false)
		invJson, err := models.CreateInvoiceJSON(inv, kots)
		if err != nil {
			log.Println("Error Create Invoice JSON Time in SyncInvoice: ", err)
			return fmt.Errorf("error in create the json invoice of %d: %v", invId, err)
		}
		err = api.SendInvoice(db, invJson, invId)
		if err != nil {
			log.Println("Error in sending the invoice SyncInvoice time: ", err)
			return fmt.Errorf("error in sending the invoice of %d: %v", invId, err)
		}
	}
	return nil
}

// SubmitKot orchestrates invoice update, KOT insertion, and customer details update
func UpdateInvoice(db *sql.DB, req SubmitInvoiceRequest, forcePrint bool, checkSettingPrint bool) (int, error) {

	// No invoice yet: create a new one
	invId := req.OrderDetails.OrderID

	var newKotItems []models.OrderItem
	var existingKotItems []models.OrderItem

	for _, item := range req.KotItems {
		if item.Id == 0 {
			newKotItems = append(newKotItems, item)
		} else {
			existingKotItems = append(existingKotItems, item)
		}
	}

	if len(existingKotItems) > 0 {
		err := UpdateOrderItems(db, invId, existingKotItems, 0)
		if err != nil {
			log.Printf("ERROR: Failed to updated Order for invId %d : %v", invId, err)
			return 0, fmt.Errorf("failed to updated KOT: %w", err)
		}
	}

	if len(newKotItems) > 0 {
		instanceID, err := models.UpdateInvoiceLastInstance(db, invId)
		if err != nil {
			//log.Printf("WARNING: Failed to update invoice last instance for invId %d: %v", invId, err)
		} else {
			_, err := models.InsertTableKOT(db, newKotItems, invId, instanceID, 0, 0)
			if err != nil {
				log.Printf("ERROR: Failed to insert KOT for invId %d, instanceID %d: %v", invId, instanceID, err)
				return 0, fmt.Errorf("failed to insert KOT: %w", err)
			}
			//log.Printf("INFO: Successfully inserted KOT with ID %d for invId %d.", kotId, invId)
		}

	} else {
		//log.Printf("INFO: No new KOT items found with Id == 0 for invId %d.", invId)
	}

	// Update customer details
	err := models.UpdateCustomerDetails(db, invId, req.CustDetails.Name, req.CustDetails.Mobile, req.CustDetails.NumPersons, req.CustDetails.GstNo)
	if err != nil {
		log.Println("Failed to update customer details: ", err)
		return 0, fmt.Errorf("could not update customer details for Invoice  %d: %v", invId, err)
	}

	err = models.UpdateInvoiceDiscounts(db, invId, int(req.OrderDetails.DiscType), req.OrderDetails.Discount, int(req.OrderDetails.DiscCodeID), req.OrderDetails.InvNcv)
	if err != nil {
		log.Println("Failed to update invoice discount: ", err)
		return 0, fmt.Errorf("could not update invoice discount for table %d: %v", invId, err)
	}

	if req.OrderDetails.InvNcv != 0 {
		err = models.UpdateInvoiceNcv(db, invId, req.OrderDetails.InvNcv)
		if err != nil {
			log.Println("Failed to update inv number ", err)
			return 0, fmt.Errorf("could not invoice Num for invoice %d: %v", invId, err)
		}
	}

	err = models.CalculateInvoiceByInvId(db, invId)
	if err != nil {
		log.Println("Failed to calculate invoice: ", err)
		return 0, fmt.Errorf("could not calculate invoice by invoice Id %d: %v", invId, err)
	}

	RcptjsonData, err := json.Marshal(req.RcptData)
	if err != nil {
		log.Println("Error marshalling data:", err)
		return 0, fmt.Errorf("Error marshalling RcptjsonData : %d: %v", invId, err)
	}

	models.UpdateInvoiceRcptChannel(db, invId, string(RcptjsonData), req.OrderDetails.TotalRcptAmount)

	err = models.UpdateInvoiceFlag(db, invId)
	if err != nil {
		log.Println("Failed to update inv flag ", err)
		return 0, fmt.Errorf("could not calculate invoice by invoice id %d: %v", invId, err)
	}
	err = models.UpdateInvoiceNum(db, invId)
	if err != nil {
		log.Println("Failed to update inv number ", err)
		return 0, fmt.Errorf("could not invoice Num for invoice %d: %v", invId, err)
	}

	err = print_pdf.PrintInvoice(database.DB, invId, forcePrint, checkSettingPrint)
	if err != nil {
		log.Println("print Invoice Time Error in UpdateInvoice: ", err)
	}

	/* if !config.Hasnet {
		services.CheckOnlineStatus()
	}

	if config.Hasnet && config.AppModeStatus == 0 {
		kots, _ := models.GetKotsByInvId(db, invId, false)
		//fmt.Println("Kots are: ", kots)

		inv, err := models.GetInvoiceByID(db, invId)
		if err != nil {
			log.Println(err)
			return 0, fmt.Errorf("could not get invoice of %d: %v", invId, err)
		}

		invJson, err := models.CreateInvoiceJSON(inv, kots)
		//fmt.Println(invJson)
		if err != nil {
			log.Println(err)
		}
		err = api.SendInvoice(db, invJson, invId)
		if err != nil {
			log.Println("Error in sending the invoice: ", err)
		}
	} */

	err = models.UpdateTableStatusByInvId(db, invId, 1)
	if err != nil {
		return 0, fmt.Errorf("could not update table status for invoice %d: %v", invId, err)
	}

	return invId, nil
}

func UpdateOrderItems(db *sql.DB, invId int, kotItems []models.OrderItem, userId int) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	user := models.User{}
	if userId == 0 {
		user, err = models.GetUserInfo(tx)
		if err != nil {
			log.Println("Failed to get user info")
			return err
		}
	} else {
		user, err = models.GetUserShortNameById(tx, userId)
		if err != nil {
			return fmt.Errorf("failed to get user short name: %w", err)
		}
	}

	oldItems, err := models.GetOrderItemsByInvId(tx, invId)
	if err != nil {
		return err
	}

	updatedItems, isEdited := compareAndUpdateItems(oldItems, kotItems)

	if isEdited {
		kotIDsToMarkEdited := make(map[int]struct{})
		var kotIDsForQuery []interface{}
		for _, item := range updatedItems {
			if item.Id == 0 {
				log.Println("WARNING: Found New Item for Update Invoice Time...")
				continue
			} else {
				log.Println("item :===> ", item)
				// Update existing items that have changed, including soft deletions
				updateQuery := `
					UPDATE order_items
					SET item_disc_amt = ?, item_disc_pct = ?, item_disc_type = ?,
						item_qty = ?, item_price = ?, sp_inst = ?, kot_ncv = ?, is_edited = ?,
						soft_delete = ?, soft_delete_at = ?, soft_delete_by = ?,
						updated_at = ?, updated_by = ?
					WHERE id = ?`

				updatedAt := time.Now().Format("2006-01-02 15:04:05")
				var softDeleteAt, softDeleteBy interface{}
				if item.SoftDelete == 1 {
					softDeleteAt = updatedAt
					softDeleteBy = user.UserId
				} else {
					// Set to NULL if not soft-deleted
					softDeleteAt = nil
					softDeleteBy = nil
				}

				_, err := tx.Exec(updateQuery,
					item.ItemDiscAmt, item.ItemDiscPct, item.ItemDiscType, item.ItemQty, item.ItemPrice, item.SpInst, item.KotNcv, item.IsEdited, item.SoftDelete, softDeleteAt, softDeleteBy, updatedAt, user.UserId, item.Id,
				)
				if err != nil {
					log.Printf("ERROR: Failed to update order item ID %d (invId: %d): %v", item.Id, invId, err)
					return fmt.Errorf("failed to update order item ID %d: %w", item.Id, err)
				}
				kotIDsToMarkEdited[item.KotId] = struct{}{}

			}
		}

		for id := range kotIDsToMarkEdited {
			kotIDsForQuery = append(kotIDsForQuery, id)
		}

		if len(kotIDsForQuery) > 0 {
			// Construct dynamic placeholders for the IN clause
			placeholders := make([]string, len(kotIDsForQuery))
			for i := range placeholders {
				placeholders[i] = "?"
			}
			inClause := strings.Join(placeholders, ", ")

			// Update the main KOT record if any changes were made
			updateKotQuery := fmt.Sprintf(`UPDATE table_kot SET is_edited = 1, edited_by = ?, updated_at = ? WHERE id IN (%s)`, inClause)
			updateKotArgs := []interface{}{
				user.UserId,
				time.Now().Format("2006-01-02 15:04:05"),
			}
			updateKotArgs = append(updateKotArgs, kotIDsForQuery...)

			_, err = tx.Exec(updateKotQuery, updateKotArgs...)
			if err != nil {
				log.Printf("ERROR: Failed to update table_kot for KOT IDs %v (invId: %d): %v", kotIDsForQuery, invId, err)
				return fmt.Errorf("failed to update table_kot: %w", err)
			}
			if err != nil {
				log.Printf("ERROR: Failed to update table_kot for KOT IDs %v  %v (invId: %d): %v", kotIDsForQuery, updateKotQuery, invId, err)
				return fmt.Errorf("failed to update table_kot: %w", err)
			}
			//log.Printf("INFO: Marked KOT IDs %v as edited (invId: %d).", kotIDsForQuery, invId)
		}
	} else {
		//log.Printf("INFO: No significant changes detected in order items for invId %d. Skipping database updates.", invId)
	}

	// Commit the transaction
	if err := tx.Commit(); err != nil {
		log.Printf("ERROR: Failed to commit transaction for order item update (invId: %d): %v", invId, err)
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
