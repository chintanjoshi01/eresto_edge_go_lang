package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"reflect"
	"syscall"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"eresto_pos/backend/api"
	"eresto_pos/backend/config"
	"eresto_pos/backend/controllers"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/print_pdf"
	"eresto_pos/backend/server"
	"eresto_pos/backend/services"
	"eresto_pos/backend/utils"
)

var appInstance *App

type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	appInstance = a
}

func (a *App) Shutdown(ctx context.Context) {

	log.Println("Application is shutting down, database connection closed.")

	server.NotifyCaptainsOfLogoutUpdate(database.DB)

	server.StopWebSocketServer()

	appInstance = nil
	runtime.EventsEmit(ctx, "appShutdown", "Application is shutting down")
	log.Println("Event 'appShutdown' emitted with message: Application is shutting down")

	database.CloseDB()

	cmd := exec.Command("cmd", "/C", "cls")
	sa := &syscall.SysProcAttr{}
	v := reflect.ValueOf(sa).Elem()
	if f := v.FieldByName("HideWindow"); f.IsValid() && f.CanSet() && f.Kind() == reflect.Bool {
		f.SetBool(true)
	}
	cmd.SysProcAttr = sa
	cmd.Stdout = os.Stdout
	_ = cmd.Run()
	os.Exit(0)
}

// ErestoLogin is a method to handle login requests
func (a *App) ErestoLogin(username, password string) config.SendResponse {
	response := controllers.LoginProcess(username, password)
	config.IsLogin = false
	if !response.Success {
		log.Println("LOGIN TIME ERROR: ", response.GetError(), response.Message)
	} else {
		config.IsLogin = true

		restoProfile, err := models.GetRestoProfileById(database.DB, config.RestoId)
		if err != nil {
			log.Println("Error fetching resto profile:", err)
			response.Message = "Error fetching resto profile: " + err.Error()
		} else {
			config.RestoName = restoProfile.RestoName
		}

		user, err := models.GetUserInfos(database.DB)
		if err == nil {
			log.Printf("ERROR: GetUserInfos in ErestoLogin time : %v", err)
			config.UserId = user.UserId
			config.UserShortName = user.ShortName
			config.UPIQRCIMGPath = user.UPIQRC.String
		}

		imei := utils.GetDeviceId()

		response.Data["resto_name"] = config.RestoName
		response.Data["imei"] = imei
		response.Data["api_base_path"] = config.AppConfigInstance.APIBaseURL

	}

	return response
}

func (a *App) CheckUpdateVersion() config.SendResponse {

	if config.AppVersionResponse != nil {
		return config.SendResponse{Success: true, Data: config.AppVersionResponse, Message: "App version response", Error: nil}
	}

	return config.SendResponse{Success: false, Data: nil, Message: "No valid app version response found", Error: nil}
}

func (a *App) LastSyncDecline() config.SendResponse {
	err := controllers.ClearPendingInvoices()
	if err != nil {
		log.Printf("ERROR: ClearPendingInvoices in LastSyncDecline time : %v", err)
		return config.SendResponse{Success: true, Data: nil, Message: "Error Occure: " + err.Error(), Error: err}
	}
	return config.SendResponse{Success: true, Message: "Last pending invoice and orders cleared successfully."}
}

