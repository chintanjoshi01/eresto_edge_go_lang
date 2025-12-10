package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"eresto_pos/backend/utils"
)

func FetchRecordsFromTableKOT(db *sql.DB, tableID int, table Table) ([]map[string]interface{}, error) {

	query := `SELECT * FROM table_kot WHERE inv_id = ?`
	rows, err := db.Query(query, table.InvId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var records []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		record := make(map[string]interface{})
		for i, col := range columns {
			var v interface{}
			val := values[i]
			b, ok := val.([]byte)
			if ok {
				v = string(b)
			} else {
				v = val
			}
			record[col] = v
		}

		records = append(records, record)
	}

	return records, nil
}

func ConvertRecordsToOrder(records []map[string]interface{}, table Table) map[string]interface{} {
	var kotInstances []map[string]interface{}

	for _, record := range records {
		var items []map[string]interface{}
		err := json.Unmarshal([]byte(record["item"].(string)), &items)
		if err != nil {
			log.Printf("Error unmarshalling item JSON: %v", err)
			continue
		}
		for _, item := range items {
			item["is_edited"] = record["is_edited"]
			item["item_amt"] = fmt.Sprintf("%0.1f", (item["item_price"]).(float64)*item["item_qty"].(float64))
			item["kitchen_cat_id"] = 0
			item["order_date"] = record["order_date"]
			item["short_name"] = record["short_name"]
			/* item["soft_delete"] = item["soft_delete"]
			item["soft_delete_at"] = item["soft_delete_at"]
			item["soft_delete_by"] = item["soft_delete_by"] */

			item["qty"] = item["item_qty"]
		}
		// item := map[string]interface{}{
		// 	"id":             0,
		// 	"is_edited":      0,
		// 	"item_amt":       fmt.Sprintf("%.1f", record["item_price"].(float64)*float64(record["item_qty"].(int))),
		// 	"item_id":        record["item_id"],
		// 	"item_name":      record["item_name"],
		// 	"kitchen_cat_id": 0,
		// 	"kot_ncv":        recoritem_named["kot_ncv"],
		// 	"order_date":     record["order_date"],
		// 	"price":          record["item_price"],
		// 	"qty":            record["item_qty"],
		// 	"short_name":     record["short_name"],
		// 	"soft_delete":    record["soft_delete"],
		// 	"sp_inst":        record["sp_inst"],
		// }

		kotInstance := map[string]interface{}{
			"instance":        record["order_instance"], // Placeholder, adjust as needed
			"item":            items,
			"kitchenName":     "",
			"kot_instance_id": record["kot_instance_id"],
			"kot_order_date":  record["order_date"],
			"orderId":         record["inv_id"],
			"short_name":      record["short_name"],
			"soft_delete":     record["soft_delete"],
		}

		kotInstances = append(kotInstances, kotInstance)
	}

	order := map[string]interface{}{
		"kot_instance": kotInstances,
		"tab_status":   table.TabStatus, // Placeholder
		"table_id":     table.Id,        // Placeholder
		"table_name":   table.TabLabel,  // Placeholder
		"table_type":   table.TabType,   // Placeholder
	}

	// orderDetails := map[string]interface{}{
	// 	"order": order,
	// }

	return map[string]interface{}{
		"order": order,
	}
}

