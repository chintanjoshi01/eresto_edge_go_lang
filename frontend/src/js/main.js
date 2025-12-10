import { EventsOn, BrowserOpenURL, Quit } from "../../wailsjs/runtime";
import { CheckUpdateVersion ,ErestoLogin, ErestoLogout } from "../../wailsjs/go/main/App.js"; // Assuming this is your logout function

window.ApiBasePath = null;
window.ApiToken = null;
window.pageName = null;
window.restoName = null;
window.restoType = 1;
window.IsDT = 0; // 0
window.UPIQRCPath = null;
window.config = {
    appModeStatus: 1, // 1 = online, 2 = offline
}
window.NotiPreOrderIds = [];
window.PreOrderLST = localStorage.getItem("PreOrderLST") || 0;
window.IgnorePreOrderIds = localStorage.getItem("IgnorePreOrderIds") || [];
// Function to show the loading dialog
function showLoading(num = null) {
    console.log("Call showLoading: ", num);
    $("#pleaseWaitDialog").modal('hide');
    //$("#pleaseWaitDialog").modal({ backdrop: 'static', keyboard: false });
    $("#pleaseWaitDialog").modal("show");
    setTimeout(() => {
        hideLoading();
    }, 100000);
}

window.showLoading = showLoading;

// Function to hide the loading dialog
function hideLoading(num = null) {
    console.log("Call hideLoading: ", num);
    $("#pleaseWaitDialog").modal('hide');
    setTimeout(() => $("#pleaseWaitDialog").modal('hide'), 500);
}
window.hideLoading = hideLoading;

// Example: Function to close the application
function closeAppwithConfirmation() {
    if (confirm("Are you sure you want to exit the application?")) {
        Quit(); // This will close the Wails application
    }
}
window.closeAppwithConfirmation = closeAppwithConfirmation;

function closeApp() {
    Quit(); // This will close the Wails application
}
window.closeApp = closeApp;

function submitLoginForm(username, password, errorMessageElement = null) {
    window.showLoading(); // Show loading dialog
    try {
        // Call your Go backend login function
        ErestoLogin(username, password).then(result => {
            console.log("Login API Result : ", result);
            if (result?.error) {
                if(errorMessageElement){
                    errorMessageElement.textContent = result.message || "Login failed. Please check your credentials.";
                    errorMessageElement.style.display = "block";
                } else {
                    Toast.fire({
                        icon: "error",
                        title: "Login Failed: " + (result.message || "Unknown error")
                    });
                }
                return;
            }
            localStorage.clear();
            if (result?.success) {

                const resData = result.data;
                localStorage.setItem('imei', resData.imei);
                localStorage.setItem("resto_id", resData.resto_id);
                localStorage.setItem("resto_type", resData.resto_type || 1);
                localStorage.setItem("is_day_close", resData.is_day_close);
                localStorage.setItem("resto_name", resData.resto_name);
                localStorage.setItem("user_name", resData.user_name);
                localStorage.setItem("max_pos", resData.no_of_max_pos);
                localStorage.setItem("run_pos", resData.running_pos);
                ApiBasePath = resData.api_base_path;
                ApiToken = resData.api_token;
                localStorage.setItem("ApiBasePath", ApiBasePath);
                localStorage.setItem("ApiToken", ApiToken);
                localStorage.setItem("authToken", "true"); // Store a token to indicate logged in
                
                //console.log("ApiBasePath: ", ApiBasePath);

                $("#resto-name").text(resData.resto_name || "");
                $(".user_name").text(resData.user_name || "");
                $(".user_email").text(resData.user_email || "");
                
                if(resData.login_mode == 0){
                    localStorage.setItem("usn", username);
                    localStorage.setItem("pwd", password);
                    window.location.hash = "#pos";
                } else {
                    if(resData.pending_invoices != 0 || resData.pending_tables != 0){
                        $(".pen-inv-num").html(resData.pending_invoices);
                        $(".pen-order-num").html(resData.pending_tables);
                        $("#pendingInvoicesAlertModal").modal({backdrop: 'static', keyboard: false});
                    } else {
                        window.location.hash = "#dashboard";
                    }
                }
                return true;
            }
            }).catch(err => {
                console.error("Login API error:", err);
                if(errorMessageElement){
                    errorMessageElement.textContent = "An unexpected error occurred. Please try again later.";
                    errorMessageElement.style.display = "block";
                } else {
                    Toast.fire({
                        icon: "error",
                        title: "An unexpected error occurred. Please try again later."
                    });
                }
            }).finally(() => {
                window.hideLoading();
            });                
    } catch (err) {
        window.hideLoading();
        console.error("Login API error:", err);
        if(errorMessageElement){
            errorMessageElement.textContent = "An unexpected error occurred. Please try again later.";
            errorMessageElement.style.display = "block";
        } else {
            Toast.fire({
                icon: "error",
                title: "An unexpected error occurred. Please try again later."
            });
        }
    }
    return false;
}
window.submitLoginForm = submitLoginForm;

