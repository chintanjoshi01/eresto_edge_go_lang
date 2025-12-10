package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/helpers"
)

// InvoiceMaster represents the structure of your invoice master data.
// It includes various field types, including sql.Null* for database nullable fields.
type InvoiceMaster struct {
	Id                 int             `db:"id" json:"id"`
	InvFlag            int             `db:"inv_flag" json:"inv_flag"`
	InvTmplId          int             `db:"inv_tmpl_id" json:"inv_tmpl_id"`
	Invoicing          int             `db:"invoicing" json:"invoicing"`
	InvSrNo            sql.NullInt64   `db:"inv_sr_no" json:"inv_sr_no"`
	InvId              int             `db:"inv_id" json:"inv_id"`
	InvNo              sql.NullString  `db:"inv_no" json:"inv_no"`
	OmsDate            sql.NullString  `db:"oms_date" json:"oms_date"`
	OmsDateId          sql.NullInt64   `db:"oms_date_id" json:"oms_date_id"`
	LastInstance       string          `db:"last_instance" json:"last_instance"`
	TableId            int             `db:"table_id" json:"table_id"`
	TabLabel           string          `db:"tab_label" json:"tab_label"`
	InvDate            string          `db:"inv_date" json:"inv_date"`
	UserId             int             `db:"user_id" json:"user_id"`
	CustName           sql.NullString  `db:"cust_name" json:"cust_name"`
	CustAdd            sql.NullString  `db:"cust_add" json:"cust_add"`
	CustMobile         sql.NullString  `db:"cust_mobile" json:"cust_mobile"`
	NoOfPpl            int             `db:"no_of_ppl" json:"no_of_ppl"`
	CustGstNo          sql.NullString  `db:"cust_gst_no" json:"cust_gst_no"`
	InvNcv             int             `db:"inv_ncv" json:"inv_ncv"`
	InvDiscCodeId      sql.NullInt64   `db:"inv_disc_code_id" json:"inv_disc_code_id"`
	InvDiscType        sql.NullInt64   `db:"inv_disc_type" json:"inv_disc_type"`
	DiscountPercentage sql.NullFloat64 `db:"discount_percentage" json:"discount_percentage"`
	InvDisc            sql.NullFloat64 `db:"inv_disc" json:"inv_disc"`
	InvAmtBfTax        sql.NullFloat64 `db:"inv_amt_bf_tax" json:"inv_amt_bf_tax"`
	InvTax             sql.NullString  `db:"inv_tax" json:"inv_tax"`
	InvTaxAmt          sql.NullFloat64 `db:"inv_tax_amt" json:"inv_tax_amt"`
	ItemTotalAmt       sql.NullFloat64 `db:"item_total_amt" json:"item_total_amt"`
	InvTotalAmt        sql.NullFloat64 `db:"inv_total_amt" json:"inv_total_amt"`
	RoundOff           sql.NullFloat64 `db:"round_off" json:"round_off"`
	InvStatus          int             `db:"inv_status" json:"inv_status"`
	PymtStatus         int             `db:"pymt_status" json:"pymt_status"`
	Updated            int             `db:"updated" json:"updated"`
	InvType            int             `db:"inv_type" json:"inv_type"`
	Receipt            sql.NullString  `db:"receipt" json:"receipt"`
	RcptAmt            sql.NullFloat64 `db:"rcpt_amt" json:"rcpt_amt"`
	CustCatId          sql.NullInt64   `db:"cust_cat_id" json:"cust_cat_id"`
	OrderClosed        int             `db:"order_closed" json:"order_closed"`
	OrderClosedBy      sql.NullInt64   `db:"order_closed_by" json:"order_closed_by"`
	InvById            int             `db:"inv_by_id" json:"inv_by_id"`
	PymtRcvdById       sql.NullInt64   `db:"pymt_rcvd_by_id" json:"pymt_rcvd_by_id"`
	ShortName          string          `db:"short_name" json:"short_name"`
	InvBy              string          `db:"inv_by" json:"inv_by"`
	PymtRcvdBy         sql.NullString  `db:"pymt_rcvd_by" json:"pymt_rcvd_by"`
	PreOrderId         sql.NullString  `db:"pre_order_id" json:"pre_order_id"`
	CreatedBy          int             `db:"created_by" json:"created_by"`
	UpdatedBy          sql.NullInt64   `db:"updated_by" json:"updated_by"`
	UpdatedAt          sql.NullString  `db:"updated_at" json:"updated_at"`
	CreatedAt          string          `db:"created_at" json:"created_at"`
	SoftDelete         int             `db:"soft_delete" json:"soft_delete"`
	SoftDeleteAt       sql.NullString  `db:"soft_delete_at" json:"soft_delete_at"`
	SoftDeleteBy       sql.NullInt64   `db:"soft_delete_by" json:"soft_delete_by"`
}

