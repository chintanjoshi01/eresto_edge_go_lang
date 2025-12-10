import { EventsOn,LogDebug } from "../../wailsjs/runtime";
import { GetAppMode, UpdateAppMode, SyncInvoices, CheckLogout, CheckPendingInvoices, ErestoWebLoginURL, RetrySocket, GetUPIQRCode } from "../../wailsjs/go/main/App.js";

export function init() {

    ApiBasePath = localStorage.getItem('ApiBasePath');
    ApiToken = localStorage.getItem('ApiToken');
    restoName = localStorage.getItem('resto_name') || "";
    $.ajaxSetup({
        headers: {
            'Authorization': `Bearer ${ApiToken}`,
        },
    });

    //$("#incompleteSetupAlert").modal("show");
    $("#resto-name").text(restoName || "");
    $(".user_name").text(localStorage.getItem('user_name') || "");
    
    $(document).off("click", "#logoutBtn").on("click", "#logoutBtn", function(e){  
        //console.log("Click logoutBtn 55");
        CheckLogout().then(result => {
            console.log("Response CheckLogout :", result)
            if (result?.error) {
                Toast.Fire({
                    icon: "error",
                    message: "Logout Failed: " + result.message
                });
                return;
            }
            if (result?.success) {
                const resData = result.data;
                $(".lo-msg").hide();
                if(resData.pending_invoices != 0 || resData.pending_tables != 0) {
                    $(".pen_collection_inv").html(resData.pending_invoices);
                    $(".runing_tables").html(resData.pending_tables);
                    $(".running-lo-msg").show();
                } else if(resData.pending_sync_invoices > 0) {
                    $(".sync-lo-msg").show();
                } else if(config.appModeStatus == 2) {
                    $(".offline-lo-msg").show();
                } else {
                    $(".normal-lo-msg").show();
                }
                $("#logoutConfirmModal").modal('show');
            }
        }).catch(err => {
            alert("Network or internal error: " + (err.message || "Unknown error"));
            console.error(err);
        });
    });

    function retrySocket(){
        window.showLoading(1);
        RetrySocket().then((res) => {
            console.log("RetrySocket Response: ", res);
            /* if(res.success){
                $("#socketErrorAlert").modal('hide');
            } */
        }).catch((err) => {
            $("#socketErrorAlert").modal('hide');
            console.error("Error updating app mode:", err);
        }).finally(() => {
            hideLoading(1);
        });
    }
    window.retrySocket = retrySocket;

    $(document).off("click", "#wifiOn").on("click", "#wifiOn", function (e) {
        e.preventDefault();
        console.log("Network is offline");
        $('#offlineModeAlert').modal({backdrop: 'static', keyboard: false});
    });

    $(document).off("click", ".nav-web, .go-eresto-plus").on("click", ".nav-web, .go-eresto-plus", function (e) {
        e.preventDefault();
        console.log("Start Generate Website eresto");
        window.showLoading(1);
        ErestoWebLoginURL().then((res) => {
            console.log("Redirect Website eresto Response: ", res);
            if(res.success){
                gotoWeb(res.data.redirect_url);
            }
        }).catch((err) => {
            console.error("Error Generate Web Login Url:", err);
            gotoWeb("https://plus.eresto.in/login?error=NOTFUNDGENURL");
        }).finally(() => {
            hideLoading(1);
        });
    });

    function setOfflineMode(){
        window.showLoading(1);
        UpdateAppMode(1).then((res) => {
            LogDebug("UpdateAppMode Wifi off time: "+ JSON.stringify(res))
            console.log("res.data : ", JSON.stringify(res));
            config.appModeStatus = res.data.app_mode;        
            updateNetStatusUI(config.appModeStatus);
        }).catch((err) => {
            console.error("Error updating app mode:", err);
            alert("Error updating app mode. Please try again.");
        }).finally(() => {
            hideLoading(1);
        });
    }
    window.setOfflineMode = setOfflineMode;

    $(document).off("click", "#wifiOff").on("click", "#wifiOff", function (e) {
        e.preventDefault();
        console.log("Network is online");
        CheckPendingInvoices().then(result => {
            console.log("Response Sync Invoice :", result)
            if (result?.error) {
                Toast.Fire({
                    icon: "error",
                    message: "Pending Sync Invoice Failed: " + result.message
                });
                return;
            }
            if (result?.success) {
                const resData = result.data;
                if(resData.pending_invoices != 0 || resData.pending_sync_invoices > 0) {
                    $('#internet_available_alert').modal({backdrop: 'static', keyboard: false});
                } else {
                    updateAppMode(0);
                    Toast.fire({
                        icon: 'success',
                        title: result.message
                    });
                    console.log("Online Mode changed successfully:",);
                }
            }
        }).catch(err => {
            alert("Network or internal error: " + (err.message || "Unknown error"));
            console.error(err);
        });
    });   

    console.log("Document loaded. Fetching app mode...");
    GetAppMode().then((res) => {
        if (res.success) {
            config.appModeStatus = res.data.app_mode;
            updateNetStatusUI(config.appModeStatus);
        }
    });

    function updateNetStatusUI(status) {
        $(".nav-wifi").removeClass("wifi_off");
        $(".nav-wifi").removeClass("wifi_on");
        $(".nav-wifi").removeClass("wifi_gone");
        //$(".onoff-bg").removeClass("offline-bg");
        if (status === 1) {
            $(".nav-wifi").addClass("wifi_off");
            //$(".onoff-bg").addClass("offline-bg");
        } else if (status === 2) {
             $(".nav-wifi").addClass("wifi_gone");
             //$(".onoff-bg").addClass("offline-bg");
        } else {
            $(".nav-wifi").addClass("wifi_on");
        }    
        console.log("App mode status:", status, window.pageName);
        if(window.pageName == "dashboard"){
            if (window.fetchDashReports && typeof window.fetchDashReports === "function") {
                window.fetchDashReports();
            }
        }
        if (status !== 0) {
            $("body").addClass("off-mode");
        } else {
            $("body").removeClass("off-mode");
        }
    }
    window.updateNetStatusUI = updateNetStatusUI;
    
    function syncInvoice() {
        console.log("Syncing Invoice...");
        window.showLoading();
        SyncInvoices().then((res) => {
            if (res.success) {
                updateAppMode(0);
                if(window.pageName == "dashboard"){
                    fetchTables();
                }
                Toast.fire({
                    icon: 'success',
                    title: res.message
                });
                console.log("Invoices synced successfully:", res);
                $('#internet_available_alert').modal("hide");
            } else {
                Toast.fire({
                    icon: 'error',
                    title: res.message
                });
                console.error("Error syncing invoices:", res.error);
            }
        }).catch((err) => {
            Toast.fire({
                icon: 'error',
                title: err.message
            });
            console.error("Error syncing invoices:", err);
        }).finally(() => {
            window.hideLoading();
        });
    }
    window.syncInvoice = syncInvoice;
    
    function updateAppMode(mode) {
        window.showLoading();
        UpdateAppMode(mode).then((res) => {
            config.appModeStatus = res.data.app_mode;
    
            Toast.fire({
                icon: 'success',
                title: `Switched to ${mode === 0 ? "Online" : "Offline"} mode.`
            });    
            updateNetStatusUI(config.appModeStatus);
        }).catch((err) => {
            console.error("Error updating app mode:", err);
            alert("Error updating app mode. Please try again.");
        }).finally(() => {
            window.hideLoading();
        });
    }

    EventsOn("netRestored", () => {
        console.log("Network Restored");
        GetAppMode().then((res) => {
            if (res.success) {
                config.appModeStatus = res.data.app_mode;
                if (res.data.show_internet_on_alert) {
                    updateNetStatusUI(config.appModeStatus);
                    $('#internet_available_alert').modal({backdrop: 'static', keyboard: false});

                    /* if (confirm("Internet is back. Switch to Online mode?")) {
                        updateAppMode(0);
                    } else {
                        updateNetStatusUI(config.appModeStatus);
                    } */
                } else {
                    updateNetStatusUI(config.appModeStatus);
                }
            }
        });
    });

    EventsOn("netLost", () => {
        console.log("Network Lost");
        GetAppMode().then((res) => {
            if (res.success) {
                config.appModeStatus = res.data.app_mode;
                if (res.data.show_internet_gone_alert) {
                    $("#internet_gone_alert").modal("show");
                    //alert("Internet connection lost. Switching to Offline mode.");
                } 
                updateNetStatusUI(config.appModeStatus);
            }
        });
    });

    EventsOn("netStatus", (data) => {
        console.log("Network Status Update", data);
        if(data.app_mode != config.appModeStatus) {
            updateNetStatusUI(config.appModeStatus);   
        }
        config.appModeStatus = data.app_mode;
    });

    
    function loadQRCImg(){
        GetUPIQRCode().then((res) => {
            if(!res.success){
                $("#qrCodeErrorMessage").show();
                $(".upi-qrc-btn").hide();
                return;
            }
            const UPIQRCBase64 = res.data.upi_qrc_url || "";
            if (UPIQRCBase64 && UPIQRCBase64.trim() !== "") { 
                $(".upi-qrc-btn").show();
                $("#qrCodeErrorMessage").hide();
                $("#upiQrcImg").attr("src", UPIQRCBase64);
                console.log("UPI QR Code Modal shown with image:", UPIQRCPath);
            } else {
                $(".upi-qrc-btn").hide();
                $("#qrCodeErrorMessage").show();
                console.warn("Cannot display UPI QR code: UPIQRCPath is not set or empty.");
            }
        }).catch((err) => {
            $(".upi-qrc-btn").hide();
            $("#qrCodeErrorMessage").show();
            console.error("Error get UPI QRC:", err);
        }).finally(() => {
        });
    }
    loadQRCImg();
}

function fetchCustmorOrderNoty(){
    console.log("  fetchCustmorOrderNoty : ")
    const min = $("#order_mnt").val();
    $.ajax({
        url: ApiBasePath + "chk_cust_order", 
        type: "POST",
        data: {
            min: min,
            lst: PreOrderLST,
        },
        dataType: "json",
        success: function (res) {
            if (res.status == 1) {
                var isNewOrder = res.data?.noti || false;
                if(isNewOrder){
                    $("#noty-noo").show();
                    playNotiSound(2);
                    PreOrderLST = res.data?.lst || 0;
                    localStorage.setItem("PreOrderLST", PreOrderLST);
                }
            }
        },
        error: function () {
        },
    });
}
window.fetchCustmorOrderNoty = fetchCustmorOrderNoty;

function openUPIQRCode() {
    $("#UPIQRCModal").modal("show");
}
window.openUPIQRCode = openUPIQRCode;