// Function to handle logout
function logoutBtn() {
    //alert("logoutBtn Clicked Logging out...");
    ErestoLogout().then((res) => {
        if (res.success) {
            localStorage.removeItem("authToken"); 
            localStorage.clear(); 
            window.location.hash = "#login";
            location.reload();
        } else {
            Toast.fire({
                icon: 'error',
                title: res.message || 'Logout failed!'
            });
        }
    }).catch(err => {
        console.error("Logout error:", err);
        Toast.fire({
            icon: 'error',
            title: 'An error occurred during logout!'
        });
    });
}
window.logoutBtn = logoutBtn; // Make it globally accessible

// Function to navigate between pages and manage layout
async function navigate(page) {
    window.pageName = page;
    const loginPageContainer = document.getElementById("login-page-container");
    const posPageContainer = document.getElementById("pos-page-container");
    const appLayout = document.getElementById("app-layout");
    const mainContent = document.getElementById("main-content");

    showLoading(); // Show loading dialog while fetching page

    try {
        let pageName = page;
        if(page == "dashboard") {
            const restoType = localStorage.getItem("resto_type") || 1;
            if(restoType == 2) pageName = "dashboard-qsr";
        }
        const res = await fetch(`views/${pageName}.html`);
        if (!res.ok) {
            throw new Error(`Failed to load view: ${page}.html status: ${res.status}`);
        }
        const html = await res.text();
        posPageContainer.innerHTML = "";

        if (page === "login") {
            // Logic for the login page
            appLayout.style.display = "none"; // Hide main app layout (header/sidebar)
            loginPageContainer.innerHTML = html; // Load login form HTML
            
            loginPageContainer.style.display = "block"; // Show login container (flex for centering)
            localStorage.removeItem("authToken"); // Ensure no token on login page
            localStorage.clear(); // Clear all local storage for a clean login state

            // Dynamically load and initialize login-specific script
            import('./login.js').then(m => m.init());
            hideLoading();
        } else if(page === "pos") {
            // Logic for authenticated pages (dashboard, settings, etc.)
            const authToken = localStorage.getItem("authToken");
            if (!authToken) {
                // If no token, redirect to login (even if hash suggests protected page)
                window.location.hash = "#login";
                hideLoading();
                return;
            }

            loginPageContainer.style.display = "none"; // Hide login container
            posPageContainer.innerHTML = html; // Load page content into the pos content area
            
            import('./pos.js').then(m => m.init());
        } else {
            // Logic for authenticated pages (dashboard, settings, etc.)
            const authToken = localStorage.getItem("authToken");
            if (!authToken) {
                // If no token, redirect to login (even if hash suggests protected page)
                window.location.hash = "#login";
                hideLoading();
                return;
            }

            loginPageContainer.style.display = "none"; // Hide login container
            appLayout.style.display = "block"; // Show main app layout (header/sidebar)
            mainContent.innerHTML = html; // Load page content into the main content area

            // Dynamically load and initialize page-specific scripts
            switch (page) {
                case "dashboard":
                    //import('./navigation.js');
                    import('./menu.js').then(m => m.init());
                    const restoType = localStorage.getItem("resto_type") || 1;
                    if(restoType == 1){
                        import('./dashboard.js').then(m => m.init());
                    } else {
                        import('./dashboard-qsr.js').then(m => m.init());
                    }
                    break;
                case "captain":
                    import('./menu.js').then(m => m.init());
                    import('./captain.js').then(m => m.init());
                    break;
                default:
                    // Optional: handle cases where a script isn't specifically defined
                    console.log(`No specific script for page: ${page}`);
                    break;
            }
            // Add other page-specific imports here
        }
    } catch (error) {
        console.error("Navigation error:", error);
        // Display an error message to the user or redirect to an error page
        mainContent.innerHTML = `<div class="alert alert-danger" role="alert">
            Error loading page: ${error.message}. Please try again.
        </div>`;
        appLayout.style.display = "block"; // Ensure layout is visible if error on protected page
        loginPageContainer.style.display = "none"; // Hide login
    } finally {
        hideLoading(); // Hide loading dialog after page is loaded or error occurs
    }
}