// MarshalJSON implements the json.Marshaler interface for InvoiceMaster.
func (im InvoiceMaster) MarshalJSON() ([]byte, error) {
	// Create an alias to avoid infinite recursion when marshaling the original struct's fields.
	type Alias InvoiceMaster

	return json.Marshal(&struct {
		InvSrNo            int     `json:"inv_sr_no"`
		InvNo              string  `json:"inv_no"`
		OmsDate            string  `json:"oms_date"`
		OmsDateId          int     `json:"oms_date_id"`
		CustName           string  `json:"cust_name"`
		CustAdd            string  `json:"cust_add"`
		CustMobile         string  `json:"cust_mobile"`
		CustGstNo          string  `json:"cust_gst_no"`
		InvDiscCodeId      int     `json:"inv_disc_code_id"`
		InvDiscType        int     `json:"inv_disc_type"`
		DiscountPercentage float64 `json:"discount_percentage"`
		InvDisc            float64 `json:"inv_disc"`
		InvAmtBfTax        float64 `json:"inv_amt_bf_tax"`
		InvTax             string  `json:"inv_tax"`
		InvTaxAmt          float64 `json:"inv_tax_amt"`
		ItemTotalAmt       float64 `json:"item_total_amt"`
		InvTotalAmt        float64 `json:"inv_total_amt"`
		RoundOff           float64 `json:"round_off"`
		Receipt            string  `json:"receipt"`
		RcptAmt            float64 `json:"rcpt_amt"`
		CustCatId          int     `json:"cust_cat_id"`
		OrderClosedBy      int     `json:"order_closed_by"`
		PymtRcvdById       int     `json:"pymt_rcvd_by_id"`
		PymtRcvdBy         string  `json:"pymt_rcvd_by"`
		UpdatedBy          int     `json:"updated_by"`
		UpdatedAt          string  `json:"updated_at"`
		SoftDeleteAt       string  `json:"soft_delete_at"`
		SoftDeleteBy       int     `json:"soft_delete_by"`
		*Alias                     // Embed the alias to inherit all other fields and their JSON tags
	}{
		InvSrNo:            int(im.InvSrNo.Int64),
		InvNo:              im.InvNo.String,
		OmsDate:            im.OmsDate.String,
		OmsDateId:          int(im.OmsDateId.Int64),
		CustName:           im.CustName.String,
		CustAdd:            im.CustAdd.String,
		CustMobile:         im.CustMobile.String,
		CustGstNo:          im.CustGstNo.String,
		InvDiscCodeId:      int(im.InvDiscCodeId.Int64),
		InvDiscType:        int(im.InvDiscType.Int64),
		DiscountPercentage: im.DiscountPercentage.Float64,
		InvDisc:            im.InvDisc.Float64,
		InvAmtBfTax:        im.InvAmtBfTax.Float64,
		InvTax:             im.InvTax.String,
		InvTaxAmt:          im.InvTaxAmt.Float64,
		ItemTotalAmt:       im.ItemTotalAmt.Float64,
		InvTotalAmt:        im.InvTotalAmt.Float64,
		RoundOff:           im.RoundOff.Float64,
		Receipt:            im.Receipt.String,
		RcptAmt:            im.RcptAmt.Float64,
		CustCatId:          int(im.CustCatId.Int64),
		OrderClosedBy:      int(im.OrderClosedBy.Int64),
		PymtRcvdById:       int(im.PymtRcvdById.Int64),
		PymtRcvdBy:         im.PymtRcvdBy.String,
		UpdatedBy:          int(im.UpdatedBy.Int64),
		UpdatedAt:          im.UpdatedAt.String,
		SoftDeleteAt:       im.SoftDeleteAt.String,
		SoftDeleteBy:       int(im.SoftDeleteBy.Int64),
		Alias:              (*Alias)(&im), // Point to the original struct's data
	})
}

