package api

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/services"
)

type InvoiceRequest struct {
	PID string `json:"pid"`
	ROC int    `json:"roc"`
	Inv string `json:"inv"`
}
type Response struct {
	Status int `json:"status"`
	Data   []struct {
		InvNo string `json:"inv_no"`
		InvId int    `json:"inv_id"`
		Sync  bool   `json:"sync"`
		Error string `json:"error"`
	} `json:"data"`
	Message string `json:"message"`
	Error   struct {
		Msg string `json:"msg"`
	} `json:"error"`
}

func createTillSeparated(invoiceJson string) (string, error) {

	var invoices []config.Invoice

	//println("invoiceJson", invoiceJson)

	fmt.Println("createTillSeparated invoiceJson:", invoiceJson)
	// Parse the invoice JSON
	err := json.Unmarshal([]byte(invoiceJson), &invoices)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal invoice JSON: %v", err)
	}

	//var invoices []Invoice

	var result []map[string]interface{}

	for _, invoice := range invoices {
		// Convert invoice data to `x`
		xFields := []string{
			invoice.InvNo,
			strconv.Itoa(invoice.InvSrNo),
			strconv.Itoa(invoice.InvTmplID),
			strconv.Itoa(invoice.Invoicing),
			invoice.InvDate,
			strconv.Itoa(invoice.OrderType),
			strconv.Itoa(invoice.TabID),
			invoice.TabLabel,
			strconv.Itoa(invoice.InvStatus),
			strconv.Itoa(invoice.PymtRcvdBy),
			strconv.Itoa(invoice.PymtStatus),
			strconv.Itoa(invoice.CrBy),
			invoice.CrAt,
			invoice.Tot,
			strconv.Itoa(invoice.OmsDateId),
		}
		xData := strings.Join(xFields, "~")

		// Convert customer details to `y`
		yFields := []string{
			invoice.CustName,
			invoice.CustMobile,
			invoice.CustAdd,
			strconv.Itoa(invoice.NoOfPpl),
			invoice.CustGSTNo,
		}
		yData := strings.Join(yFields, "~")

		// Convert discount and financial details to `z`
		zFields := []string{
			fmt.Sprintf("%.2f", invoice.Disc),
			strconv.Itoa(invoice.DiscCodeID),
			strconv.Itoa(invoice.DiscType),
			strconv.Itoa(invoice.InvNCV),
			invoice.TotalAmt,
			invoice.InvDisc,
			invoice.AmtBfTax,
			invoice.InvTaxAmt,
			invoice.RndOff,
			invoice.InvAmt,
			invoice.RcptAmt,
		}
		zData := strings.Join(zFields, "~")

		// Receipt details for `w`
		wData := invoice.RcptDetails

		// Convert KOT data to `kot`
		var kotData []map[string]string
		for _, kot := range invoice.KOT {
			kotFields := []string{
				strconv.Itoa(kot.KOTInstance),
				strconv.Itoa(kot.ItemID),
				kot.ItemName,
				fmt.Sprintf("%.2f", kot.ItemPrice),
				strconv.Itoa(kot.ItemQty),
				strconv.Itoa(kot.KOTNCV),
				strconv.Itoa(kot.ItemDiscType),
				fmt.Sprintf("%.2f", kot.ItemDiscPct),
				fmt.Sprintf("%.2f", kot.ItemDiscAmt),
				strconv.Itoa(kot.SoftDelete),
				kot.SoftDeleteAt,
				kot.CrAt,
				strconv.Itoa(kot.IsDelivered),
				strconv.Itoa(kot.EstServiceTime),
				strconv.Itoa(kot.DeliveredAt),
				strconv.Itoa(kot.DeliveredBy),
			}
			kotEntry := map[string]string{
				"x": strings.Join(kotFields, "~"),
			}
			kotData = append(kotData, kotEntry)
		}

		preOrderId := ""
		if invoice.PreOrderId != "" {
			preOrderId = invoice.PreOrderId
		}
		// Combine into a single invoice map
		invoiceData := map[string]interface{}{
			"x":   xData,
			"y":   yData,
			"z":   zData,
			"p":   preOrderId,
			"w":   wData,
			"kot": kotData,
		}
		result = append(result, invoiceData)
	}

	// Convert result to JSON
	finalJSON, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	//println("finalJSON", string(finalJSON))
	return string(finalJSON), nil
}

