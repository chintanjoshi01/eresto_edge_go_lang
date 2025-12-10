package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/utils"
)

// InvoiceTemplate represents the structure of your invoice template data.
type InvoiceTemplate struct {
	Id          int            `db:"id" json:"id"`
	InvFootNote sql.NullString `db:"inv_foot_note" json:"inv_foot_note"`
	InvNoLen    int            `db:"inv_no_len" json:"inv_no_len"`
	InvNoStart  int            `db:"inv_no_start" json:"inv_no_start"`
	InvPrfx     sql.NullString `db:"inv_prfx" json:"inv_prfx"`
	InvSufx     sql.NullString `db:"inv_sufx" json:"inv_sufx"`
	InvTemplate string         `db:"inv_template" json:"inv_template"`
	InvTitle    sql.NullString `db:"inv_title" json:"inv_title"`
	InvTopNote  sql.NullString `db:"inv_top_note" json:"inv_top_note"`
	Invoicing   int            `db:"invoicing" json:"invoicing"`
	PosId       int            `db:"pos_id" json:"pos_id"`
	PymtQrc     sql.NullString `db:"pymt_qrc" json:"pymt_qrc"`
	Cgst        string         `db:"cgst" json:"cgst"` // Already a string in struct
	Igst        string         `db:"igst" json:"igst"` // Already a string in struct
	Sgst        string         `db:"sgst" json:"sgst"` // Already a string in struct
	ShowTip     int            `db:"show_tip" json:"show_tip"`
}

// MarshalJSON implements the json.Marshaler interface for InvoiceTemplate.
func (it InvoiceTemplate) MarshalJSON() ([]byte, error) {
	// Create an alias to avoid infinite recursion when marshaling the original struct's fields.
	type Alias InvoiceTemplate

	return json.Marshal(&struct {
		InvFootNote string `json:"inv_foot_note"`
		InvPrfx     string `json:"inv_prfx"`
		InvSufx     string `json:"inv_sufx"`
		InvTitle    string `json:"inv_title"`
		InvTopNote  string `json:"inv_top_note"`
		PymtQrc     string `json:"pymt_qrc"`
		*Alias             // Embed the alias to inherit all other fields and their JSON tags
	}{
		InvFootNote: it.InvFootNote.String,
		InvPrfx:     it.InvPrfx.String,
		InvSufx:     it.InvSufx.String,
		InvTitle:    it.InvTitle.String,
		InvTopNote:  it.InvTopNote.String,
		PymtQrc:     it.PymtQrc.String,
		Alias:       (*Alias)(&it), // Point to the original struct's data
	})
}