// Router function to handle hash changes
function router() {
    const page = location.hash.replace("#", "") || "login";
    const authToken = localStorage.getItem("authToken");

    if (!authToken && page !== "login") {
        // Not logged in and trying to access a protected page
        window.location.hash = "#login";
        return;
    }
    if (authToken && page === "login") {
        // Logged in and trying to go to the login page (redirect to dashboard)
        window.location.hash = "#dashboard";
        return;
    }
    navigate(page);
}

// Event Listeners
document.addEventListener("DOMContentLoaded", () => {
    // Initialize the router on page load
    router();

     $(document).on("click", "#updateApp", function() {
        const updateUrl = $("#updateAppUrl").val();
        window.runtime.BrowserOpenURL(updateUrl);
    });

    $(document).on("click", "#closeAppUpdate", function() {
        const updateUrl = $("#updateAppUrl").val();
        window.runtime.BrowserOpenURL(updateUrl); 
        //Quit();
    });


    CheckUpdateVersion().then(result => {
        console.log("CheckUpdateVersion result : ", result);
        if(result.success){
            const resData = result.data;
            const forceUpdate = resData?.force || 0;
            if(forceUpdate != 9){
                if(forceUpdate == 0){
                    //$("#updateAppModal .modal-title").text("Eresto Edge Update");
                    $(".later-update").show();   
                    $("#updateApp").show();
                    $("#closeAppUpdate").hide();               
                } else {
                    //$("#updateAppModal .modal-title").text("Eresto Edge Update");
                    $(".later-update").hide();   
                    $("#updateApp").hide();
                    $("#closeAppUpdate").show(); 
                }
                const versionName = resData?.version_name || "";
                const versionCode = resData?.version_code || "";
                const updateUrl = resData?.download_link || "";
                $("#updateAppUrl").val(updateUrl);
                const versionMsg = (resData.version_msg || "");
                $(".changelog-box").prepend(`<div class="d-flex align-items-center ml-3 pb-2"><span class="material-icons mr-2">settings</span>Version: ${versionCode}</div>`)
                versionMsg.forEach(msg => {
                    $(".changelog").append(`<li>${msg}</li>`);
                });
                $("#updateAppModal").modal({backdrop: 'static', keyboard: false});
            } else {
                const versionMsg = (resData.version_msg || "");
                $("#invalidAppAlert .invalid-msg").text(versionMsg);
                $("#invalidAppAlert").modal({backdrop: 'static', keyboard: false});
                console.error("Invalid App Version detected.");
            }
        }
    }).catch(err => {
        console.error("Check Version API error:", err);
        errorMessageElement.textContent = "An unexpected error occurred. Please try again later.";
        errorMessageElement.style.display = "block";
    }).finally(() => {
        window.hideLoading();
    });    

    // Attach logout event listener to the button
    const logoutBtnElement = document.getElementById('logout-btn');
    if (logoutBtnElement) {
        logoutBtnElement.addEventListener('click', window.logoutBtn);
    }

    // Listen for custom events from the backend (from your original main.js)
    EventsOn("updateTables", (data) => {
        //console.log("Received updateTables event:", data);
        // You would likely re-fetch/update tables here for dashboard or other relevant page
        // if (window.location.hash === "#dashboard") {
        //     // fetchTables(); // Assuming you have a fetchTables function
        // }
    });

    EventsOn("appShutdown", () => {    
        localStorage.clear();
        console.log("Received appShutdown event");
        //alert("The application is shutting down. Please save your work.");
        window.location.hash = "#login"; // Redirect on shutdown
    });

    EventsOn("serverUpdate", (data) => {
        console.log("Event on captainUpdate: ", data, pageName);
        const action = data?.action || "0";
        switch(action){
            case "1":
            case "8":
                if(pageName == "captain"){
                    initCaptain();
                } else if(pageName == "dashboard") {
                    renderCaptainList();
                    if($("#captainDetailsModal").hasClass("show") || $("#captainDetailsConnectedModal").hasClass("show")) {
                        const captainId = parseInt(data?.user_id || 0); //$("#captain_id").val() || 0;
                        if(captainId != 0){
                            // Fetch and update captain details
                            getCaptainDetailsModal(captainId);
                        } else {
                            $("#captainDetailsModal").modal("hide");
                            $("#captainDetailsConnectedModal").modal("hide");
                        }
                    }
                }
            break;
            case "3":
            case "5":
            case "6":
            case "9":
                if(pageName == "dashboard"){
                    fetchTables();
                }
            break;
            case "55":
                if(pageName == "dashboard"){
                    fetchPendingKitchenKots();
                }
            break;
            case "E041":
                if(pageName == "dashboard" || pageName == "captain"){
                    $("#socketErrorAlert").modal("show");
                }
            break;
            case "SKT200":
                if(pageName == "dashboard"){
                    window.hideLoading();
                    $("#socketErrorAlert").modal("hide");
                }
            break;
            default:
            break;
        }
    });

    // validation file
    $(document).on("keypress", ".only-numeric", function (e) {
        var keyCode = e.which ? e.which : e.keyCode
        if (!(keyCode >= 48 && keyCode <= 57)) {
            return false;
        }
    });
    $(document).on("keypress", ".only-character", function (e) {
        var keyCode = e.which ? e.which : e.keyCode
        if (!((keyCode >= 97 && keyCode <= 122) || (keyCode >= 65 && keyCode <= 90 ) || (keyCode == 32 ))) {
            return false;
        }else {
            var _val = $(this).val();
            var _txt = _val.charAt(0).toUpperCase() + _val.slice(1);
            $(this).val(_txt);
        }
    });
    $(document).on("keypress", ".decimal-validation", function (e) {
        var keyCode = e.which ? e.which : e.keyCode
        if (!((keyCode >= 48 && keyCode <= 57) || (keyCode ==46) )) {
            return false;
        }
    });
    $(".captial_taxt").keypress(function() {
        var _val = $(this).val();
        var _txt = _val.charAt(0).toUpperCase() + _val.slice(1);
        $(this).val(_txt);
    })

});

function gotoWeb(url){
    console.log("Redirect website Web Browser");
    BrowserOpenURL(url);
}
window.gotoWeb = gotoWeb;

// Listen for hash changes to trigger navigation
window.addEventListener("hashchange", router);