func SendInvoice(db *sql.DB, invoiceJson string, invId int) error {
	log.Println("Startt  Send Invoice Id:", invId)
	var err error
	var posId int

	err = db.QueryRow("SELECT pos_id FROM user_info").Scan(&posId)
	if err != nil {
		return err
	}

	query := `SELECT COUNT(*) FROM invoice_master WHERE inv_status = 9`
	var count int
	err = db.QueryRow(query).Scan(&count)
	if err != nil {
		return err
	}

	// Adjusted to include PID and ROC in the request body along with vectorized invJson
	requestPayload := InvoiceRequest{
		PID: strconv.Itoa(posId), // Assuming PID is expected as a string in the JSON payload
		ROC: count,
		Inv: fmt.Sprintf("[%s]", invoiceJson), // Vectorized invJson
	}

	requestPayload.Inv, err = createTillSeparated(requestPayload.Inv)
	if err != nil {
		return fmt.Errorf("failed to Till Seprated Inv JSON payload: %w", err)
	}

	// Get Invoice List
	apiURL := config.AppConfigInstance.APIBaseURL + "gen_inv"
	sendToken := true
	var responseMap Response
	_, err = services.SendHTTPRequest("POST", apiURL, requestPayload, sendToken, &responseMap)
	if err != nil {
		return fmt.Errorf("failed HTTP Request sendInvoice time : %v", err)
	}

	if responseMap.Status == 0 {
		log.Println("Api call throwed error:- ", responseMap.Error.Msg)
		return fmt.Errorf("api call throwed error:- %v", responseMap.Message)
	} else {
		if responseMap.Data[0].Sync {
			log.Println("Invoice successfully sent", responseMap, invId, responseMap.Data[0].InvId)
			if responseMap.Data[0].InvId != 0 {
				log.Println("Inn Invid not 0 ")
				err := models.PendingCollectionOnlineOrderByInvId(db, invId, responseMap.Data[0].InvId, false)
				if err != nil {
					log.Printf("failed Pendign Collection Table Status online Order time : %v", err)
					return fmt.Errorf("failed Pendign Collection Table Status online Order time : %v", err)
				}
			}
			models.DeleteInvoice(db, invId)
			//update this in the responsebody.json file too
			log.Println("Latest lisn after calling SendInvoice:- ", config.LatestLisn)
		} else {
			log.Println("Error Failed to send invoice:", responseMap.Data[0].Error)
			return fmt.Errorf("api call Error:- %v", responseMap.Data[0].Error)
		}
	}

	log.Println("SSucesssfully Sent Invoice Id:", invId)
	// Convert the data slice into JSON format FOR DEBUG TIME
	/* jsonData, err := json.MarshalIndent(responseMap, "", "  ")
	if err != nil {
		fmt.Println("Error:", err)
		return fmt.Errorf("failed to json.MarshalIndent response: %v", err)
	}

	// Print the JSON-formatted data
	fmt.Println("===Response INVOICE Body:")
	fmt.Println(string(jsonData)) */

	/* bodyString := string(bodyBytes)
	fmt.Println("Response JSON:", bodyString) */

	return nil
}

func SyncInvoice(requestBody InvoiceRequest, responseMap interface{}) error {

	fmt.Println("RUN SyncInvoice ===", requestBody)
	var err1 error
	requestBody.Inv, err1 = createTillSeparated(requestBody.Inv)
	if err1 != nil {
		return fmt.Errorf("failed to Till Seprated Inv JSON payload: %w", err1)
	}

	apiURL := config.AppConfigInstance.APIBaseURL + "gen_inv"
	sendToken := true
	_, err := services.SendHTTPRequest("POST", apiURL, requestBody, sendToken, &responseMap)
	if err != nil {
		log.Println("Error:", err)
		return fmt.Errorf("failed HTTP Request : %v", err)
	}
	return nil
}

type InvoiceDetailsAPIEnvelope struct {
	Status  int               `json:"status"`
	Data    InvoiceDetailsAPI `json:"data"`
	Message string            `json:"message"`
}

