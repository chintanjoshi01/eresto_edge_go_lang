package config

type KOTItem struct {
	KOTInstance    int     `json:"kot_instance"`
	ItemID         int     `json:"item_id"`
	ItemName       string  `json:"item_name"`
	ItemPrice      float64 `json:"item_price"`
	ItemQty        int     `json:"item_qty"`
	KOTNCV         int     `json:"kot_ncv"`
	ItemDiscType   int     `json:"item_disc_type"`
	ItemDiscPct    float64 `json:"item_disc_pct"`
	ItemDiscAmt    float64 `json:"item_disc_amt"`
	SoftDelete     int     `json:"soft_delete"`
	SoftDeleteAt   string  `json:"soft_delete_at"`
	SoftDeleteBy   string  `json:"soft_delete_by"`
	CrAt           string  `json:"cr_at"`
	IsDelivered    int     `json:"isd"`
	EstServiceTime int     `json:"est"`
	DeliveredAt    int     `json:"dtd"`
	DeliveredBy    int     `json:"dlvr_by"`
}

type Invoice struct {
	InvNo       string    `json:"inv_no"`
	InvSrNo     int       `json:"inv_sr_no"`
	InvTmplID   int       `json:"inv_tmpl_id"`
	Invoicing   int       `json:"invoicing"`
	InvDate     string    `json:"inv_date"`
	OmsDate     string    `json:"oms_date"`
	OmsDateId   int       `json:"oms_date_id"`
	OrderType   int       `json:"order_type"`
	TabID       int       `json:"tab_id"`
	TabLabel    string    `json:"tab_label"`
	CustName    string    `json:"cust_name"`
	CustAdd     string    `json:"cust_add"`
	CustMobile  string    `json:"cust_mobile"`
	CustGSTNo   string    `json:"cust_gst_no"`
	NoOfPpl     int       `json:"no_of_ppl"`
	Disc        float64   `json:"disc"`
	DiscCodeID  int       `json:"disc_code_id"`
	DiscType    int       `json:"disc_type"`
	InvNCV      int       `json:"inv_ncv"`
	TotalAmt    string    `json:"total_amt"`
	InvDisc     string    `json:"inv_disc"`
	InvStatus   int       `json:"inv_status"`
	AmtBfTax    string    `json:"amt_bf_tax"`
	InvTaxAmt   string    `json:"inv_tax_amt"`
	RndOff      string    `json:"rnd_off"`
	InvAmt      string    `json:"inv_amt"`
	RcptAmt     string    `json:"rcpt_amt"`
	RcptDetails string    `json:"rcpt_details"`
	PymtRcvdBy  int       `json:"pymt_rcvd_by"`
	PymtStatus  int       `json:"pymt_status"`
	PreOrderId  string    `json:"pre_order_id"`
	CrBy        int       `json:"cr_by"`
	CrAt        string    `json:"cr_at"`
	Tot         string    `json:"tot"`
	KOT         []KOTItem `json:"kot"`
}
