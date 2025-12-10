import { GetPOSDeviceList, GetInvoiceSettings, ReloadPOSData } from "../../wailsjs/go/main/App.js";

window.GlobPOSDevices = [];
window.InvSettings = {};
window.InvTemplates = [];

export function init() {

    ApiBasePath = localStorage.getItem('ApiBasePath');
    ApiToken = localStorage.getItem('ApiToken');
    $.ajaxSetup({
        headers: {
            'Authorization': `Bearer ${ApiToken}`,
        },
    });

    $(document).ready(function () {
        const restoName = localStorage.getItem("resto_name");
        $(".nav-resto-name").html(restoName)
        const userName = localStorage.getItem("user_name");
        $(".user_name").html(userName)

         $(document).off("click", "#logoutPOSBtn").on("click", "#logoutPOSBtn", function(e){  
            //console.log("Click logoutBtn 66");
            logoutBtn();
        });

        $(document).off("click", ".btn-relogin").on("click", '.btn-relogin', function () {
            const username = localStorage.getItem("usn") || "";
            const password = localStorage.getItem("pwd") || "";
            if(!username || !password) {
                Toast.fire({
                    icon: 'error',
                    title: 'Not Found username and password. Please logout and login again.'
                });
                return;
            } 
            $("#posDeviceListModal").modal("hide");
            submitLoginForm(username, password);
        });

        $(document).off("click", ".pos-device-menu").on("click", '.pos-device-menu', function () {
            $(".pos-menu-item").removeClass('active');
            $(this).addClass('active');
            //fetchPOSDeviceList();            
            $("#posInvSettingsTab").hide();
            $("#posDevicesList").show();
        });

        

        $(document).off("click", ".inv-set-menu").on("click", '.inv-set-menu', function () {
            $(".pos-menu-item").removeClass('active');
            $(this).addClass('active');
            //fetchInvoiceSettings();            
            $("#posDevicesList").hide();
            $("#posInvSettingsTab").show();
        });
        
        $(document).off("click", ".edit-pos").on("click", '.edit-pos', function () {

            const posId = $(this).data('id');
            const posDevice = GlobPOSDevices.find(pos => pos.id == posId);

            if (posDevice) {

                const posModal = $("#pos_device_details");
                posModal.find(".modal-title").html("Edit POS Device");
                posModal.find("#posd_name").val(posDevice.pos_name);
                posModal.find("#posd_id").val(posDevice.id);
                var invoiceTemplateHtml = `<option value="">Select Invoice Template Id</option>`;
                InvTemplates.forEach(invTmpl => {
                    if(invTmpl.pos_id == 0 || invTmpl.pos_id == posDevice.id) {
                        invoiceTemplateHtml += `<option value="${invTmpl.id}">${invTmpl.inv_template}</option>`;
                    }
                });
                $("#posd_tmpl_id").html(invoiceTemplateHtml);
                posModal.find("#posd_tmpl_id").val(posDevice.def_inv_tmpl_id);
                posModal.find("#posd_device_id").val(posDevice.pos_device_id);
                posModal.find(".posdStatusField").show();
                if(posDevice.en){
                    posModal.find("#posd_active").prop('selected', true);
                } else {
                    posModal.find("#posd_disable").prop('selected', true);
                }
                posModal.modal('show');
            } else {
                console.error("Error: POS device not found with ID:", posId);
            }
        });

        $(document).off("click", ".new-pos-btn").on("click", '.new-pos-btn', function () {

            const deviceIMEI = localStorage.getItem('imei') || "";
            const posModal = $("#pos_device_details");
            posModal.find(".modal-title").html("Add POS Device");
            posModal.find("#posd_name").val("");
            posModal.find("#posd_id").val("");
            var invoiceTemplateHtml = `<option value="">Select Invoice Template Id</option>`;
            InvTemplates.forEach(invTmpl => {
                if(invTmpl.pos_id == 0) {
                    invoiceTemplateHtml += `<option value="${invTmpl.id}">${invTmpl.inv_template}</option>`;
                }
            });
            $("#posd_tmpl_id").html(invoiceTemplateHtml);
            posModal.find("#posd_tmpl_id").val("");
            posModal.find("#posd_device_id").val(deviceIMEI);
            posModal.find(".posdStatusField").hide();
            posModal.find("#posd_active").prop('selected', true);
            posModal.modal('show');
        });

        $(document).off("click", ".add-inv-tmpl-btn").on("click", '.add-inv-tmpl-btn', function () {
            $("#inv_tmpl_modal").modal('show');
        });

        $(document).off("click", ".save-pos-btn").on("click", '.save-pos-btn', function (e) {
            e.preventDefault();

            console.log("Save POS Device button clicked.");

            const saveButton = $(this);
            saveButton.attr("disabled", true).html('<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Saving...');

            const posName = $("#posd_name").val().trim();
            const posDeviceId = $("#posd_device_id").val().trim();
            const posTmplId = $("#posd_tmpl_id").val().trim();
            
            if (posName === "" || posDeviceId === "" || posTmplId === "") {
                Toast.fire({
                    icon: 'warning',
                    title: 'All field are required fields.'
                });
                saveButton.attr("disabled", false).html('Save'); 
                return; 
            }

            const PostData = {
                "pos_name": posName,
                "pos_device_id": posDeviceId,
                "def_inv_tmpl_id": posTmplId,
            };

            // Make the AJAX request to the server.
            $.ajax({
                url: ApiBasePath + "add_pos",
                type: "POST",
                dataType: "json",
                data: PostData,
                success: function (response) {
                    console.log("API Response:", response);
                    if (response.status == 1) {
                        Toast.fire({
                            icon: 'success',
                            title: "Your device is now registered. Please log out and log in again."
                        });
                        ReloadPOSData(0).then(response => {
                            fetchPOSDeviceList();
                        });
                        $(".add-pos-btn").attr("disabled", true);
                        $("#pos_device_details").modal('hide');
                    } else {
                        Toast.fire({
                            icon: 'error',
                            title: response.message || "An unknown error occurred."
                        });
                    }
                },
                error: function (jqXHR, textStatus, errorThrown) {
                    let errorMessage = "Unknown error. Please contact support.";
                    if (jqXHR.status === 400) {
                        errorMessage = "Invalid data submitted. Please check your inputs.";
                    } else if (jqXHR.status === 500) {
                        errorMessage = "Server error. Please try again later.";
                    }

                    console.error("AJAX Error:", textStatus, errorThrown);
                    Toast.fire({
                        icon: 'error',
                        title: errorMessage
                    });
                },
                complete: function() {
                    saveButton.attr("disabled", false).html('Save');
                }
            });
        });

        $(document).off("click", ".save-inv-tmpl-btn").on("click", '.save-inv-tmpl-btn', function (e) {
            e.preventDefault();

            console.log("Save Invoice Template button clicked.");

            const saveButton = $(this);
            saveButton.attr("disabled", true).html('<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Saving...');

            const invTitle = $("#inv_title").val().trim();
            const invTemplate = $("#inv_template").val().trim();

            if (invTitle === "" || invTemplate === "") {
                Toast.fire({
                    icon: 'warning',
                    title: 'Invoice Title and Template are required fields.'
                });
                saveButton.attr("disabled", false).html('Save'); 
                return; 
            }

            const invNoStart = parseInt($("#inv_no_start").val(), 10);
            const invNoLen = parseInt($("#inv_no_len").val(), 10);

            if (isNaN(invNoStart) || isNaN(invNoLen)) {
                Toast.fire({
                    icon: 'warning',
                    title: 'Invoice Number Start and Length must be valid numbers.'
                });
                saveButton.attr("disabled", false).html('Save');
                return;
            }

            const invoicing = $("input[name='invoicing']:checked").val();

            const PostData = {
                "inv_tmpl_id": 0, 
                "flag": 1,
                "inv_template": invTemplate,
                "inv_title": invTitle,
                "inv_no_start": invNoStart,
                "inv_no_len": invNoLen,
                "inv_prfx": $("#inv_prfx").val().trim(),
                "inv_sufx": $("#inv_sufx").val().trim(),
                "inv_top_note": $("#inv_top_note").val().trim(),
                "inv_foot_note": $("#inv_foot_note").val().trim(),
                "pymt_qrc": $("#pymt_qrc").val().trim(),
                "invoicing": invoicing,
            };

            $.ajax({
                url: ApiBasePath + "manage_inv_tmpl",
                type: "POST",
                dataType: "json",
                data: PostData,
                success: function (response) {
                    console.log("API Response:", response);
                    if (response.status == 1) {
                        Toast.fire({
                            icon: 'success',
                            title: response.message
                        });
                        ReloadPOSData(1).then(response => {
                            fetchInvoiceSettings();
                        });
                        $("#inv_tmpl_modal").modal('hide');
                    } else {
                        Toast.fire({
                            icon: 'error',
                            title: response.message || "An unknown error occurred."
                        });
                    }
                },
                error: function (jqXHR, textStatus, errorThrown) {
                    let errorMessage = "Unknown error. Please contact support.";
                    if (jqXHR.status === 400) {
                        errorMessage = "Invalid data. Please check your inputs.";
                    } else if (jqXHR.status === 500) {
                        errorMessage = "Server error. Please try again later.";
                    }

                    console.error("AJAX Error:", textStatus, errorThrown);
                    Toast.fire({
                        icon: 'error',
                        title: errorMessage
                    });
                },
                complete: function() {
                    saveButton.attr("disabled", false).html('Save');
                }
            });
        });

        $(document).off("click", ".activate-pos-btn").on("click", '.activate-pos-btn', function (e) {
            e.preventDefault();

            console.log("Activate POS Device button clicked.");

            const saveButton = $(this);
            saveButton.attr("disabled", true).html('<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Saving...');

            const posId = saveButton.data('id');
            
            const PostData = {
                "pos_id": posId,
                "status": true,
            };

            // Make the AJAX request to the server.
            $.ajax({
                url: ApiBasePath + "en_dis_pos",
                type: "POST",
                dataType: "json",
                contentType: "application/json", 
                data: JSON.stringify(PostData), 
                success: function (response) {
                    console.log("API Response:", response);
                    if (response.status == 1) {
                        Toast.fire({
                            icon: 'success',
                            title: response.message
                        });
                        ReloadPOSData(2).then(response => {
                            fetchInvoiceSettings();
                            fetchPOSDeviceList();
                        });
                        $("#pos_device_details").modal('hide');
                    } else {
                        Toast.fire({
                            icon: 'error',
                            title: response.message || "An unknown error occurred."
                        });
                    } 
                },
                error: function (jqXHR, textStatus, errorThrown) {
                    let errorMessage = "Unknown error. Please contact support.";
                    if (jqXHR.status === 400) {
                        errorMessage = "Invalid data submitted. Please check your inputs.";
                    } else if (jqXHR.status === 500) {
                        errorMessage = "Server error. Please try again later.";
                    }

                    console.error("AJAX Error:", textStatus, errorThrown);
                    Toast.fire({
                        icon: 'error',
                        title: errorMessage
                    });
                },
                complete: function() {
                    saveButton.attr("disabled", false).html('Activate');
                }
            });
        });


        $(document).off("click", "#confirmForceDisableBtn").on("click", '#confirmForceDisableBtn', function (e) {
            e.preventDefault();

            const posId = $(this).data('id');
            
            console.log("Forcely Disable POS Device button clicked.");

            const saveButton = $(this);
            saveButton.attr("disabled", true).html('<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Disabling...');
            

            const PostData = {
                "pos_id": posId,
                "status": false,
                "ff": 1,
            };

            // Make the AJAX request to the server.
            $.ajax({
                url: ApiBasePath + "en_dis_pos",
                type: "POST",
                dataType: "json",
                contentType: "application/json", // ADD THIS LINE
                data: JSON.stringify(PostData), // Stringify the data for JSON
                success: function (response) {
                    console.log("API Response:", response);
                    if (response.status == 1) {
                        Toast.fire({
                            icon: 'success',
                            title: response.message
                        });
                        ReloadPOSData(2).then(response => {
                            fetchInvoiceSettings();
                            fetchPOSDeviceList();
                        });
                        $("#forceDisableConfirmbox").modal('hide');
                    } else {
                        Toast.fire({
                            icon: 'error',
                            title: response.message || "An unknown error occurred."
                        });
                    }
                },
                error: function (jqXHR, textStatus, errorThrown) {
                    let errorMessage = "Unknown error. Please contact support.";
                    if (jqXHR.status === 400) {
                        errorMessage = "Invalid data submitted. Please check your inputs.";
                    } else if (jqXHR.status === 500) {
                        errorMessage = "Server error. Please try again later.";
                    }

                    console.error("AJAX Error:", textStatus, errorThrown);
                    Toast.fire({
                        icon: 'error',
                        title: errorMessage
                    }); 
                },
                complete: function() {
                    saveButton.attr("disabled", false).html('Yes, Disable');
                }
            });
        });

        $(document).off("click", ".disable-pos-btn").on("click", '.disable-pos-btn', function (e) {
            e.preventDefault();

            console.log("Disable POS Device button clicked.");

            const saveButton = $(this);
            saveButton.attr("disabled", true).html('<span class="spinner-border spinner-border-sm" role="status" aria-hidden="true"></span> Saving...');

            const posId = saveButton.data('id');
            
            const PostData = {
                "pos_id": posId,
                "status": false,
            };

            // Make the AJAX request to the server.
            $.ajax({
                url: ApiBasePath + "en_dis_pos",
                type: "POST",
                dataType: "json",
                contentType: "application/json", // ADD THIS LINE
                data: JSON.stringify(PostData), // Stringify the data for JSON
                success: function (response) {
                    console.log("API Response:", response);
                    if (response.status == 1) {
                        Toast.fire({
                            icon: 'success',
                            title: response.message
                        });
                        ReloadPOSData(2).then(response => {
                            fetchInvoiceSettings();
                            fetchPOSDeviceList();
                        });
                        $("#pos_device_details").modal('hide');
                    } else if (response.status == 2) {
                        $("#forceDisableConfirmbox .fdc-msg").html(response.message || "This POS device is already active on another machine. Do you want to forcibly disable it?");
                        $("#forceDisableConfirmbox").modal('show');
                        $("#confirmForceDisableBtn").attr('data-id', posId);
                    } else {
                        Toast.fire({
                            icon: 'error',
                            title: response.message || "An unknown error occurred."
                        });
                    }
                },
                error: function (jqXHR, textStatus, errorThrown) {
                    let errorMessage = "Unknown error. Please contact support.";
                    if (jqXHR.status === 400) {
                        errorMessage = "Invalid data submitted. Please check your inputs.";
                    } else if (jqXHR.status === 500) {
                        errorMessage = "Server error. Please try again later.";
                    }

                    console.error("AJAX Error:", textStatus, errorThrown);
                    Toast.fire({
                        icon: 'error',
                        title: errorMessage
                    });
                },
                complete: function() {
                    saveButton.attr("disabled", false).html('Disable');
                }
            });
        });
    });

    //$("#devicesNotRegAlert").modal("show");
    const runingPOS = localStorage.getItem("run_pos") || 0;
    const maxPOS = localStorage.getItem("max_pos") || 1;

    if(runingPOS >= maxPOS){
        $("#devicesMaxRegAlert").modal("show");
    } else {
        fetchPOSDeviceList();
    }
    //fetchInvoiceSettings();
    function fetchPOSDeviceList() {
        GetPOSDeviceList()
        .then(response => {
            if (!response.success) { 
                throw new Error("Failed to fetch Devices: " + (response.error || "Unknown error"));
            }
            console.log("Devices fetched successfully:", response.data);

            GlobPOSDevices = response.data?.pos_devices || [];
            const deviceContainers = $("#posDevicesList");

            deviceContainers.empty();

            if(GlobPOSDevices.length > 0) {
                const deviceIMEI = localStorage.getItem('imei') || "";

                GlobPOSDevices.forEach(pos => {
                    deviceContainers.append(`<div class="col-4 px-2 pb-3">
                                    <div class="card h-100">
                                        <div class="card-body">
                                            <div class="d-flex align-items-center pb-1"><i class="material-icons mr-2">desktop_windows</i><span class="subtitle_1 ng800">${pos.pos_name}</span></div>
                                            <div class="py-2">
                                                ${pos.en == 1 ?
                                                    `<span class="badge-ad badge-active">Active</span>`:
                                                    `<span class="badge-ad badge-disabled">Disabled</span>`
                                                }
                                            </div>
                                            <div class="d-flex align-items-center ng600 d-flex pb-2">
                                                <i class="material-icons material-midium mr-1">sync</i> <span class="body_2">${pos.pos_device_id}</span>
                                            </div>
                                            <div class="d-flex align-items-center">
                                                ${pos.en == 1 ?
                                                    pos.pos_device_id == deviceIMEI ?
                                                        `<button type="button" class="btn w-50 mr-1 btn-disable disable-pos-btn" data-id="${pos.id}">Disable</button>
                                                        <button type="button" class="btn w-50 ml-1 btn-relogin primary_btn">Login</button>` :
                                                        `<button type="button" class="btn w-100 btn-disable disable-pos-btn" data-id="${pos.id}">Disable</button>` :
                                                    `<button type="button" class="btn w-100 btn-activate activate-pos-btn" data-id="${pos.id}">Enable</button>`
                                                }
                                            </div>
                                        </div>
                                    </div>
                                </div>`);
                });

                deviceContainers.append(`<div class="col-4 px-2 pb-3">
                                <div class="card h-100">
                                    <div class="card-body new-pos-btn cp">
                                        <div class="d-flex align-items-center justify-content-center pb-1">
                                            <svg width="92" height="92" viewBox="0 0 92 92" fill="none" xmlns="http://www.w3.org/2000/svg">
                                                <path d="M19.168 46H72.8346" stroke="#AC2525" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                                                <path d="M46 19.167V72.8337" stroke="#AC2525" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                                            </svg>
                                        </div>
                                        <div class="d-flex align-items-center justify-content-center pb-1"><span class="subtitle_1_lg ng800">Add POS Machine</span></div>
                                    </div>
                                </div>
                            </div>`);

            } else {
                deviceContainers.html(`<div class="col-7 m-auto px-2 pb-3">
                        <div>
                            <div class="d-flex justify-content-center m-2">
                                <svg width="164" height="163" viewBox="0 0 164 163" fill="none" xmlns="http://www.w3.org/2000/svg">
                                    <path d="M88.7904 20.375H27.6654C24.0628 20.375 20.6079 21.8061 18.0605 24.3535C15.5131 26.9008 14.082 30.3558 14.082 33.9583V101.875C14.082 105.478 15.5131 108.932 18.0605 111.48C20.6079 114.027 24.0628 115.458 27.6654 115.458H136.332C139.935 115.458 143.39 114.027 145.937 111.48C148.484 108.932 149.915 105.478 149.915 101.875V81.5" stroke="#54647D" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                                    <path d="M54.832 142.625H109.165" stroke="#54647D" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                                    <path d="M82 115.458V142.625" stroke="#54647D" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                                    <path d="M149.915 20.375L115.957 54.3333" stroke="#54647D" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                                    <path d="M115.957 20.375L149.915 54.3333" stroke="#54647D" stroke-width="5" stroke-linecap="round" stroke-linejoin="round"/>
                                </svg>
                            </div>
                            <div class="">
                                <p class="headline_6 ng800 text-center pb-1">No POS Machine Registered</p>
                                <p class="subtitle_1 ng600 text-center pb-1">You don’t have any POS machines registered yet. Please register a new POS machine to get started.</p>
                            </div>
                            <div class="my-2">
                                <button type="button" class="btn primary_btn w-100 new-pos-btn cp">Register POS Machine</button>
                            </div>
                        </div>
                    </div>`);
            }
            $("#posDeviceListModal").modal("show");
        })
        .catch(err => {
            console.error("Failed to fetch Devices:", err);
        })
        .finally(() => {
            console.log("Running Fetch Devices List")
            fetchInvoiceSettings();
        });  
    }
    window.fetchPOSDeviceList = fetchPOSDeviceList;

    function fetchInvoiceSettings(){
        GetInvoiceSettings().then(response => {
            if (!response.success) {
            throw new Error("Failed to fetch Invoice Settings: " + (response.error || "Unknown error"));
            }
            console.log("Invoice Settings fetched successfully:", response.data);

            InvTemplates = response.data?.inv_tmpl || [];
            const invTmplSelectBox = $("#posd_tmpl_id");
            invTmplSelectBox.html(`<option value="">Select Invoice Template Id</option>`);
            InvTemplates.forEach(invTmpl => {
                if(invTmpl.pos_id == 0) {
                    invTmplSelectBox.append(`<option value="${invTmpl.id}">${invTmpl.inv_template}</option>`);
                }
            });
        })
        .catch(err => {
            console.error("Failed to fetch Invoice Settings:", err);
        })
        .finally(() => {

        });  
    }
    window.fetchInvoiceSettings = fetchInvoiceSettings;
}