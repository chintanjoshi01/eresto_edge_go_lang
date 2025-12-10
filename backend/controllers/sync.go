package controllers

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"eresto_pos/backend/api"
	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
)

// SyncInvoices finds all local invoices marked inv_flag=9 & inv_status=9
// and synchronizes them with the server in a single batch.
func SyncInvoices(db *sql.DB) (string, error) {
	// 1. Load invoices to sync
	type invRec struct{ ID, TableID int }
	var recs []invRec
	rows, err := db.Query("SELECT id, table_id FROM invoice_master WHERE inv_flag=9 AND inv_status=9 AND pymt_status = 1")
	if err != nil {
		return "", fmt.Errorf("query invoices: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var r invRec
		if err := rows.Scan(&r.ID, &r.TableID); err != nil {
			return "", fmt.Errorf("scan invoice: %w", err)
		}
		recs = append(recs, r)
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("rows error: %w", err)
	}

	// 3. Count ROC matching same filter
	var roc int
	if err := db.QueryRow("SELECT COUNT(*) FROM invoice_master WHERE inv_flag=9 AND inv_status=9").Scan(&roc); err != nil {
		return "", fmt.Errorf("count roc: %w", err)
	}

	if len(recs) == 0 {
		config.LatestLisn = config.LatestLisn + float64(roc)
		log.Println("Nothing Syncing", len(recs), "LatestLisn:", config.LatestLisn)
		// Nothing to sync
		return "", nil
	}

	// 2. Read POS ID
	var posID int
	if err := db.QueryRow("SELECT pos_id FROM user_info").Scan(&posID); err != nil {
		return "", fmt.Errorf("select pos_id: %w", err)
	}

	// 4. Build JSON payloads and ID list
	var jsons []string
	//var ids []int
	invoiceIDs := make(map[string]int)

	for _, r := range recs {
		invMaster, err := models.GetInvoiceByID(database.DB, r.ID)
		if err != nil {
			log.Printf("Error in GetInvoiceByID(%d): %v", r.ID, err)
			continue
		}
		kots, err := models.GetKotsByInvId(database.DB, r.ID, false)
		if err != nil {
			log.Printf("Error in GetKotsByInvId(%d): %v", r.ID, err)
			continue
		}
		j, err := models.CreateInvoiceJSON(invMaster, kots)
		if err != nil {
			log.Printf("Error in CreateInvoiceJSON(%d): %v", r.ID, err)
			continue
		}
		jsons = append(jsons, j)
		invoiceIDs[invMaster.InvNo.String] = r.ID // Store by invoice number
	}

	config.LatestLisn = config.LatestLisn + float64(roc)
	//log.Println("Syncing", len(jsons), "invoices with ROC", roc, "to POS ID", posID, "LatestLisn:", config.LatestLisn)

	if len(jsons) == 0 {
		return "DEBUG: There are no invoices to sync.", nil
	}

	// 5. Send batch and clean up
	return sendInvoices(db, jsons, invoiceIDs, fmt.Sprint(posID), roc)
}

// sendInvoices posts the JSON array, deletes synced invoices, updates tables,
// and logs any individual failures without aborting the whole run.
func sendInvoices(db *sql.DB, jsons []string, invoiceIDs map[string]int, pid string, roc int) (string, error) {
	// Build payload
	payload := api.InvoiceRequest{
		PID: pid,
		ROC: roc,
		Inv: "[" + strings.Join(jsons, ",") + "]",
	}

	// Call server
	var resp api.Response
	if err := api.SyncInvoice(payload, &resp); err != nil {
		return "", fmt.Errorf("sync request failed: %w", err)
	}
	if resp.Status == 0 {
		return "", fmt.Errorf("api error: %s", resp.Message)
	}
	if len(resp.Data) == 0 {
		return "", fmt.Errorf("empty response data")
	}

	// Transactional cleanup
	tx, err := db.Begin()
	if err != nil {
		return "", fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Partition successes and failures
	failures := make(map[string]string)
	for _, r := range resp.Data {
		invNoStr := r.InvNo
		if r.Sync {
			localInvId := invoiceIDs[invNoStr]
			onlineInvId := r.InvId
			if onlineInvId != 0 {
				err := models.PendingCollectionOnlineOrderByInvId(db, localInvId, onlineInvId, true)
				if err != nil {
					log.Printf("failed Pendign Collection Table Status online Order time : %v", err)
					return "", fmt.Errorf("failed Pendign Collection Table Status online Order time : %v", err)
				}
			}

			err := models.DeleteInvoice(database.DB, localInvId)
			if err != nil {
				log.Printf("Error deleting invoice %d: %v", localInvId, err)
			}
			//log.Printf("Deleted %d invoice", invNoStr)
		} else {
			failures[invNoStr] = r.Error
		}
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit tx: %w", err)
	}

	// Invoices failures
	if len(failures) > 0 {
		var failedInvoices []string // Use a slice to collect invoice numbers
		for invNo, msg := range failures {
			log.Printf("Invoice %s failed: %s", invNo, msg)
			failedInvoices = append(failedInvoices, invNo+" - "+msg)
		}

		// Join the invoice numbers with ", " and remove trailing comma if any
		invoicesStr := strings.Join(failedInvoices, ", ")

		// Corrected message
		return "", fmt.Errorf("successfully synced invoices, but some error in some invoices: \n %s", invoicesStr)
	}

	return "SuccessFully synced invoices", nil
}