type InvoiceDetailsAPI struct {
	InvDetails   OnlineInvDetails    `json:"inv_details"`
	InvBy        *string             `json:"inv_by"`
	PymtRcvdBy   *string             `json:"pymt_rcvd_by"`
	RcptDetails  []any               `json:"rcpt_details"`
	OrderDetails []OnlineOrderDetail `json:"order_details"`
}

type OnlineInvDetails struct {
	ID                 int     `json:"id"`
	InvSrNo            int     `json:"inv_sr_no"`
	InvTmplID          int     `json:"inv_tmpl_id"`
	Invoicing          int     `json:"invoicing"`
	InvNo              string  `json:"inv_no"`
	CustName           string  `json:"cust_name"`
	CustAdd            string  `json:"cust_add"`
	CustMobile         string  `json:"cust_mobile"`
	CustGstNo          string  `json:"cust_gst_no"`
	OrderType          int     `json:"order_type"`
	TabLabel           string  `json:"tab_label"`
	NoOfPpl            int     `json:"no_of_ppl"`
	OmsDate            string  `json:"oms_date"`  // "2025-09-06"
	InvDate            string  `json:"inv_date"`  // "2025-09-20 17:38:05"
	TotalAmt           string  `json:"total_amt"` // "750.00"
	DiscType           int     `json:"disc_type"`
	DiscCodeID         int     `json:"disc_code_id"`
	DiscountPercentage string  `json:"discount_percentage"` // "0.00"
	InvDisc            string  `json:"inv_disc"`            // "0.00"
	AmtBfTax           string  `json:"amt_bf_tax"`          // "714.29"
	InvTax             string  `json:"inv_tax"`             // JSON string
	InvTaxAmt          string  `json:"inv_tax_amt"`         // "35.71"
	RoundOff           string  `json:"round_off"`           // "0.00"
	InvAmt             string  `json:"inv_amt"`             // "750.00"
	PymtStatus         int     `json:"pymt_status"`
	RcptDetails        string  `json:"rcpt_details"`
	RcptAmt            string  `json:"rcpt_amt"` // "0.00"
	InvNcv             int     `json:"inv_ncv"`
	InvStatus          int     `json:"inv_status"`
	Tot                int     `json:"tot"`
	TokenNo            int     `json:"token_no"`
	Apc                string  `json:"apc"`
	InvBy              string  `json:"inv_by"` // duplicate also at envelope level
	PymtRcvdBy         *string `json:"pymt_rcvd_by"`
}

type OnlineOrderDetail struct {
	KotInstance int             `json:"kot_instance"`
	KotBy       string          `json:"kot_by"`
	KotTime     string          `json:"kot_time"` // "17:38"
	Kots        []OnlineKotItem `json:"kots"`
}

type OnlineKotItem struct {
	ID           int    `json:"id"`
	ItemID       int    `json:"item_id"`
	ItemName     string `json:"item_name"`
	Qty          string `json:"qty"`   // "1.00"
	Price        string `json:"price"` // "300.00"
	SpInst       string `json:"sp_inst"`
	UserID       int    `json:"user_id"`
	CreatedAt    string `json:"created_at"` // "2025-09-20 17:38:06"
	KotNcv       int    `json:"kot_ncv"`
	ItemDiscType int    `json:"item_disc_type"`
	ItemDisc     string `json:"item_disc"`
	ItemDiscAmt  string `json:"item_disc_amt"`
	ItemTax      string `json:"item_tax"`     // JSON string
	ItemTaxAmt   string `json:"item_tax_amt"` // "7.14"
	TokenNo      int    `json:"token_no"`
}

