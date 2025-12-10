export namespace config {
	
	export class SendResponse {
	    success: boolean;
	    data?: Record<string, any>;
	    message?: string;
	    error?: any;
	
	    static createFrom(source: any = {}) {
	        return new SendResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.data = source["data"];
	        this.message = source["message"];
	        this.error = source["error"];
	    }
	}

}

export namespace controllers {
	
	export class CustomerDetails {
	    cust_name: string;
	    cust_mobile: string;
	    cust_address: string;
	    no_of_persons: number;
	    cust_gst_no: string;
	
	    static createFrom(source: any = {}) {
	        return new CustomerDetails(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cust_name = source["cust_name"];
	        this.cust_mobile = source["cust_mobile"];
	        this.cust_address = source["cust_address"];
	        this.no_of_persons = source["no_of_persons"];
	        this.cust_gst_no = source["cust_gst_no"];
	    }
	}
	export class GenerateInvoiceRequest {
	    // Go type: struct { InvId int "json:\"inv_id\""; TableID int "json:\"table_id\""; Discount float64 "json:\"disc_val\""; DiscType float64 "json:\"disc_type\""; DiscCodeID float64 "json:\"disc_code_id\""; InvNcv int "json:\"inv_ncv\""; TotalRcptAmount float64 "json:\"total_rcpt_amount\"" }
	    order_details: any;
	    cust_details: CustomerDetails;
	    rcpt_data: models.RcptDetail[];
	
	    static createFrom(source: any = {}) {
	        return new GenerateInvoiceRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order_details = this.convertValues(source["order_details"], Object);
	        this.cust_details = this.convertValues(source["cust_details"], CustomerDetails);
	        this.rcpt_data = this.convertValues(source["rcpt_data"], models.RcptDetail);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SubmitInvoiceRequest {
	    // Go type: struct { OrderID int "json:\"order_id\""; TableID int "json:\"table_id\""; Discount float64 "json:\"disc_val\""; DiscType float64 "json:\"disc_type\""; DiscCodeID float64 "json:\"disc_code_id\""; InvNcv int "json:\"inv_ncv\""; TotalRcptAmount float64 "json:\"total_rcpt_amount\""; PreOrderId string "json:\"pre_order_id\"" }
	    order_details: any;
	    cust_details: CustomerDetails;
	    kot: models.OrderItem[];
	    rcpt_data: models.RcptDetail[];
	
	    static createFrom(source: any = {}) {
	        return new SubmitInvoiceRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order_details = this.convertValues(source["order_details"], Object);
	        this.cust_details = this.convertValues(source["cust_details"], CustomerDetails);
	        this.kot = this.convertValues(source["kot"], models.OrderItem);
	        this.rcpt_data = this.convertValues(source["rcpt_data"], models.RcptDetail);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SubmitKotRequest {
	    // Go type: struct { OrderID int "json:\"order_id\""; TableID int "json:\"table_id\""; TabType int "json:\"tab_type\""; PreOrderId string "json:\"pre_order_id\"" }
	    order_details: any;
	    cust_details: CustomerDetails;
	    kot: models.OrderItem[];
	
	    static createFrom(source: any = {}) {
	        return new SubmitKotRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order_details = this.convertValues(source["order_details"], Object);
	        this.cust_details = this.convertValues(source["cust_details"], CustomerDetails);
	        this.kot = this.convertValues(source["kot"], models.OrderItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace models {
	
	export class OrderItem {
	    id: number;
	    kot_id: number;
	    item_disc_amt: number;
	    item_disc_pct: number;
	    item_disc_type: number;
	    item_id: number;
	    item_name: string;
	    item_price: number;
	    item_qty: number;
	    kit_cat: number;
	    kot_ncv: number;
	    sp_inst: string;
	    is_edited: number;
	    soft_delete: number;
	    soft_delete_at: sql.NullString;
	    soft_delete_by: sql.NullInt64;
	    edited_by: sql.NullInt64;
	    created_at: sql.NullString;
	    created_by: number;
	    updated_at: sql.NullString;
	    updated_by: sql.NullInt64;
	    isd: number;
	    est: number;
	    dtd: sql.NullInt64;
	    dlvr_by: sql.NullInt64;
	
	    static createFrom(source: any = {}) {
	        return new OrderItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kot_id = source["kot_id"];
	        this.item_disc_amt = source["item_disc_amt"];
	        this.item_disc_pct = source["item_disc_pct"];
	        this.item_disc_type = source["item_disc_type"];
	        this.item_id = source["item_id"];
	        this.item_name = source["item_name"];
	        this.item_price = source["item_price"];
	        this.item_qty = source["item_qty"];
	        this.kit_cat = source["kit_cat"];
	        this.kot_ncv = source["kot_ncv"];
	        this.sp_inst = source["sp_inst"];
	        this.is_edited = source["is_edited"];
	        this.soft_delete = source["soft_delete"];
	        this.soft_delete_at = this.convertValues(source["soft_delete_at"], sql.NullString);
	        this.soft_delete_by = this.convertValues(source["soft_delete_by"], sql.NullInt64);
	        this.edited_by = this.convertValues(source["edited_by"], sql.NullInt64);
	        this.created_at = this.convertValues(source["created_at"], sql.NullString);
	        this.created_by = source["created_by"];
	        this.updated_at = this.convertValues(source["updated_at"], sql.NullString);
	        this.updated_by = this.convertValues(source["updated_by"], sql.NullInt64);
	        this.isd = source["isd"];
	        this.est = source["est"];
	        this.dtd = this.convertValues(source["dtd"], sql.NullInt64);
	        this.dlvr_by = this.convertValues(source["dlvr_by"], sql.NullInt64);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PrinterSettings {
	    kot_print_type: number;
	    kot_printer: string;
	    kot_print_option: number;
	    kot_copies: number;
	    invoice_printer: string;
	    invoice_print_size: string;
	    invoice_copies: number;
	    print_kot_enabled: boolean;
	    print_invoice_enabled: boolean;
	    saved_settings: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PrinterSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kot_print_type = source["kot_print_type"];
	        this.kot_printer = source["kot_printer"];
	        this.kot_print_option = source["kot_print_option"];
	        this.kot_copies = source["kot_copies"];
	        this.invoice_printer = source["invoice_printer"];
	        this.invoice_print_size = source["invoice_print_size"];
	        this.invoice_copies = source["invoice_copies"];
	        this.print_kot_enabled = source["print_kot_enabled"];
	        this.print_invoice_enabled = source["print_invoice_enabled"];
	        this.saved_settings = source["saved_settings"];
	    }
	}
	export class RcptDetail {
	    acc_id: number;
	    amt: number;
	
	    static createFrom(source: any = {}) {
	        return new RcptDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.acc_id = source["acc_id"];
	        this.amt = source["amt"];
	    }
	}

}

export namespace sql {
	
	export class NullInt64 {
	    Int64: number;
	    Valid: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NullInt64(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Int64 = source["Int64"];
	        this.Valid = source["Valid"];
	    }
	}
	export class NullString {
	    String: string;
	    Valid: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NullString(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.String = source["String"];
	        this.Valid = source["Valid"];
	    }
	}

}