type InvTax struct {
	TaxID   int                      `json:"tax_id"`
	Tax     string                   `json:"tax"`
	TaxRate string                   `json:"tax_rate"`
	TaxAmt  config.CustomStringFloat `json:"tax_amt"`
}

func GetInvoiceMasters(db *sql.DB) ([]InvoiceMaster, error) {
	rows, err := db.Query(`SELECT id, inv_flag, inv_tmpl_id, invoicing, inv_sr_no, inv_id, inv_no, oms_date, oms_date_id, last_instance, table_id, tab_label, inv_date, user_id, cust_name, cust_add, cust_mobile, no_of_ppl, cust_gst_no, inv_ncv, inv_disc_code_id, inv_disc_type, discount_percentage, inv_disc, inv_amt_bf_tax, inv_tax, inv_tax_amt, item_total_amt, inv_total_amt, round_off, inv_status, pymt_status, updated, inv_type, receipt, rcpt_amt, cust_cat_id, order_closed, order_closed_by, inv_by_id, pymt_rcvd_by_id, COALESCE(short_name, '--'), inv_by, pymt_rcvd_by, pre_order_id, created_by, updated_by, updated_at, created_at, soft_delete, soft_delete_at, soft_delete_by FROM invoice_master`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []InvoiceMaster
	for rows.Next() {
		var obj InvoiceMaster
		err := rows.Scan(&obj.Id, &obj.InvFlag, &obj.InvTmplId, &obj.Invoicing, &obj.InvSrNo, &obj.InvId, &obj.InvNo, &obj.OmsDate, &obj.OmsDateId, &obj.LastInstance, &obj.TableId, &obj.TabLabel, &obj.InvDate, &obj.UserId, &obj.CustName, &obj.CustAdd, &obj.CustMobile, &obj.NoOfPpl, &obj.CustGstNo, &obj.InvNcv, &obj.InvDiscCodeId, &obj.InvDiscType, &obj.DiscountPercentage, &obj.InvDisc, &obj.InvAmtBfTax, &obj.InvTax, &obj.InvTaxAmt, &obj.ItemTotalAmt, &obj.InvTotalAmt, &obj.RoundOff, &obj.InvStatus, &obj.PymtStatus, &obj.Updated, &obj.InvType, &obj.Receipt, &obj.RcptAmt, &obj.CustCatId, &obj.OrderClosed, &obj.OrderClosedBy, &obj.InvById, &obj.PymtRcvdById, &obj.ShortName, &obj.InvBy, &obj.PymtRcvdBy, &obj.PreOrderId, &obj.CreatedBy, &obj.UpdatedBy, &obj.UpdatedAt, &obj.CreatedAt, &obj.SoftDelete, &obj.SoftDeleteAt, &obj.SoftDeleteBy)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

type ReceiptItem struct {
	AccId int     `json:"acc_id"`
	Amt   float64 `json:"amt"`
}

func GetInvoiceList(db *sql.DB, filterType int, rcptAccId int) ([]InvoiceMaster, error) {
	baseQuery := `SELECT id, inv_flag, inv_tmpl_id, invoicing, inv_sr_no, inv_id, inv_no, oms_date, oms_date_id, last_instance, table_id, tab_label, inv_date, user_id, cust_name, cust_add, cust_mobile, no_of_ppl, cust_gst_no, inv_ncv, inv_disc_code_id, inv_disc_type, discount_percentage, inv_disc, inv_amt_bf_tax, inv_tax, inv_tax_amt, item_total_amt, inv_total_amt, round_off, inv_status, pymt_status, updated, inv_type, receipt, rcpt_amt, cust_cat_id, order_closed, order_closed_by, inv_by_id, pymt_rcvd_by_id, COALESCE(short_name, '--'), inv_by, pymt_rcvd_by, pre_order_id, created_by, updated_by, updated_at, created_at, soft_delete, soft_delete_at, soft_delete_by FROM invoice_master WHERE 1=1`

	var whereClauses []string
	var args []interface{}

	whereClauses = append(whereClauses, "inv_status = ?")
	args = append(args, 9)

	switch filterType {
	case 0:
		// filterType 0: Fetch invoices with payment status 0.
		whereClauses = append(whereClauses, "pymt_status = ?")
		args = append(args, 0)
	case 1:
		// filterType 1: Fetch invoices with payment status 1.
		whereClauses = append(whereClauses, "pymt_status = ?")
		args = append(args, 1)
	}

	var finalQuery string
	if len(whereClauses) > 0 {
		finalQuery = fmt.Sprintf("%s AND %s", baseQuery, strings.Join(whereClauses, " AND "))
	} else {
		finalQuery = baseQuery
	}

	rows, err := db.Query(finalQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []InvoiceMaster
	for rows.Next() {
		var obj InvoiceMaster

		err := rows.Scan(&obj.Id, &obj.InvFlag, &obj.InvTmplId, &obj.Invoicing, &obj.InvSrNo, &obj.InvId, &obj.InvNo, &obj.OmsDate, &obj.OmsDateId, &obj.LastInstance, &obj.TableId, &obj.TabLabel, &obj.InvDate, &obj.UserId, &obj.CustName, &obj.CustAdd, &obj.CustMobile, &obj.NoOfPpl, &obj.CustGstNo, &obj.InvNcv, &obj.InvDiscCodeId, &obj.InvDiscType, &obj.DiscountPercentage, &obj.InvDisc, &obj.InvAmtBfTax, &obj.InvTax, &obj.InvTaxAmt, &obj.ItemTotalAmt, &obj.InvTotalAmt, &obj.RoundOff, &obj.InvStatus, &obj.PymtStatus, &obj.Updated, &obj.InvType, &obj.Receipt, &obj.RcptAmt, &obj.CustCatId, &obj.OrderClosed, &obj.OrderClosedBy, &obj.InvById, &obj.PymtRcvdById, &obj.ShortName, &obj.InvBy, &obj.PymtRcvdBy, &obj.PreOrderId, &obj.CreatedBy, &obj.UpdatedBy, &obj.UpdatedAt, &obj.CreatedAt, &obj.SoftDelete, &obj.SoftDeleteAt, &obj.SoftDeleteBy)
		if err != nil {
			return nil, err
		}

		if filterType == 1 && rcptAccId > 0 {
			if obj.Receipt.Valid && obj.Receipt.String != "" {

				receiptJSON := obj.Receipt.String

				var receiptItems []ReceiptItem
				if err := json.Unmarshal([]byte(receiptJSON), &receiptItems); err != nil {
					fmt.Printf("Error unmarshalling receipt JSON: %v\n", err)
					continue
				}

				found := false
				for _, item := range receiptItems {
					if item.AccId == rcptAccId {
						found = true
						break
					}
				}

				if found {
					result = append(result, obj)
				}
			}
		} else {
			result = append(result, obj)
		}
	}
	return result, nil
}

func GetInvoiceByID(db database.DBExecutor, invID int) (InvoiceMaster, error) {
	row := db.QueryRow(`SELECT id, inv_flag, inv_tmpl_id, invoicing, inv_sr_no, inv_id, inv_no, oms_date, oms_date_id, last_instance, table_id, tab_label, inv_date, user_id, cust_name, cust_add, cust_mobile, no_of_ppl, cust_gst_no, inv_ncv, inv_disc_code_id, inv_disc_type, discount_percentage, inv_disc, inv_amt_bf_tax, inv_tax, inv_tax_amt, item_total_amt, inv_total_amt, round_off, inv_status, pymt_status, updated, inv_type, receipt, rcpt_amt, cust_cat_id, order_closed, order_closed_by, inv_by_id, pymt_rcvd_by_id, COALESCE(short_name, '--'), inv_by, pymt_rcvd_by, pre_order_id, created_by, updated_by, updated_at, created_at, soft_delete, soft_delete_at, soft_delete_by FROM invoice_master WHERE id = ?`, invID)

	var result InvoiceMaster
	err := row.Scan(&result.Id, &result.InvFlag, &result.InvTmplId, &result.Invoicing, &result.InvSrNo, &result.InvId, &result.InvNo, &result.OmsDate, &result.OmsDateId, &result.LastInstance, &result.TableId, &result.TabLabel, &result.InvDate, &result.UserId, &result.CustName, &result.CustAdd, &result.CustMobile, &result.NoOfPpl, &result.CustGstNo, &result.InvNcv, &result.InvDiscCodeId, &result.InvDiscType, &result.DiscountPercentage, &result.InvDisc, &result.InvAmtBfTax, &result.InvTax, &result.InvTaxAmt, &result.ItemTotalAmt, &result.InvTotalAmt, &result.RoundOff, &result.InvStatus, &result.PymtStatus, &result.Updated, &result.InvType, &result.Receipt, &result.RcptAmt, &result.CustCatId, &result.OrderClosed, &result.OrderClosedBy, &result.InvById, &result.PymtRcvdById, &result.ShortName, &result.InvBy, &result.PymtRcvdBy, &result.PreOrderId, &result.CreatedBy, &result.UpdatedBy, &result.UpdatedAt, &result.CreatedAt, &result.SoftDelete, &result.SoftDeleteAt, &result.SoftDeleteBy)
	if err != nil {
		return result, err
	}
	return result, nil
}

type InvoiceSummary struct {
	TotalInvoices        int
	TotalSalesAmount     float64
	TotalPendingAmount   float64
	TotalCollectedAmount float64
}

func GetInvoiceSummary(db *sql.DB) (*InvoiceSummary, error) {
	rows, err := db.Query(`
        SELECT 
            inv_total_amt,
			rcpt_amt,
            pymt_status 
        FROM invoice_master 
        WHERE soft_delete = 0 AND inv_flag = 9		
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	summary := InvoiceSummary{}

	for rows.Next() {
		var totalAmt sql.NullFloat64
		var rcptAmt sql.NullFloat64
		var pymtStatus sql.NullInt64

		if err := rows.Scan(&totalAmt, &rcptAmt, &pymtStatus); err != nil {
			return nil, err
		}
		summary.TotalInvoices++

		// Use valid amounts for calculation. Treat invalid/NULL as 0.
		validTotalAmt := 0.0
		if totalAmt.Valid {
			validTotalAmt = totalAmt.Float64
		}

		validRcptAmt := 0.0
		if rcptAmt.Valid {
			validRcptAmt = rcptAmt.Float64
		}

		// Total Sales is the sum of all invoice amounts.
		summary.TotalSalesAmount += validTotalAmt

		// Total Collected is the sum of all received amounts.
		summary.TotalCollectedAmount += validRcptAmt

		// Total Pending is the difference.
		summary.TotalPendingAmount += (validTotalAmt - validRcptAmt)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &summary, nil
}

type Receipt struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Amount float64 `json:"amount"`
}

type RcptDetail struct {
	AccID int     `json:"acc_id"`
	Amt   float64 `json:"amt"`
}

func GetReceiptSummary(db *sql.DB) ([]Receipt, error) {
	// 1. Fetch all receipt modes (rcpt_channels)
	rcptRows, err := db.Query(`SELECT id, rcpt_ch FROM rcpt_channels WHERE is_show = 1`)
	if err != nil {
		return nil, nil
	}
	defer rcptRows.Close()

	rcptMap := make(map[int]string)
	total := make(map[int]float64)

	for rcptRows.Next() {
		var id int
		var name string
		if err := rcptRows.Scan(&id, &name); err != nil {
			return nil, err
		}
		rcptMap[id] = name
		total[id] = 0
	}

	fmt.Printf("%+v\n", fmt.Sprintf("rcptMap: %+v", rcptMap))
	fmt.Printf("%+v\n", fmt.Sprintf("total: %+v", total))
	// 2. Get paid invoices (pymt_status = 1)
	invRows, err := db.Query(`
		SELECT receipt FROM invoice_master
		WHERE (pymt_status = 1 OR receipt IS NOT NULL) AND inv_ncv = 0 ORDER BY id ASC
	`)
	fmt.Println("invRows err:", err)
	if err != nil {
		return nil, nil
	}
	defer invRows.Close()

	for invRows.Next() {
		var rcptJSON string
		if err := invRows.Scan(&rcptJSON); err != nil {
			//fmt.Println("invRows Scan err:", err)
			return nil, err
		}

		var details []RcptDetail
		if err := json.Unmarshal([]byte(rcptJSON), &details); err == nil {
			for _, d := range details {
				total[d.AccID] += d.Amt
			}
		}
	}

	// 3. Prepare final output
	var results []Receipt
	for id, amount := range total {
		name, exists := rcptMap[id]
		if !exists {
			continue
		}
		results = append(results, Receipt{
			ID:     id,
			Name:   name,
			Amount: amount,
		})
	}

	return results, nil
}

// UpdateInvoiceLastInstance increments the last_instance counter on invoice_master
func UpdateInvoiceLastInstance(db database.DBExecutor, invoiceID int) (newInstance string, err error) {
	var lastInstance string
	if err = db.QueryRow(`SELECT last_instance FROM invoice_master WHERE id=?`, invoiceID).Scan(&lastInstance); err != nil {
		return "", fmt.Errorf("retrieve last_instance: %w", err)
	}
	parts := strings.Split(lastInstance, "_")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid last_instance format: %s", lastInstance)
	}
	count, err := strconv.Atoi(parts[2])
	if err != nil {
		return "", fmt.Errorf("parse kot count: %w", err)
	}
	count++
	newInstance = fmt.Sprintf("%s_%s_%d", parts[0], parts[1], count)
	if _, err = db.Exec(`UPDATE invoice_master SET last_instance=? WHERE id=?`, newInstance, invoiceID); err != nil {
		return "", fmt.Errorf("update last_instance: %w", err)
	}
	return newInstance, nil
}

func DeleteInvoiceByID(db database.DBExecutor, invId int) error {
	query := `DELETE FROM invoice_master WHERE id = ?`
	if _, err := db.Exec(query, invId); err != nil {
		return fmt.Errorf("failed to delete existing invoice_master record: %v", err)
	}
	return nil
}

// GenerateInvoiceNumber computes the next invoice sequence number and formatted invoice number.
func GenerateInvoiceNumber(db database.DBExecutor, invTmplID int, invNCV int) (int, string, error) {
	// 1. Fetch template settings (no resto_id filter)
	var (
		nSrLen  int
		prfx    sql.NullString
		sufx    sql.NullString
		startNo int
	)
	err := db.QueryRow(
		`SELECT inv_no_len, inv_prfx, inv_sufx, inv_no_start
		 FROM invoice_templates
		 WHERE id=?`, invTmplID,
	).Scan(&nSrLen, &prfx, &sufx, &startNo)
	if err != nil {
		return 0, "", fmt.Errorf("fetch invoice template: %w", err)
	}

	// 2. Determine last used serial in invoice_master for this template
	var lastSr sql.NullInt64
	if invNCV != 0 {
		err = db.QueryRow(
			`SELECT inv_sr_no FROM invoice_master
			 WHERE inv_tmpl_id=? AND inv_ncv!=0
			 ORDER BY inv_sr_no DESC LIMIT 1`, invTmplID,
		).Scan(&lastSr)
	} else {
		err = db.QueryRow(
			`SELECT inv_sr_no FROM invoice_master
			 WHERE inv_tmpl_id=? AND inv_ncv=0
			 ORDER BY inv_sr_no DESC LIMIT 1`, invTmplID,
		).Scan(&lastSr)
	}
	if err != nil && err != sql.ErrNoRows {
		return 0, "", fmt.Errorf("fetch last serial: %w", err)
	}

	// 3. Compute next serial
	var nextSr int
	if lastSr.Valid {
		nextSr = int(lastSr.Int64) + 1
	} else {
		nextSr = startNo
	}

	// 4. Format number with zero padding
	invFmt := fmt.Sprintf("%0*d", nSrLen, nextSr)

	// 5. Build invoice number string
	var invNo string
	if invNCV != 0 {
		invNo = "ncv/" + invFmt
	} else {
		invNo = prfx.String + invFmt + sufx.String
	}

	return nextSr, invNo, nil
}

func getInvNum(invTmpl InvoiceTemplate) (string, int, error) {
	invSrNum := int(config.LatestLisn)
	log.Println("LatestLisn: ", config.LatestLisn)
	config.LatestLisn++
	helpers.SetLisnToFile(config.RespBodyJsonFile, config.LatestLisn)
	numStr := strconv.Itoa(invSrNum)
	numLength := invTmpl.InvNoLen
	zeroPadding := ""
	if len(numStr) > numLength { //if exceeds length time skip this error no wories
		//return "", 0, fmt.Errorf("generated number exceeds the specified InvoiceLength")
	} else {
		zeroPadding = strings.Repeat("0", numLength-len(numStr))
	}
	invNo := invTmpl.InvPrfx.String + zeroPadding + numStr + invTmpl.InvSufx.String
	log.Println("Invoice no and serial number: ", invNo, invSrNum)
	return invNo, invSrNum, nil
}

func UpdateInvoiceRcptChannel(db *sql.DB, invoiceID int, rcptChannel string, rcvAmnt float64) error {
	// Start a transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %v", err)
	}
	defer tx.Rollback() // Rollback the transaction if it's not committed

	// Update the receipt
	_, err = tx.Exec("UPDATE invoice_master SET receipt = ?, rcpt_amt = ? WHERE id = ?", rcptChannel, rcvAmnt, invoiceID)
	if err != nil {
		return fmt.Errorf("failed to update receipt channel: %v", err)
	}

	// Check and update payment status
	err = checkAndUpdatePaymentStatus(tx, invoiceID, rcvAmnt)
	if err != nil {
		return fmt.Errorf("failed to check and update payment status: %v", err)
	}

	// Commit the transaction
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %v", err)
	}

	return nil
}
func checkAndUpdatePaymentStatus(tx *sql.Tx, invoiceID int, recvdAmt float64) error {
	var invTotalAmt float64

	// Get the invoice total amount
	err := tx.QueryRow("SELECT inv_total_amt FROM invoice_master WHERE id = ?", invoiceID).Scan(&invTotalAmt)
	if err != nil {
		return fmt.Errorf("failed to get invoice total amount: %v", err)
	}

	// Check if the received amount equals the invoice total amount
	if recvdAmt == invTotalAmt {
		// Update payment status to 0
		_, err = tx.Exec("UPDATE invoice_master SET pymt_status = 1, pymt_rcvd_by_id = ?, pymt_rcvd_by = ? WHERE id = ?", config.UserId, config.UserShortName, invoiceID)
		if err != nil {
			return fmt.Errorf("failed to update payment status: %v", err)
		}
	} else {
		_, err = tx.Exec("UPDATE invoice_master SET pymt_status = 0 WHERE id = ?", invoiceID)
		if err != nil {
			return fmt.Errorf("failed to update payment status: %v", err)
		}
	}

	return nil
}

func UpdateInvoiceFlag(db *sql.DB, invoiceID int) error {
	// Start a transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback the transaction if it's not committed

	// Update invoice_master
	_, err = tx.Exec(`
        UPDATE invoice_master 
        SET inv_flag = 9, 
            inv_status = 9
        WHERE id = ?`,
		invoiceID)
	if err != nil {
		return fmt.Errorf("failed to update invoice_master: %w", err)
	}

	// Commit the transaction
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func UpdateInvoiceNum(db *sql.DB, invoiceID int) error {
	// Fetch the default invoice template
	DefaultPosTempl, err := GetDefaultInvoiceTemplate(db)
	if err != nil {
		return fmt.Errorf("failed to fetch Invoice Template: %w", err)
	}

	invNo, invSrNum, err := getInvNum(DefaultPosTempl)
	if err != nil {
		log.Println("Failed to get inv_no UpdateInvoiceNum : invNo & invSrNum", invNo, invSrNum, err)
		return fmt.Errorf("failed to get inv_no: %w", err)
	}

	invDateTime := time.Now().Format("2006-01-02 15:04:05")

	_, err = db.Exec("UPDATE invoice_master SET inv_id = ?, inv_sr_no = ?, inv_no = ?,inv_date = ?,created_at = ? WHERE id = ?", invSrNum, invSrNum, invNo, invDateTime, invDateTime, invoiceID)
	if err != nil {
		return fmt.Errorf("failed to update invoice_master: %w", err)
	}

	return nil
}

func UpdateInvoiceDiscount(db *sql.DB, invId int, DiscountType int, DiscountVal float64, PromoId int) error {
	_, err := db.Exec("UPDATE invoice_master set inv_disc_type = ?,discount_percentage = ?,inv_disc_code_id = ? WHERE id = ?", DiscountType, DiscountVal, PromoId, invId)

	if err != nil {
		return err
	}
	return nil
}

func UpdateInvoiceDiscounts(db *sql.DB, invId int, DiscountType int, DiscountVal float64, PromoId int, invNcv int) error {
	_, err := db.Exec("UPDATE invoice_master set inv_disc_type = ?,discount_percentage = ?,inv_disc_code_id = ?, inv_ncv = ? WHERE id = ?", DiscountType, DiscountVal, PromoId, invNcv, invId)

	if err != nil {
		return err
	}
	return nil
}

func UpdateInvoicePreOrderIds(db *sql.DB, invId int, preOrderId string) error {
	_, err := db.Exec("UPDATE invoice_master set pre_order_id = ? WHERE id = ?", preOrderId, invId)

	if err != nil {
		return err
	}
	return nil
}

func UpdateInvoiceNcv(db *sql.DB, invId int, invNcv int) error {
	if invNcv != 0 {
		_, err := db.Exec("UPDATE invoice_master SET inv_ncv = ?,inv_disc_type=9 WHERE id = ?", invNcv, invId)
		if err != nil {
			return fmt.Errorf("failed to update inv NCV for invoice: %w", err)
		}
	} else {
		query := `
			UPDATE invoice_master 
			SET inv_ncv = ?,
				inv_disc_type = IF(inv_disc_type = 9, 0, inv_disc_type)
			WHERE id = ?`

		_, err := db.Exec(query, invNcv, invId)
		if err != nil {
			return fmt.Errorf("failed to update inv NCV for invoice: %w", err)
		}
	}
	return nil
}

func GetCustomerDetailsByInvoiceId(db *sql.DB, invId int) (CustomerDetails, error) {
	query := "SELECT table_id, no_of_ppl, cust_name, cust_mobile, cust_gst_no FROM invoice_master WHERE id = ?"
	row := db.QueryRow(query, invId)
	var custDetails CustomerDetails
	err := row.Scan(&custDetails.Id, &custDetails.NumberOfPeople, &custDetails.CustName, &custDetails.CustMobile, &custDetails.CustGstno)
	if err != nil {
		log.Println("failed to execute query 44 GetCustomerDetailsByInvoiceId: ", err)
		return custDetails, fmt.Errorf("failed to execute query 44 GetCustomerDetailsByInvoiceId: %v", err)
	}
	return custDetails, nil
}