func (a *App) LastSyncRestore() config.SendResponse {
	msg, err := controllers.SyncInvoices(database.DB)
	if err != nil {
		log.Printf("ERROR: SyncInvoices in LastSyncRestore time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}
	return config.SendResponse{Success: true, Message: msg}
}

func (a *App) SyncCaptain() config.SendResponse {

	log.Println("Starting captain data sync...")

	err := api.GetUsers()
	if err != nil {
		log.Printf("failed to fetch users api: %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	if err := models.TruncateTables(database.DB, []string{"users"}); err != nil {
		log.Printf("failed to truncate captain_master and users tables: %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	if err := models.StoreUsers(database.DB, api.UsersData); err != nil {
		log.Printf("failed to store users data in database: %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	return config.SendResponse{Success: true, Message: "Captain data synced successfully."}
}

func (a *App) CheckLogout() config.SendResponse {
	pendingData, err := models.CountLocalPendingData(database.DB)
	if err != nil {
		log.Printf("ERROR: CountLocalPendingData in CheckLogout time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	pendingSyncInvCount, err := models.CountPendingSyncInvoices(database.DB)
	if err != nil {
		log.Printf("ERROR: CountPendingSyncInvoices in CheckLogout time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"pending_invoices":      pendingData.PendingCollectionCount,
		"pending_tables":        pendingData.RunningInvoicesCount,
		"pending_sync_invoices": pendingSyncInvCount,
	}
	return config.SendResponse{Success: true, Data: data, Message: ""}
}

func (a *App) ErestoLogout() config.SendResponse {
	log.Println("User logged out, notifying captains and closing connections...")
	server.NotifyCaptainsOfLogoutUpdate(database.DB)

	if config.POSID != 0 {
		api.Logout(config.POSID)
	}

	server.StopWebSocketServer()

	log.Println("All client connections closed and user logged out.")
	return config.SendResponse{Success: true, Message: "User logged out successfully"}
}

// Exposed to JS
func (p *App) GetTables() config.SendResponse {
	if database.DB == nil {
		err := database.InitDB(config.DBconfigInstance.DbPath)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Message: "Failed to initialize database", Error: err}
		}
	}

	tables, err := models.GetTablesJSON(database.DB)
	if err != nil {
		log.Printf("ERROR: GetTablesJSON in GetTables time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Error: err}
	}

	data := map[string]interface{}{
		"tables": tables,
	}
	return config.SendResponse{Success: true, Data: data, Error: nil}
}

func (p *App) GetSections() config.SendResponse {
	if database.DB == nil {
		err := database.InitDB(config.DBconfigInstance.DbPath)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Message: "Failed to initialize database", Error: err}
		}
	}

	sections, err := models.GetTableSectionsJSON(database.DB)
	if err != nil {
		log.Printf("ERROR: GetTableSectionsJSON in GetSections time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Error: err}
	}

	data := map[string]interface{}{
		"sections": sections,
	}
	return config.SendResponse{Success: true, Data: data, Error: nil}
}

func (p *App) GetPOSInitData() config.SendResponse {
	if database.DB == nil {
		err := database.InitDB(config.DBconfigInstance.DbPath)
		if err != nil {
			log.Println("Error initializing database:", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}
	}

	// Fetch sections
	sections, err := models.GetTableSectionsJSON(database.DB)
	if err != nil {
		log.Println("Error fetching sections:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	// Fetch invoice settings
	InvSettings, err := models.GetInvoiceSettingsJSON(database.DB)
	if err != nil {
		log.Println("Error fetching invoice settings:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	// Fetch invoice templates
	InvTemplates, err := models.GetInvoiceTemplatesJSON(database.DB)
	if err != nil {
		log.Println("Error fetching invoice templates:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	RestoPrinterSettings, err := models.LoadPrinterSettings(database.DB)
	if err != nil {
		log.Println("Error fetching RestoPrinterSettings:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	RcptChanels, err := models.GetRcptChannelsJSON(database.DB)
	if err != nil {
		log.Println("Error fetching receipt channels:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	UserInfo, err := models.GetUserInfosJSON(database.DB)
	if err != nil {
		log.Println("Error fetching user info:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	// Fetch menus
	Menus, err := models.GetOMSMenuJSON(database.DB)
	if err != nil {
		log.Println("Error fetching menus:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	// Fetch the default invoice template
	DefaultInvoiceTempl, err := models.GetDefaultInvoiceTemplate(database.DB)
	if err != nil {
		log.Println("Error fetching default invoice template:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	DefaultInvoiceTemplJSON, err := utils.StructToJson(DefaultInvoiceTempl)
	if err != nil {
		log.Println("Error marshalling invoice:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	// Fetch active coupons
	ActiveCoupons, err := models.GetActiveCouponsJSON(database.DB)
	if err != nil {
		log.Println("Error fetching active coupons:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	printerNames, err := print_pdf.GetListOfInstalledPrinters()
	if err != nil {
		log.Println("Error in getting list of installed printers: ", err)
	}

	data := map[string]interface{}{
		"sections":               sections,
		"menus":                  Menus,
		"invoiceTemplates":       InvTemplates,
		"invoiceSettings":        InvSettings,
		"defaultInvoiceTemplate": string(DefaultInvoiceTemplJSON),
		"restoPrinterSettings":   RestoPrinterSettings,
		"receiptChannels":        RcptChanels,
		"userInfo":               UserInfo,
		"promoCodes":             ActiveCoupons,
		"printerNames":           printerNames,
	}
	//log.Println("POS Init data fetched successfully.", data)

	return config.SendResponse{Success: true, Data: data, Error: nil}
}

func (p *App) UpdateAppMode(modeStatus int) config.SendResponse {
	if config.Hasnet {
		switch modeStatus {
		case 1:
			config.AppModeStatus = 1 // Offline mode
		case 0:
			config.AppModeStatus = 0 // Online mode
		default:
			return config.SendResponse{Success: false, Data: nil, Message: "Invalid mode status. Internet is Available", Error: fmt.Errorf("invalid mode status. Internet is Available: %d", modeStatus)}
		}
	} else {
		if modeStatus == 2 {
			config.AppModeStatus = 2 // Force Offline mode
		} else {
			return config.SendResponse{Success: false, Data: nil, Message: "Invalid mode status. Internet is Not Available", Error: fmt.Errorf("invalid mode status. Internet is Not Available: %d", modeStatus)}
		}
	}
	return config.SendResponse{Success: true, Data: map[string]interface{}{"app_mode": config.AppModeStatus, "has_net": config.Hasnet, "show_internet_gone_alert": config.ShowInternetGoneAlert, "show_internet_on_alert": config.ShowInternetOnAlert}, Message: "App mode Updated successfully", Error: nil}
}

func (p *App) GetAppMode() config.SendResponse {

	services.CheckOnlineStatus()

	return config.SendResponse{Success: true, Data: map[string]interface{}{"app_mode": config.AppModeStatus, "has_net": config.Hasnet, "show_internet_gone_alert": config.ShowInternetGoneAlert, "show_internet_on_alert": config.ShowInternetOnAlert}, Message: "Get App mode successfully", Error: nil}
}

func (p *App) GetDashReports() config.SendResponse {
	invoiceSummary, err := models.GetInvoiceSummary(database.DB)
	if err != nil {
		log.Printf("ERROR: GetInvoiceSummary in GetDashReports time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	rcptSummary, err := models.GetReceiptSummary(database.DB)
	if err != nil {
		log.Printf("ERROR: GetReceiptSummary in GetDashReports time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	return config.SendResponse{Success: true, Data: map[string]interface{}{"summary": invoiceSummary, "rcpt": rcptSummary}, Message: "SuccessFully Fetch Invoice Summary", Error: nil}
}

// This method will be available in JS as app.SubmitKot
func (a *App) SubmitKot(req controllers.SubmitKotRequest, forcePrint int) config.SendResponse {
	kotId, err := controllers.SubmitKot(database.DB, req)
	if err != nil {
		log.Printf("ERROR: SubmitKot in SubmitKot time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	print_pdf.PrintKOT(database.DB, kotId, forcePrint == 1, forcePrint != 2)

	server.NotifyCaptainsOfTableUpdate(database.DB)
	server.NotifyCaptainsOfKitchenItemUpdate(database.DB)

	return config.SendResponse{Success: true, Data: map[string]interface{}{"kot_id": kotId}, Message: "SuccessFully Submit Kot", Error: nil}
}

func (a *App) GetInvoiceByTableId(tableId int) config.SendResponse {
	table, err := models.GetTableByID(database.DB, tableId)
	if err != nil {
		log.Println("Error GetTableByID: ", err.Error(), err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}
	invId := table.InvId

	invoiceDetails, err := models.GetInvoiceByID(database.DB, invId)
	if err != nil {
		log.Println("Error GetInvoiceByID: ", err.Error(), err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	kotDetails, err := models.GetKotsByInvId(database.DB, invId, false)
	if err != nil {
		log.Println("Error GetKotsByInvId: ", err.Error(), err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	jsonInvoiceDetails, err := database.StructToMap(&invoiceDetails)
	if err != nil {
		log.Printf("ERROR: StructToMap in GetInvoiceByTableId time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	jsonKotDetails, err := database.StructsToMapArray(kotDetails)
	if err != nil {
		log.Printf("ERROR: StructsToMapArray in GetInvoiceByTableId time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"invoice_details": jsonInvoiceDetails,
		"kot_instance":    jsonKotDetails,
	}
	return config.SendResponse{Success: true, Data: data, Message: "Successfully Get Invoice", Error: nil}

}

func (a *App) GetInvoiceByInvId(invId int) config.SendResponse {

	invoiceDetails, err := models.GetInvoiceByID(database.DB, invId)
	if err != nil {
		log.Println("Error GetInvoiceByID: ", err.Error(), err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	kotDetails, err := models.GetKotsByInvId(database.DB, invId, false)
	if err != nil {
		log.Println("Error GetKotsByInvId: ", err.Error(), err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	jsonInvoiceDetails, err := database.StructToMap(&invoiceDetails)
	if err != nil {
		log.Printf("ERROR: StructToMap in GetInvoiceByInvId time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	jsonKotDetails, err := database.StructsToMapArray(kotDetails)
	if err != nil {
		log.Printf("ERROR: StructsToMapArray in GetInvoiceByInvId time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"invoice_details": jsonInvoiceDetails,
		"kot_instance":    jsonKotDetails,
	}
	return config.SendResponse{Success: true, Data: data, Message: "Successfully Get Invoice", Error: nil}

}

func (a *App) UpdateInvoiceRcpt(invId int, rcptData []models.RcptDetail) config.SendResponse {
	err := controllers.UpdateInvoiceRcpt(database.DB, invId, rcptData)
	if err != nil {
		log.Printf("ERROR: UpdateInvoiceRcpt in UpdateInvoiceRcpt time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	server.NotifyCaptainsOfTableUpdate(database.DB)
	return config.SendResponse{Success: true, Data: nil, Message: "Successfully Updated Payment", Error: nil}
}

func (a *App) DeleteKot(invId int, kotId int) config.SendResponse {
	err := models.SoftDeleteKot(database.DB, invId, kotId)
	if err != nil {
		log.Printf("ERROR: SoftDeleteKot in DeleteKot time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	print_pdf.PrintKOT(database.DB, kotId, false, true)

	kotDetails, err := models.GetKotsByInvId(database.DB, invId, false)
	if err != nil {
		log.Println("Error GetKotsByInvId: ", err.Error(), err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	kotCount := len(kotDetails)
	if kotCount == 0 {
		err = models.DeleteInvoice(database.DB, invId)
		if err != nil {
			log.Printf("ERROR: DeleteInvoice in DeleteKot time : %v", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}

		err = models.UpdateTableStatusByInvId(database.DB, invId, 1)
		if err != nil {
			log.Printf("ERROR: UpdateTableStatusByInvId in DeleteKot time : %v", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}
	} else {
		err = models.CalculateInvoice(database.DB, invId)
		if err != nil {
			log.Println("Failed to calculate invoice after KOT deletion: ", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}
	}

	server.NotifyCaptainsOfTableUpdate(database.DB)
	server.NotifyCaptainsOfKitchenItemUpdate(database.DB)

	return config.SendResponse{Success: true, Data: map[string]interface{}{"count_kots": kotCount}, Message: "Successfully Delete Kot", Error: nil}
}

func (a *App) MoveKot(invId int, kotInstanceId string, moveFromTableId int, moveToTableId int) config.SendResponse {
	err := models.MoveKot(database.DB, invId, kotInstanceId, moveFromTableId, moveToTableId)
	if err != nil {
		log.Println("ERROR: MoveKot Time Error invId:", invId, kotInstanceId, moveFromTableId, " | Error Details -> ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	server.NotifyCaptainsOfTableUpdate(database.DB)

	return config.SendResponse{Success: true, Data: nil, Message: "Successfully Move Kot", Error: nil}
}

func (a *App) EditKot(kotId int, kotItems []models.OrderItem, forcePrint int) config.SendResponse {
	err := controllers.EditKot(database.DB, kotId, kotItems, 0)
	if err != nil {
		log.Println("ERROR: EditKot Time Error kotId:", kotId, " | Error Details -> ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	print_pdf.PrintKOT(database.DB, kotId, forcePrint == 1, forcePrint != 2)

	server.NotifyCaptainsOfTableUpdate(database.DB)
	server.NotifyCaptainsOfKitchenItemUpdate(database.DB)

	return config.SendResponse{Success: true, Data: nil, Message: "SuccessFully Updated Kot", Error: nil}
}

func (a *App) UpdateInvoice(req controllers.SubmitInvoiceRequest, forcePrint int) config.SendResponse {
	invId, err := controllers.UpdateInvoice(database.DB, req, forcePrint == 1, forcePrint != 2)
	if err != nil {
		log.Printf("ERROR: UpdateInvoice in UpdateInvoice time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	server.NotifyCaptainsOfKitchenItemUpdate(database.DB)

	return config.SendResponse{Success: true, Data: map[string]interface{}{"invoice_id": invId}, Message: "SuccessFully Updated Kot", Error: nil}
}

func (a *App) GenerateInvoice(req controllers.GenerateInvoiceRequest, isdt, forcePrint int) config.SendResponse {
	if isdt == 1 {
		if PendingKotItems, err := models.CheckPendingDeliveryKots(database.DB, req.OrderDetails.InvId); err != nil {
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		} else if len(PendingKotItems) > 0 {
			return config.SendResponse{Success: false, Data: map[string]interface{}{"pending_items": PendingKotItems}, Message: "Pending KOT items found", Error: nil}
		}
	}

	invId, err := controllers.GenerateInvoice(req, forcePrint == 1, forcePrint != 2)
	if err != nil {
		log.Printf("ERROR: GenerateInvoice in GenerateInvoice time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	server.NotifyCaptainsOfTableUpdate(database.DB)

	return config.SendResponse{Success: true, Data: map[string]interface{}{"inv_id": invId}, Message: "SuccessFully Created Invoice", Error: nil}
}

func (a *App) MoveTable(srcTableId int, desTableId int, currentInvId int) config.SendResponse {
	err := controllers.MoveTable(database.DB, srcTableId, desTableId, currentInvId)
	if err != nil {
		log.Printf("ERROR: MoveTable in MoveTable time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	server.NotifyCaptainsOfTableUpdate(database.DB)

	return config.SendResponse{Success: true, Data: nil, Message: "SuccessFully Move Table", Error: nil}
}

func (a *App) SubmitInvoice(req controllers.SubmitInvoiceRequest, forcePrint int) config.SendResponse {
	invId, err := controllers.SubmitInvoice(database.DB, req, forcePrint == 1, forcePrint != 2)
	if err != nil {
		log.Printf("ERROR: SubmitInvoice in SubmitInvoice time : %v", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	server.NotifyCaptainsOfKitchenItemUpdate(database.DB)

	return config.SendResponse{Success: true, Data: map[string]interface{}{"invoice_id": invId}, Message: "SuccessFully Submit Invoice", Error: nil}
}

func (a *App) SyncInvoices() config.SendResponse {
	msg, err := controllers.SyncInvoices(database.DB)
	if err != nil {
		log.Println("ERROR: SyncInvoices time in SyncInvoices: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}
	server.NotifyCaptainsOfTableUpdate(database.DB)
	return config.SendResponse{Success: true, Data: nil, Message: msg, Error: nil}
}

func (a *App) GetCaptainList() config.SendResponse {
	userInfos, err := models.GetUserInfos(database.DB)
	if err != nil {
		log.Printf("ERROR: GetUserInfos in GetCaptainList time : %v", err)
	}

	if userInfos.NoOfCaptains == 0 && (userInfos.Isdt == 0 || (userInfos.Isdt == 1 && userInfos.NoOfKds == 0)) {
		log.Println("WARNING: No Permission Captain App And Kitchen KDS this resturant.", err)
		return config.SendResponse{Success: true, Data: map[string]interface{}{"is_access": false}, Message: "No Permission Captain App And Kitchen KDS this resturant."}
	} else {
		captainList, err := controllers.GetCaptainList()
		if err != nil {
			log.Println("Get Captain List time Error: ", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}
		jsonCaptainList, err := database.StructsToMapArray(captainList)
		if err != nil {
			log.Println("Get Captain List to StructsToMapArray time Error: ", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}

		return config.SendResponse{Success: true, Data: map[string]interface{}{"is_access": true, "captain_list": jsonCaptainList}, Message: "SuccessFully Get Capption List", Error: nil}
	}

}

func (a *App) GetCaptainDetails(userId int) config.SendResponse {
	captainDetails, err := controllers.GetCaptainDetails(userId)
	if err != nil {
		log.Println("ERROR: GetCaptainDetails in GetCaptainDetails: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}
	jsonCaptainDetails, err := database.StructToMap(captainDetails)
	if err != nil {
		log.Println("ERROR: StructToMap in GetCaptainDetails: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	a.startSocket()
	return config.SendResponse{Success: true, Data: map[string]interface{}{"captain": jsonCaptainDetails}, Message: "SuccessFully Get Capption Details", Error: nil}

}

func (a *App) DisconnectCaptain(userId int) config.SendResponse {
	/* err := models.DisconnectCaptain(database.DB, userId)
	if err != nil {
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	} */
	err := server.CloseClientConnectionByUserID(userId)
	if err != nil {
		log.Println("ERROR: CloseClientConnectionByUserID in DisconnectCaptain: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	a.SendToFrontend("8", map[string]interface{}{"user_id": userId})
	return config.SendResponse{Success: true, Data: nil, Message: "SuccessFully Disconnected Captain", Error: nil}

}

func (a *App) SendToFrontend(event string, payload interface{}) {
	if a.ctx == nil {
		log.Println("Wails context not initialized")
		return
	}
	runtime.EventsEmit(a.ctx, event, payload)
}

func (a *App) FreeTable(tableId int) config.SendResponse {
	if err := controllers.FreeTableNUploadInv(database.DB, tableId); err != nil {
		log.Println("ERROR: FreeTableNUploadInv in FreeTable: ", err)
		return config.SendResponse{
			Success: false,
			Message: err.Error(),
			Error:   err,
		}
	}

	server.NotifyCaptainsOfTableUpdate(database.DB)

	return config.SendResponse{
		Success: true,
		Message: "Successfully Free Table",
	}
}

func (a *App) ReserverdTable(tableId int, status int) config.SendResponse {

	if status != 1 && status != 4 {
		return config.SendResponse{
			Success: false,
			Message: "Invalid table status. Allowed values: 1 (Free), 4 (Reserved)",
		}
	}

	if err := models.UpdateTableStatus(database.DB, tableId, status); err != nil {
		log.Println("ERROR: UpdateTableStatus in ReserverdTable: ", err)
		return config.SendResponse{
			Success: false,
			Message: err.Error(),
			Error:   err,
		}
	}

	msg := "Successfully Reserved Table"
	if status == 1 {
		msg = "Successfully Freed Table"
	}

	server.NotifyCaptainsOfTableUpdate(database.DB)

	return config.SendResponse{
		Success: true,
		Message: msg,
	}
}

func (a *App) ChangeRunningTable(tableId int) config.SendResponse {
	table, err := models.GetTableByID(database.DB, tableId)
	if err != nil {
		log.Println("ERROR: GetTableByID in ChangeRunningTable: ", err)
		return config.SendResponse{
			Success: false,
			Message: err.Error(),
			Error:   err,
		}
	}
	if table.TabStatus == 3 {
		if err := models.UpdateTableStatus(database.DB, tableId, 2); err != nil {
			log.Println("ERROR: UpdateTableStatus in ChangeRunningTable: ", err)
			return config.SendResponse{
				Success: false,
				Message: err.Error(),
				Error:   err,
			}
		}

		server.NotifyCaptainsOfTableUpdate(database.DB)

		return config.SendResponse{
			Success: true,
			Message: "Successfully Closed Table to Running Table",
		}
	} else {
		return config.SendResponse{
			Success: false,
			Message: "Table is not Closed",
		}
	}
}

func (a *App) ClosedTable(tableId int) config.SendResponse {
	table, err := models.GetTableByID(database.DB, tableId)
	if err != nil {
		log.Println("ERROR: GetTableByID in ClosedTable: ", err)
		return config.SendResponse{
			Success: false,
			Message: err.Error(),
			Error:   err,
		}
	}
	if table.TabStatus == 2 {
		if err := models.UpdateTableStatus(database.DB, tableId, 3); err != nil {
			log.Println("ERROR: UpdateTableStatus in ClosedTable: ", err)
			return config.SendResponse{
				Success: false,
				Message: err.Error(),
				Error:   err,
			}
		}

		server.NotifyCaptainsOfTableUpdate(database.DB)

		return config.SendResponse{
			Success: true,
			Message: "Successfully Closed Table.",
		}
	} else {
		return config.SendResponse{
			Success: false,
			Message: "Table is not Running.",
		}
	}
}

func (a *App) PrintKot(kotId int) config.SendResponse {
	err := print_pdf.PrintKOT(database.DB, kotId, true, true)
	if err != nil {
		log.Println("ERROR: PrintKOT time: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	return config.SendResponse{
		Success: true,
		Message: "Successfully Print Kot",
	}
}

func (a *App) PrintInvoice(invId int, isOnlineInvoice bool) config.SendResponse {

	if isOnlineInvoice {
		err := print_pdf.PrintOnlineInvoice(database.DB, invId, true, true)
		if err != nil {
			log.Println("ERROR: PrintOnlineInvoice in PrintInvoice: ", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}
	} else {
		err := print_pdf.PrintInvoice(database.DB, invId, true, true)
		if err != nil {
			log.Println("ERROR: PrintInvoice in PrintInvoice: ", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}
	}

	return config.SendResponse{
		Success: true,
		Message: "Successfully Print Invoice",
	}
}

func (a *App) GetPrinterSettings() config.SendResponse {
	printerSettings, err := models.LoadPrinterSettings(database.DB)
	if err != nil {
		log.Println("ERROR: LoadPrinterSettings in GetPrinterSettings: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	jsonPrinterSettings, err := database.StructToMap(printerSettings)
	if err != nil {
		log.Println("ERROR: StructToMap in GetPrinterSettings: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	printerNames, err := print_pdf.GetListOfInstalledPrinters()
	if err != nil {
		log.Println("Error in geting list of installed printers: ", err)
	}

	return config.SendResponse{
		Success: true,
		Data:    map[string]interface{}{"printers": printerNames, "printer_settings": jsonPrinterSettings},
		Message: "Successfully Get Printer Settings",
	}
}

func (a *App) SavePrinterSettings(settings models.PrinterSettings) config.SendResponse {

	err := models.SavePrinterSettings(database.DB, settings)
	if err != nil {
		log.Println("ERROR: SavePrinterSettings in SavePrinterSettings: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	printerSettings, err := models.LoadPrinterSettings(database.DB)
	if err != nil {
		log.Println("ERROR: LoadPrinterSettings in SavePrinterSettings: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	return config.SendResponse{
		Success: true,
		Data:    map[string]interface{}{"printer_settings": printerSettings},
		Message: "Successfully Saved Printer Settings",
	}
}

func (p *App) GetPOSDeviceList() config.SendResponse {
	if database.DB == nil {
		err := database.InitDB(config.DBconfigInstance.DbPath)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Message: "Failed to initialize database", Error: err}
		}
	}

	posDevices, err := models.GetPosDevices(database.DB)
	if err != nil {
		log.Println("ERROR: GetPosDevices in GetPOSDeviceList: ", err)
		return config.SendResponse{Success: false, Data: nil, Error: err}
	}

	jsonPosDevices, err := database.StructsToMapArray(posDevices)
	if err != nil {
		log.Println("ERROR: StructsToMapArray in GetPOSDeviceList: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"pos_devices": jsonPosDevices,
	}
	return config.SendResponse{Success: true, Data: data, Error: nil}
}

func (p *App) GetInvoiceSettings() config.SendResponse {
	if database.DB == nil {
		err := database.InitDB(config.DBconfigInstance.DbPath)
		if err != nil {
			return config.SendResponse{Success: false, Data: nil, Message: "Failed to initialize database", Error: err}
		}
	}

	InvSettings, err := models.GetInvoiceSettingsJSON(database.DB)
	if err != nil {
		log.Println("err in get time GetInvoiceSettingsJSON :", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	InvTemplates, err := models.GetInvoiceTemplatesJSON(database.DB)
	if err != nil {
		log.Println("err in get time InvTemplates JSON :", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"inv_settings": InvSettings,
		"inv_tmpl":     InvTemplates,
	}
	return config.SendResponse{Success: true, Data: data, Error: nil}
}

func (p *App) ReloadPOSData(refreshMode int) config.SendResponse {

	if refreshMode == 0 || refreshMode == 2 {
		if err := api.Get_pos_devices(); err != nil {
			log.Println("Get_pos_devices err:", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}

		if err := models.StorePOSDevicesInDatabase(database.DB, api.PosDevicesData); err != nil {
			log.Printf("failed to store pos_devices data in database: %v\n", err)
		}
	}

	if refreshMode == 1 || refreshMode == 2 {
		if err := api.Get_Login_Sync_Data("invoice_settings"); err != nil {
			log.Println("Get_Login_Sync_Data err:", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}

		if err := models.StoreInoviceSettingsinDB(database.DB, api.LoginSyncData); err != nil {
			log.Printf("failed to store data in database: %v\n", err)
			return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
		}
	}

	return config.SendResponse{Success: true, Data: nil, Error: nil}
}

func (p *App) GetInvoiceList(filterType int, rcptAccId int) config.SendResponse {

	invocies, err := models.GetInvoiceList(database.DB, filterType, rcptAccId)
	if err != nil {
		log.Printf("failed to store data in database: %v\n", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"invoices": invocies,
	}
	return config.SendResponse{Success: true, Data: data, Error: nil}
}

func (a *App) CheckPendingInvoices() config.SendResponse {
	pendingData, err := models.CountLocalPendingData(database.DB)
	if err != nil {
		log.Println("ERROR: CountLocalPendingData err:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	pendingSyncInvCount, err := models.CountPendingSyncInvoices(database.DB)
	if err != nil {
		log.Println("ERROR: CountPendingSyncInvoices err:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"pending_invoices":      pendingData.PendingCollectionCount,
		"pending_tables":        pendingData.RunningInvoicesCount,
		"pending_sync_invoices": pendingSyncInvCount,
	}
	return config.SendResponse{Success: true, Data: data, Message: ""}
}

func (a *App) CheckDayEnd() config.SendResponse {
	pendingData, err := models.CountLocalPendingData(database.DB)
	if err != nil {
		log.Println("ERROR: CountLocalPendingData err in CheckDayEnd:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	pendingSyncInvCount, err := models.CountPendingSyncInvoices(database.DB)
	if err != nil {
		log.Println("ERROR: CountPendingSyncInvoices err in CheckDayEnd:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"pending_invoices":      pendingData.PendingCollectionCount,
		"pending_tables":        pendingData.RunningInvoicesCount,
		"pending_sync_invoices": pendingSyncInvCount,
	}
	return config.SendResponse{Success: true, Data: data, Message: ""}
}

func (a *App) PendingKitchenKotItems() config.SendResponse {
	pendingKots, err := models.GetKitchenPendingKots(database.DB)
	if err != nil {
		log.Println("ERROR: GetKitchenPendingKots err in PendingKitchenKotItems:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	activeItems, err := models.GetActiveItemsKotWise(database.DB)
	if err != nil {
		log.Println("ERROR: GetActiveItemsKotWise err in PendingKitchenKotItems:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	deliveredItems, err := models.GetKitchenDeliveredItems(database.DB)
	if err != nil {
		log.Println("ERROR: GetKitchenDeliveredItems err in PendingKitchenKotItems:", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}

	data := map[string]interface{}{
		"pending_kots":    pendingKots,
		"active_items":    activeItems,
		"delivered_items": deliveredItems,
	}
	return config.SendResponse{Success: true, Data: data, Message: ""}
}

func (a *App) UpdateDeliveryItemStatus(kotItemIds []int, deliveryStatus int) config.SendResponse {

	user, err := models.GetUserInfo(database.DB)
	if err != nil {
		log.Println("Error fetching user info UpdateDeliveryItemStatus: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Error fetching user info: %v", err), Error: err}
	}

	_, err = models.UpdateKitchenItemStatus(database.DB, kotItemIds, deliveryStatus, user.UserId)
	if err != nil {
		log.Println("Error updating kitchen item status UpdateDeliveryItemStatus: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Error updating kitchen item status: %v", err), Error: err}
	}

	server.NotifyCaptainsOfKitchenItemUpdate(database.DB)

	return config.SendResponse{Success: true, Data: nil, Message: "Successfully updated kitchen item status"}
}

func (a *App) UpdateOMSDate(omsDate string, omsDateId int) config.SendResponse {
	if success, err := models.UpdateOMSDate(database.DB, omsDate, omsDateId); err != nil {
		log.Println("Error updating OMS date UpdateOMSDate: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: fmt.Sprintf("Error updating OMS date: %v", err), Error: err}
	} else if !success {
		log.Println("No rows updated. UpdateOMSDate fun")
		return config.SendResponse{Success: false, Data: nil, Message: "No rows updated", Error: nil}
	}
	return config.SendResponse{Success: true, Data: nil, Message: "Successfully updated OMS date"}
}

// RedirectWeb initiates a secure one-time login to the Laravel web app.
func (a *App) ErestoWebLoginURL() config.SendResponse {
	redirectURL, err := api.GenerateWailsLoginToken()
	if err != nil {
		log.Println("ERROR: GenerateWailsLoginToken in ErestoWebLoginURL: ", err)
		return config.SendResponse{Success: false, Data: nil, Message: err.Error(), Error: err}
	}
	return config.SendResponse{Success: true, Data: map[string]interface{}{"redirect_url": redirectURL}, Message: "Successfully generated web login url"}
}

func (a *App) RetrySocket() config.SendResponse {
	a.startSocket()
	return config.SendResponse{Success: true, Message: "Retry Connect Socket."}
}

func (a *App) startSocket() {
	if !config.StartTCPServer {
		if isNetworkConnected() {
			config.StartTCPServer = true
			go server.StartWebSocketServer(a.SendToFrontend)
		} else {
			log.Println("Error #041 starting WebSocket server: No Wifi Connected.")
			a.SendToFrontend("serverUpdate", map[string]string{
				"action": "E041",
			})
		}
	} else {
		log.Println("Socket Server Already Started...")
	}

}

// GetUPIQRCodeBase64 is a Wails-bound method to get the QR code as a Base64 Data URI.
func (a *App) GetUPIQRCode() config.SendResponse {
	if config.UPIQRCIMGPath == "" {
		log.Println("UPI QR Code image path is not configured.")
	} else {
		UPIQRCodePath := config.UPIQRCIMGPath
		UPIQRCodeBase64String, err := utils.ImageToBase64(UPIQRCodePath, true)
		if err != nil {
			log.Println("Error converting UPI QR code image to Base64: ", UPIQRCodePath, err)
		}
		return config.SendResponse{Success: true, Data: map[string]interface{}{"upi_qrc_url": UPIQRCodeBase64String}, Message: "Successfully Get QRC"}
	}
	return config.SendResponse{Success: false, Message: "Not Found QRC"}
}