// ConvertInvoiceDetailsToJSON converts invoice details to a JSON-friendly format
func ConvertInvoiceDetailsToJSON(invoice InvoiceMaster) ([]map[string]interface{}, error) {
	var result []map[string]interface{}

	invoiceData := map[string]interface{}{
		"id":                  invoice.Id,
		"inv_flag":            invoice.InvFlag,
		"inv_tmpl_id":         invoice.InvTmplId,
		"invoicing":           invoice.Invoicing,
		"inv_sr_no":           invoice.InvSrNo.Int64,
		"inv_id":              invoice.InvId,
		"inv_no":              invoice.InvNo.String,
		"oms_date":            invoice.OmsDate.String,
		"oms_date_id":         invoice.OmsDateId.Int64,
		"last_instance":       invoice.LastInstance,
		"table_id":            invoice.TableId,
		"tab_label":           invoice.TabLabel,
		"inv_date":            invoice.InvDate,
		"user_id":             invoice.UserId,
		"cust_name":           invoice.CustName.String,
		"cust_add":            invoice.CustAdd.String,
		"cust_mobile":         invoice.CustMobile.String,
		"no_of_ppl":           invoice.NoOfPpl,
		"cust_gst_no":         invoice.CustGstNo.String,
		"inv_ncv":             invoice.InvNcv,
		"inv_disc_code_id":    invoice.InvDiscCodeId.Int64,
		"inv_disc_type":       invoice.InvDiscType.Int64,
		"discount_percentage": invoice.DiscountPercentage.Float64,
		"inv_disc":            invoice.InvDisc.Float64,
		"inv_amt_bf_tax":      invoice.InvAmtBfTax.Float64,
		"inv_tax":             invoice.InvTax.String,
		"inv_tax_amt":         invoice.InvTaxAmt.Float64,
		"item_total_amt":      invoice.ItemTotalAmt.Float64,
		"inv_total_amt":       invoice.InvTotalAmt.Float64,
		"round_off":           invoice.RoundOff.Float64,
		"inv_status":          invoice.InvStatus,
		"pymt_status":         invoice.PymtStatus,
		"updated":             invoice.Updated,
		"inv_type":            invoice.InvType,
		"receipt":             invoice.Receipt.String,
		"rcpt_amt":            invoice.RcptAmt.Float64,
		"cust_cat_id":         invoice.CustCatId.Int64,
		"order_closed":        invoice.OrderClosed,
		"order_closed_by":     invoice.OrderClosedBy.Int64,
		"inv_by_id":           invoice.InvById,
		"pymt_rcvd_by_id":     invoice.PymtRcvdById.Int64,
		"short_name":          invoice.ShortName,
		"inv_by":              invoice.InvBy,
		"pymt_rcvd_by":        invoice.PymtRcvdBy.String,
		"created_by":          invoice.CreatedBy,
		"updated_by":          invoice.UpdatedBy.Int64,
		"updated_at":          invoice.UpdatedAt.String,
		"created_at":          invoice.CreatedAt,
	}

	result = append(result, invoiceData)
	return result, nil
}
func ConvertKotDetailsToOrder(kotDetails []TableKot, table Table) map[string]interface{} {
	var kotInstances []map[string]interface{}

	// Loop through each KOT record
	for _, kot := range kotDetails {

		// This will hold the transformed item maps for the current KOT
		var transformedItems []map[string]interface{}

		// Loop directly over the items, which are already structured in record.Item
		for _, item := range kot.Item {

			if !item.CreatedAt.Valid {
				log.Printf("NULL created_at timestamp")
			}

			location, err := time.LoadLocation("Asia/Kolkata")
			if err != nil {
				log.Printf("FATAL: Could not load server timezone: %v", err)
			}

			// STEP 2: Convert the database string into a correct time.Time object.
			createdAt, err := time.ParseInLocation("2006-01-02T15:04:05Z", item.CreatedAt.String, location)
			if err != nil {
				log.Printf("Error parsing time for item: %v", err)
			}
			// Create a new map for each item to build the desired JSON object
			itemMap := map[string]interface{}{
				// Fields from the OrderItem struct
				"id":             item.Id,
				"kot_id":         item.KotId,
				"item_disc_amt":  item.ItemDiscAmt,
				"item_disc_pct":  item.ItemDiscPct,
				"item_disc_type": item.ItemDiscType,
				"item_id":        item.ItemId,
				"item_name":      item.ItemName,
				"item_price":     item.ItemPrice,
				"kot_ncv":        item.KotNcv,
				"sp_inst":        item.SpInst,
				"soft_delete":    item.SoftDelete,
				"soft_delete_at": item.SoftDeleteAt,
				"soft_delete_by": item.SoftDeleteBy,
				"qty":            item.ItemQty,
				"item_amt":       fmt.Sprintf("%.1f", item.ItemPrice*float64(item.ItemQty)),
				"is_edited":      item.IsEdited,
				"order_date":     createdAt.Format("2006-01-02 15:04:05"),
				"short_name":     kot.ShortName,
				"kitchen_cat_id": item.KitCat,
				"isd":            item.IsDelivered,
				"dtd":            utils.NullToInt64(item.DeliveredAt),
				"dlvr_by":        utils.NullToInt64(item.DeliveredBy),
				"created_at":     createdAt.Format("2006-01-02 15:04:05"),
			}
			transformedItems = append(transformedItems, itemMap)
		}

		kotInstance := map[string]interface{}{
			// Correctly access struct fields using the dot (.) operator
			"instance":        kot.OrderInstance,
			"item":            transformedItems, // Use the newly created list of item maps
			"kitchenName":     "",
			"kot_id":          kot.Id,
			"kot_instance_id": kot.KotInstanceId,
			"kot_order_date":  kot.OrderDate,
			"orderId":         kot.InvId,
			"short_name":      kot.ShortName,
			"soft_delete":     utils.NullToInt64(kot.SoftDelete),
		}

		kotInstances = append(kotInstances, kotInstance)
	}

	order := map[string]interface{}{
		"kot_instance": kotInstances,
		"tab_status":   table.TabStatus,
		"table_id":     table.Id,
		"table_name":   table.TabLabel,
		"table_type":   table.TabType,
	}

	return map[string]interface{}{
		"order": order,
	}
}
func DisconnectCaptain(db *sql.DB, disconnectUserId int) error {
	_, err := db.Exec("DELETE FROM captain_master WHERE user_id = ?", disconnectUserId)
	if err != nil {
		return fmt.Errorf("failed to delete session from captain_master: %v", err)
	}
	return nil
}

func GetCaptainDetails(db *sql.DB, disconnectUserId int) error {
	_, err := db.Exec("SELECT id FROM captain_master WHERE user_id = ?", disconnectUserId)
	if err != nil {
		return fmt.Errorf("failed to delete session from captain_master: %v", err)
	}
	return nil
}