func GetOnlineInvoiceDetails(invId int) (*InvoiceDetailsAPI, error) {
	apiURL := config.AppConfigInstance.APIBaseURL + "get_inv_details"
	req := map[string]int{"inv_id": invId}
	sendToken := true

	var apiResp InvoiceDetailsAPIEnvelope
	_, err := services.SendHTTPRequest("POST", apiURL, req, sendToken, &apiResp)
	if err != nil {
		log.Printf("ERROR: HTTP get_inv_details invId=%d: %v", invId, err)
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	if apiResp.Status != 1 {
		log.Printf("ERROR: API get_inv_details invId=%d failed: %s (status=%d)", invId, apiResp.Message, apiResp.Status)
		return nil, fmt.Errorf("api failed: %s", apiResp.Message)
	}

	return &apiResp.Data, nil
}

// Fetch online, map into your local shapes (ready to print)
func FetchAndMapOnlineInvoice(invId int) (models.InvoiceMaster, []models.TableKot, error) {
	apiData, err := GetOnlineInvoiceDetails(invId)
	if err != nil {
		return models.InvoiceMaster{}, nil, err
	}
	mapped, err := MapOnlineInvoiceToLocal(apiData)
	if err != nil {
		return models.InvoiceMaster{}, nil, err
	}
	return mapped.Invoice, mapped.TableKots, nil
}

type MappedInvoice struct {
	Invoice   models.InvoiceMaster
	TableKots []models.TableKot
}

func ns(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}
func nf64(s string) sql.NullFloat64 {
	if s == "" {
		return sql.NullFloat64{Valid: false}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return sql.NullFloat64{Valid: false}
	}
	return sql.NullFloat64{Float64: f, Valid: true}
}
func ni64(i int) sql.NullInt64 {
	if i == 0 {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: int64(i), Valid: true}
}
func parseQtyInt(q string) int {
	if q == "" {
		return 0
	}
	f, err := strconv.ParseFloat(q, 64)
	if err != nil {
		return 0
	}
	return int(math.Round(f))
}
func parseF64(q string) float64 {
	if q == "" {
		return 0
	}
	f, _ := strconv.ParseFloat(q, 64)
	return f
}

// Build "YYYY-MM-DD HH:MM:SS" from a full datetime and a "HH:MM" time if present
func combineDateAndTime(fallbackDateTime, hhmm string) string {
	// If fallbackDateTime empty, return hhmm as-is
	if fallbackDateTime == "" {
		return hhmm
	}
	if t, err := time.Parse("2006-01-02 15:04:05", fallbackDateTime); err == nil {
		if hhmm != "" {
			return t.Format("2006-01-02") + " " + hhmm + ":00"
		}
		return fallbackDateTime
	}
	// fallback: no parse → just return fallback
	return fallbackDateTime
}

func ifNullStr(primary string, fallback *string) string {
	if primary != "" {
		return primary
	}
	if fallback != nil {
		return *fallback
	}
	return ""
}
func ptrOrEmpty(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
func toJSONNullString(v any) (sql.NullString, error) {
	if v == nil {
		return sql.NullString{}, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return sql.NullString{}, err
	}
	if len(b) == 0 || string(b) == "null" {
		return sql.NullString{}, nil
	}
	return sql.NullString{String: string(b), Valid: true}, nil
}

func MapOnlineInvoiceToLocal(api *InvoiceDetailsAPI) (*MappedInvoice, error) {
	inv := api.InvDetails

	im := models.InvoiceMaster{
		// Id and InvId: API has only "id". Set both, adjust if you later receive a separate inv_id.
		Id:        inv.ID,
		InvId:     inv.ID,
		InvSrNo:   ni64(inv.InvSrNo),
		InvTmplId: inv.InvTmplID,
		Invoicing: inv.Invoicing,

		InvNo:        ns(inv.InvNo),
		TabLabel:     inv.TabLabel,
		TableId:      0,               // not provided by API; set if you have it elsewhere
		InvDate:      inv.InvDate,     // "2025-09-20 17:38:05"
		OmsDate:      ns(inv.OmsDate), // "2025-09-06"
		OmsDateId:    sql.NullInt64{}, // not provided
		LastInstance: "",              // not provided
		UserId:       0,               // not provided at header (creator exists per-item)
		CustName:     ns(inv.CustName),
		CustAdd:      ns(inv.CustAdd),
		CustMobile:   ns(inv.CustMobile),
		NoOfPpl:      inv.NoOfPpl,
		CustGstNo:    ns(inv.CustGstNo),

		InvNcv:             inv.InvNcv,
		InvDiscCodeId:      ni64(inv.DiscCodeID),
		InvDiscType:        ni64(inv.DiscType),
		DiscountPercentage: nf64(inv.DiscountPercentage),
		InvDisc:            nf64(inv.InvDisc),
		InvAmtBfTax:        nf64(inv.AmtBfTax),
		InvTax:             ns(inv.InvTax), // JSON string as-is
		InvTaxAmt:          nf64(inv.InvTaxAmt),
		ItemTotalAmt:       nf64(inv.Apc),    // using 'apc' (amount pre-tax) as your item total; adjust if you store differently
		InvTotalAmt:        nf64(inv.InvAmt), // total invoice amount
		RoundOff:           nf64(inv.RoundOff),

		InvStatus:  inv.InvStatus,
		PymtStatus: inv.PymtStatus,
		Updated:    0, // not provided
		InvType:    0, // not provided

		Receipt:   ns(inv.RcptDetails),
		RcptAmt:   nf64(inv.RcptAmt),
		CustCatId: sql.NullInt64{}, // not provided

		OrderClosed:   0,               // not provided
		OrderClosedBy: sql.NullInt64{}, // not provided

		InvById:      0, // not provided
		PymtRcvdById: sql.NullInt64{},
		ShortName:    "",

		InvBy:        ifNullStr(inv.InvBy, api.InvBy),
		PymtRcvdBy:   ns(ptrOrEmpty(api.PymtRcvdBy)),
		CreatedBy:    0, // not provided
		UpdatedBy:    sql.NullInt64{},
		UpdatedAt:    sql.NullString{},
		CreatedAt:    inv.InvDate,
		SoftDelete:   0,
		SoftDeleteAt: sql.NullString{},
		SoftDeleteBy: sql.NullInt64{},
	}

	// Build TableKots
	var tks []models.TableKot
	for _, od := range api.OrderDetails {
		// synthesize a stable TableKot.Id (since API has no kot header id)
		synthKotID := inv.ID*1000 + od.KotInstance

		// OrderDate: combine inv_date date with kot_time
		orderDate := combineDateAndTime(inv.InvDate, od.KotTime)

		tk := models.TableKot{
			Id:            synthKotID,
			OrderInstance: od.KotInstance,
			OrderDate:     orderDate,
			KotInstanceId: fmt.Sprintf("%d-%d", inv.ID, od.KotInstance), // synthetic instance id
			InvId:         inv.ID,
			KotNcv:        0, // not at header; most items carry KotNcv; keep header as 0
			IsEdited:      0,
			EditedBy:      sql.NullInt64{},
			ShortName:     od.KotBy,
			CreatedAt:     ns(orderDate),
			CreatedBy:     0,
			UpdatedAt:     sql.NullString{},
			UpdatedBy:     sql.NullInt64{},
			SoftDelete:    sql.NullInt64{},
			SoftDeleteBy:  sql.NullInt64{},
			SoftDeleteAt:  sql.NullString{},
		}

		// Items
		for _, ki := range od.Kots {
			item := models.OrderItem{
				Id:           ki.ID,
				KotId:        ki.ID, // no kot header id available; use line id as KotId to keep linkage (adjust later if needed)
				ItemDiscAmt:  parseF64(ki.ItemDiscAmt),
				ItemDiscPct:  parseF64(ki.ItemDisc),
				ItemDiscType: ki.ItemDiscType,
				ItemId:       ki.ItemID,
				ItemName:     ki.ItemName,
				ItemPrice:    parseF64(ki.Price),
				ItemQty:      parseQtyInt(ki.Qty),
				KitCat:       0, // not provided
				KotNcv:       ki.KotNcv,
				SpInst:       ki.SpInst,
				IsEdited:     0, // not provided
				SoftDelete:   0,
				SoftDeleteAt: sql.NullString{},
				SoftDeleteBy: sql.NullInt64{},
				EditedBy:     sql.NullInt64{},
				CreatedAt:    ns(ki.CreatedAt),
				CreatedBy:    ki.UserID,
				UpdatedAt:    sql.NullString{},
				UpdatedBy:    sql.NullInt64{},
			}
			tk.Item = append(tk.Item, item)

			// If header CreatedBy not set yet, pick from first item
			if tk.CreatedBy == 0 {
				tk.CreatedBy = ki.UserID
			}
		}

		tks = append(tks, tk)
	}

	return &MappedInvoice{
		Invoice:   im,
		TableKots: tks,
	}, nil
}