func GetInvoiceTemplates(db *sql.DB) ([]InvoiceTemplate, error) {
	rows, err := db.Query(`SELECT id, cgst, igst, inv_foot_note, inv_no_len, inv_no_start, inv_prfx, inv_sufx, inv_template, inv_title, inv_top_note, invoicing, pos_id, pymt_qrc, sgst, show_tip FROM invoice_templates`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []InvoiceTemplate
	for rows.Next() {
		var obj InvoiceTemplate
		err := rows.Scan(&obj.Id, &obj.Cgst, &obj.Igst, &obj.InvFootNote, &obj.InvNoLen, &obj.InvNoStart, &obj.InvPrfx, &obj.InvSufx, &obj.InvTemplate, &obj.InvTitle, &obj.InvTopNote, &obj.Invoicing, &obj.PosId, &obj.PymtQrc, &obj.Sgst, &obj.ShowTip)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

func GetInvoiceTemplatesJSON(db *sql.DB) ([]map[string]interface{}, error) {
	rows, err := db.Query(`SELECT id, cgst, igst, inv_foot_note, inv_no_len, inv_no_start, inv_prfx, inv_sufx, inv_template, inv_title, inv_top_note, invoicing, pos_id, pymt_qrc, sgst, show_tip FROM invoice_templates`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	jsonData, err := ConvertRowsToJSONArray(rows)
	if err != nil {
		return nil, err
	}

	return jsonData, nil
}

func GetInvoiceTemplateById(db database.DBExecutor, InvTmplId int) (InvoiceTemplate, error) {
	var result InvoiceTemplate
	row := db.QueryRow(`SELECT id, cgst, igst, inv_foot_note, inv_no_len, inv_no_start, inv_prfx, inv_sufx, inv_template, inv_title, inv_top_note, invoicing, pos_id, pymt_qrc, sgst, show_tip FROM invoice_templates Where id = ?`, InvTmplId)
	err := row.Scan(&result.Id, &result.Cgst, &result.Igst, &result.InvFootNote, &result.InvNoLen, &result.InvNoStart, &result.InvPrfx, &result.InvSufx, &result.InvTemplate, &result.InvTitle, &result.InvTopNote, &result.Invoicing, &result.PosId, &result.PymtQrc, &result.Sgst, &result.ShowTip)
	if err != nil {
		return result, err
	}
	return result, nil
}

func GetPosTemplate(db *sql.DB) (InvoiceTemplate, error) {
	var invTmpl InvoiceTemplate

	// Get pos_id from user_info
	var posID int
	query := "SELECT pos_id FROM user_info LIMIT 1"
	row := db.QueryRow(query)
	err := row.Scan(&posID)
	if err != nil {
		return invTmpl, fmt.Errorf("failed to get pos_id from user_info: %v", err)
	}

	// Get the template from invoice_templates using pos_id
	query = "SELECT id, inv_no_len, inv_no_start, inv_prfx, inv_sufx, invoicing, inv_top_note,inv_foot_note,inv_title FROM invoice_templates WHERE pos_id = ? LIMIT 1"
	row = db.QueryRow(query, posID)
	err = row.Scan(&invTmpl.Id, &invTmpl.InvNoLen, &invTmpl.InvNoStart, &invTmpl.InvPrfx, &invTmpl.InvSufx, &invTmpl.Invoicing, &invTmpl.InvTopNote, &invTmpl.InvFootNote, &invTmpl.InvTitle)
	if err != nil {
		return invTmpl, fmt.Errorf("failed to get template from invoice_templates: %v", err)
	}
	return invTmpl, nil
}

func CreateInvoiceJSON(invMaster InvoiceMaster, kotList []TableKot) (string, error) {

	inv := config.Invoice{
		InvNo:       invMaster.InvNo.String,
		InvSrNo:     int(invMaster.InvSrNo.Int64),
		InvTmplID:   invMaster.InvTmplId,
		Invoicing:   invMaster.Invoicing,
		InvDate:     invMaster.InvDate,
		OmsDate:     invMaster.OmsDate.String,
		OmsDateId:   int(invMaster.OmsDateId.Int64),
		OrderType:   int(invMaster.InvType), // assuming InvType maps to order_type
		TabID:       int(invMaster.TableId),
		TabLabel:    invMaster.TabLabel,
		CustName:    invMaster.CustName.String,
		CustAdd:     invMaster.CustAdd.String,
		CustMobile:  invMaster.CustMobile.String,
		CustGSTNo:   invMaster.CustGstNo.String,
		NoOfPpl:     int(invMaster.NoOfPpl),
		Disc:        invMaster.DiscountPercentage.Float64,
		DiscCodeID:  int(invMaster.InvDiscCodeId.Int64),
		DiscType:    int(invMaster.InvDiscType.Int64),
		InvNCV:      int(invMaster.InvNcv),
		TotalAmt:    fmt.Sprintf("%.2f", invMaster.ItemTotalAmt.Float64),
		InvDisc:     fmt.Sprintf("%.2f", invMaster.InvDisc.Float64),
		InvStatus:   int(invMaster.InvStatus),
		AmtBfTax:    fmt.Sprintf("%.2f", invMaster.InvAmtBfTax.Float64),
		InvTaxAmt:   fmt.Sprintf("%.2f", invMaster.InvTaxAmt.Float64),
		RndOff:      fmt.Sprintf("%.2f", invMaster.RoundOff.Float64),
		InvAmt:      fmt.Sprintf("%.2f", invMaster.InvTotalAmt.Float64),
		RcptAmt:     fmt.Sprintf("%.2f", invMaster.RcptAmt.Float64), // assuming RcptAmt is the total amount
		RcptDetails: invMaster.Receipt.String,
		PymtRcvdBy:  int(invMaster.PymtRcvdById.Int64),
		PymtStatus:  int(invMaster.PymtStatus),
		PreOrderId:  utils.NullToStr(invMaster.PreOrderId),
		CrBy:        int(invMaster.CreatedBy),
		CrAt:        invMaster.CreatedAt,
		Tot:         "", // assuming Tot is some total that needs to be calculated
		KOT:         make([]config.KOTItem, 0),
	}

	for _, kot := range kotList {
		for _, item := range kot.Item {
			if item.SoftDelete == 0 {
				SoftDeleteAt := ""
				if item.SoftDeleteAt.Valid {
					SoftDeleteAt = item.SoftDeleteAt.String
				}
				inv.KOT = append(inv.KOT, config.KOTItem{
					KOTInstance:    kot.OrderInstance,
					ItemID:         item.ItemId,
					ItemName:       item.ItemName,
					ItemPrice:      item.ItemPrice,
					ItemQty:        item.ItemQty,
					KOTNCV:         item.KotNcv,
					ItemDiscType:   item.ItemDiscType,
					ItemDiscPct:    item.ItemDiscPct,
					ItemDiscAmt:    item.ItemDiscAmt,
					SoftDelete:     0,
					SoftDeleteAt:   SoftDeleteAt,
					CrAt:           kot.CreatedAt.String,
					IsDelivered:    item.IsDelivered,
					EstServiceTime: item.EstServiceTime,
					DeliveredAt:    utils.ToInt(utils.NullToInt64(item.DeliveredAt)),
					DeliveredBy:    utils.ToInt(utils.NullToInt64(item.DeliveredBy)),
				})
			}
		}
	}

	invJSON, err := json.Marshal(inv)
	if err != nil {
		log.Println("Error marshalling invoice:", err)
		return "", err
	}

	return string(invJSON), nil
}
