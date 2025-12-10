import { GetTables, GetPOSInitData, GetDashReports, SubmitKot, GetInvoiceByTableId, GetInvoiceByInvId, DeleteKot, MoveKot, EditKot, GenerateInvoice, MoveTable, SubmitInvoice, UpdateInvoiceRcpt, ReserverdTable, PrintKot, SavePrinterSettings, FreeTable, GetInvoiceList, CheckDayEnd, PendingKitchenKotItems, UpdateDeliveryItemStatus, UpdateOMSDate, GetCaptainList, GetCaptainDetails, DisconnectCaptain, PrintInvoice, UpdateInvoice, ChangeRunningTable, SyncCaptain, ClosedTable  } from "../../wailsjs/go/main/App.js";

var selectedSectionId = 0;
var selectedTableId = 0;
var GlobalTabType = 0;
var GlobalOrderType = 1;
var globle_short_name = null;
var GlobTables = [];
var all_menu_item_array = [];
var GlobalRunningOrderId = 0;
var editInvId = 0;
var editKotId = 0;
var editKotIndex = 0;
var RuningOrderDetails = null;
var editKotInstanceId = 0;
var item_count_on_box = 0;
var lastPrintVal = null;
var after_save_call_function = null;
var CustPromoCode = 0;
var DiscType = 0;
var DiscCodeId = 0;
var check_perc_or_value = 0;
var promocode_val = 0;
var OMSdate = "";
var DayCloseFlag = 0;
var currentFilter = 'all'; // 'all', 'wst', or 'bst'
var MenuItems = [];
var preOrderIds = [];
window.temp_tab_type = 1;

$(document).ready(function () {

    const $checkbox = $('#generateDSRCheckbox');
    const $downloadOptions = $('#downloadOptions');
    const $radioButtons = $('input[name="dsrFormat"]');
    const $downloadButton = $('#downloadDSRButton');

    // Function to update the state of download options and button
    function updateDownloadUIState() {
        if ($checkbox.is(':checked')) {
            $downloadOptions.removeClass('d-none'); // Show options
            $radioButtons.prop('disabled', false); // Enable radio buttons
            $downloadButton.prop('disabled', false); // Enable download button
        } else {
            $downloadOptions.addClass('d-none'); // Hide options
            $radioButtons.prop('disabled', true); // Disable radio buttons
            $downloadButton.prop('disabled', true); // Disable download button
        }
    }

    // Initial state setup on page load
    updateDownloadUIState();

    $checkbox.on('change', updateDownloadUIState);

    let showHoverTimers = {};
    let hideHoverTimers = {};

    const HOVER_DELAY_MS = 1000; // 1 seconds delay before effect starts

    /* const posOrderContainer = $(".pos-order-container");
    $(document).keydown(function (e) {
        if (posOrderContainer.is(":visible")) {
            if (e.which === 27) {
                // Esc key Close POS Order Container
                e.preventDefault();
                back_home_screen();
            }
        }
    })
    .keyup(function (e) {
    });  */
    
    $(document).on({
        mouseenter: function() {
            const $parentCol = $(this);
            const $card = $parentCol.find('.tbl-card.tbl-hvr-ext'); 
            const tableId = $card.attr('table_id');

            if (hideHoverTimers[tableId]) {
                clearTimeout(hideHoverTimers[tableId]);
                delete hideHoverTimers[tableId];
            }

            if ($card.hasClass('hover-active') || showHoverTimers[tableId]) {
                 return;
            }

            showHoverTimers[tableId] = setTimeout(function() {
                delete showHoverTimers[tableId]; 

                $card.addClass('hover-active');

                const $container = $parentCol.closest('.table_container');
                const $gridItems = $container.children('.tbl-col.active');
                const currentIndex = $gridItems.index($parentCol);
                
                let columns = 1;
                if ($gridItems.length > 0) {
                     const containerWidth = $container.width();
                     const firstItemWidth = $gridItems.first().outerWidth(true);
                     if (firstItemWidth > 0) {
                         columns = Math.round(containerWidth / firstItemWidth);
                     }
                }
                if (columns < 1) columns = 1;

                const isLastColumn = (currentIndex + 1) % columns === 0;

                if (isLastColumn) {
                    $card.addClass('expand-left');
                } else {
                    $card.removeClass('expand-left');
                }
            }, HOVER_DELAY_MS);
        },
        mouseleave: function() {
            const $parentCol = $(this); 
            const $card = $parentCol.find('.tbl-card'); 
            const tableId = $card.attr('table_id');

            if (showHoverTimers[tableId]) {
                clearTimeout(showHoverTimers[tableId]);
                delete showHoverTimers[tableId];
            }
            $card.removeClass('hover-active expand-left'); 
        }
    }, '.tbl-col'); // Attach events to .tbl-col

    $(document).on("click", "#filterToggle", function(e) {
        e.preventDefault();
        e.stopPropagation(); // Prevent click from bubbling
        const popover = document.getElementById('filterPopover');
        popover.style.display = popover.style.display === 'none' ? 'block' : 'none';
    });

    $(document).on("click", "#filterPopover", function(e) {
        e.preventDefault();
        const popover = document.getElementById('filterPopover');
        if (!popover.contains(e.target) && e.target !== toggleBtn) {
            popover.style.display = 'none';
        }
    });

    $(document).on("click", ".close-filter", function(e) {
        e.preventDefault();
        const popover = document.getElementById('filterPopover');
        popover.style.display = 'none';
    });

    $(document).on("click", ".apply-filter", function(e) {
        e.preventDefault();
        const popover = document.getElementById('filterPopover');
        popover.style.display = 'none';
        fetchCustmorOrder();
    });

    $(document).off('click', ".sel-all-dl-btn").on('click', ".sel-all-dl-btn", function(e) {
        e.preventDefault();
        const chkboxCount = $(".checkbox-input.chk-kitm").length;
        if(chkboxCount != 0){
            const totalCheckedBox = $(".checkbox-input.chk-kitm:checked").length;
            if(chkboxCount == totalCheckedBox) {
            } else {
                $(".checkbox-input.chk-kitm").prop("checked", true).trigger('change');
            }
        }
    });

    $(document).off('click', ".inv_edit_btn").on('click', ".inv_edit_btn", function(e) {
        e.preventDefault();
        const invId = $(this).attr("data-id");
        console.log("Click Invoice Edit btn : ", invId);
        editInvId = invId;

        // show hide dine in and takeaway
        $(".vw-tt-dr").removeClass("hide");
        $(".vw-tt-sk").addClass("hide");
        $(".create_inv_btn").attr("disabled", false);
        $(".event").removeClass("event_ptr");

        if(config.appModeStatus == 0){
            renderOnlineEditInvoiceModal(invId);
        } else {
            renderEditInvoiceModal(invId);
        }
    });

    //open payment receipt modal    
    const $dynamicPendingMenu = $("#dynamicPendingMenu");
    let currentTableIdForMenu = null;
    let currentOrderIdForMenu = null;
    let currentClickedButton = null; 

    function buildPendingMenuHtml(invoiceData, rcptChannels) {
        const invoice = invoiceData.invoice_details;
        let menuHtml = '';
      
        menuHtml += `<h6 class="dropdown-header pt-3 subtitle_2">Amount: ₹${invoice.inv_total_amt.toFixed(2)}</h6>`;
        menuHtml += `<div class="dropdown-divider"></div>`;
        if (invoice.pymt_status == 1) { // Fully Paid
            menuHtml += `<h6 class="dropdown-header text-success">Payment Status: Paid</h6>`;
            menuHtml += `<a class="dropdown-item cp" onclick="openRcptModal(${invoice.id}, 1)"> <span class="material-icons-outlined me-2">receipt_long</span> View Receipt </a>`;
        } else { // Pending Payment
            for (let k = 0; k < rcptChannels.length; k++) {      
                if (rcptChannels[k].is_show == 1) {
                    menuHtml += `<a class="dropdown-item cp" onclick="updateInvoiceRcptFull(${invoice.id}, ${rcptChannels[k].id}, ${invoice.inv_total_amt}, 0)">
                                    ${rcptChannels[k].rcpt_ch}
                                  </a>`;
                }
            }
            menuHtml += `<div class="dropdown-divider mb-0"></div>`;
            menuHtml += `<a class="dropdown-item cp multi-payment-option" href="#"> Multi Payment </a>`;
        }
        //menuHtml += `<div class="dropdown-divider my-0"></div>`;
        menuHtml += `<a class="dropdown-item cp free-table-option" href="#">Free Table</a>`;
        
        return menuHtml;
    }
    
    $(document).off("contextmenu", ".resto-tbl-card").on("contextmenu", ".resto-tbl-card.close-tbl", function(e) {
        e.preventDefault();

        const $clickedButton = $(this);
        currentClickedButton = $clickedButton; // Store reference to the button
        currentTableIdForMenu = $clickedButton.data("tbl-id");

        $dynamicPendingMenu.css({
                top: e.pageY,
                left: e.pageX,
                display: 'block'
            }).html('<a class="dropdown-item continue-table-option cp"> <span class="material-icons-outlined me-2">fastfood</span> Continue Table</a>');
    });

    function changeRunningTable(tableId){
        ChangeRunningTable(parseInt(tableId))
        .then(res => {       
            if (res.success) {
                fetchTables();

                Toast.fire({
                    icon: "success",
                    title: res.message,
                });

            } else {
                console.error("ChangeRunningTable Table go error",  res)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error ChangeRunningTable: " + err );
        })
        .finally(() => {
            window.hideLoading();
        });
    }

    $(document).off("click", "#table_container .pending-rc-tbl").on("click", "#table_container .pending-rc-tbl", function (e) {
        e.preventDefault();
        e.stopPropagation(); 

        $("#dynamicPendingMenu").hide(); 
        
        const $clickedButton = $(this);
        currentClickedButton = $clickedButton; // Store reference to the button

        currentTableIdForMenu = $clickedButton.data("tbl-id");
        currentOrderIdForMenu = $clickedButton.data("order-id");
        
        callbackfetchSales = function(){
            fetchTables();
        };

        $dynamicPendingMenu.css({
            top: e.pageY,
            left: e.pageX,
            display: 'block'
        }).html('<div class="dropdown-item"><div class="spinner-border spinner-border-sm text-primary me-2" role="status"><span class="sr-only">Loading...</span></div> Loading options...</div>');

        GetInvoiceByInvId(currentOrderIdForMenu)
        .then(res => {
            if (res.success) {
                const resData = res.data;
                const rcptChannels = JSON.parse(localStorage.getItem('receiptChannels')) || [];

                const menuHtml = buildPendingMenuHtml(resData, rcptChannels);
                $dynamicPendingMenu.html(menuHtml); 
                
                adjustDropdownPosition($dynamicPendingMenu, e.pageX, e.pageY);

            } else {
                console.error("get Invoice time go error",  res.message);
                $dynamicPendingMenu.html(`<div class="dropdown-item text-danger">Error: ${res.message}</div>`);
                Toast.fire({icon: "error", title: res.message});
            }
        })
        .catch(err => {
            console.error("get Catch GetInvoiceByTableId time go error",  err);
            $dynamicPendingMenu.html(`<div class="dropdown-item text-danger">Server Error!</div>`);
            Toast.fire({icon: "error", title: "Server Error! refresh after try"});
        })
        .finally(() => {
            // Any final actions after fetch
        });
    });

    

    $(document).on("click", function(event) {
        if ($dynamicPendingMenu.is(":visible") && !$(event.target).closest("#dynamicPendingMenu").length) {
            $dynamicPendingMenu.hide();
            currentTableIdForMenu = null; 
            currentOrderIdForMenu = null;
            currentClickedButton = null;
            console.log("Dynamic pending menu hidden (click outside).");
        }
    });

    $dynamicPendingMenu.on("click", ".dropdown-item", function(event) {
        event.preventDefault();
        
        const clickedOption = $(this);
        
        if (clickedOption.hasClass("free-table-option")) {
            selectedTableId = currentTableIdForMenu;
            freeTable();
        } else if (clickedOption.hasClass("multi-payment-option")) {
            $("#cust_table_id").val(currentTableIdForMenu);
            $("#cust_order_id").val(currentOrderIdForMenu);
            $("#free_table_id").show();
            getRcptDetaisInvoice(currentOrderIdForMenu);
        } else if (clickedOption.hasClass("continue-table-option")) {
            changeRunningTable(currentTableIdForMenu);
        }

        $dynamicPendingMenu.hide();
        currentTableIdForMenu = null;
        currentOrderIdForMenu = null;
        currentClickedButton = null;
    });
    
    function adjustDropdownPosition($menu, originalX, originalY) {
        const viewportWidth = $(window).width();
        const viewportHeight = $(window).height();
        const menuWidth = $menu.outerWidth();
        const menuHeight = $menu.outerHeight();

        let newX = originalX;
        let newY = originalY;

        if (originalX + menuWidth > viewportWidth - 20) {
            newX = viewportWidth - menuWidth - 20;
        }
        if (originalY + menuHeight > viewportHeight - 20) { 
            newY = viewportHeight - menuHeight - 20;
        }
        
       
        if (newX < 10) newX = 10;
        if (newY < 10) newY = 10;


        $menu.css({
            top: newY + 'px',
            left: newX + 'px'
        });
    }

    $(document).off("click",'.rldOMS').on("click",'.rldOMS', function(e) {
        e.preventDefault();   
        console.log("clicked reload tables");
        fetchTables();
    });

    $(document).off("change", "#select_tab_sections").on("change", "#select_tab_sections", function (e) {
        e.preventDefault();
        const sectionId = $(this).val();
        changeSection(sectionId);
    });

    $(document).off("click",'.inv_print_btn').on("click",'.inv_print_btn', function(e) {
        e.preventDefault();   
        console.log("clicked reload tables");
        const invId = $(this).attr('data-id'); 

        const parsedInvId = parseInt(invId, 10);

        if (isNaN(parsedInvId) || parsedInvId === 0) { // Check for invalid/zero ID
            console.error("Invalid Invoice ID for printing:", invId);
            Toast.fire({
                icon: 'error',
                title: 'Invalid Invoice ID for printing. Please refresh.'
            });
            return;
        }
        
        printInvoice(invId);
    });

    $(document).off("click",'.tab_section-pill').on("click",'.tab_section-pill', function(e) {
        e.preventDefault();
        $('.tab_section-pill').removeClass('active');
        $('.tab_section').prop('checked', false);
        
        $(this).addClass('active');
        const $radio = $(this).find('input.tab_section');
        $radio.prop('checked', true);
        
        const sectionId = $radio.val();
        changeSection(sectionId);
    });

    
    $(document).off("click", ".reserved_table").on("click", ".reserved_table", function () {
        const tblId = $(this).attr("res_table_id");
        doReserverdTable(tblId, 4, 1);
    });

    $(document).off("click", ".unreserved_table").on("dblclick", ".unreserved_table", function () {
        const tblId = $(this).attr("res_table_id");
        doReserverdTable(tblId, 1, 1);
    });


    $(document).off("dblclick", ".reserve-tbl").on("dblclick", ".reserve-tbl", function () {
        const tblId = $(this).data("tbl-id");
        doReserverdTable(tblId, 1, 2);
    });

    $(document).off("click", ".up_box_show_key").on("click",'.up_box_show_key', function () {
        console.log("click up_box_show_key")
        $('.open_invoice_detail_box').removeClass('hide');
        $('.up_box_show').addClass('hide');
    });

    $(document).off("click", ".down_box_show_key").on("click",'.down_box_show_key', function () {
        console.log("click down_box_show_key")
        $('.open_invoice_detail_box').addClass('hide');
        $('.up_box_show').removeClass('hide');
    });

    $(document).off("click",'.ts-btn, .noi-btn').on("click",'.ts-btn, .noi-btn', function(e) {
        e.preventDefault();
        $('.dash-static-btn').removeClass('active');
        $(this).addClass('active');
        $('.left-pos-container').hide();
        $('.pos-order-container').hide();
        $('.sales-inv-container').show();

        $('.sales-inv-container .title-value').html("All Sales");
        fetchSalesInvoice(-1);
        ShowInvoiceReportScreen();
    });

    $(document).off("click",'.tc-btn').on("click",'.tc-btn', function(e) {
        e.preventDefault();
        $('.dash-static-btn').removeClass('active');
        $(this).addClass('active');
        $('.left-pos-container').hide();
        $('.pos-order-container').hide();
        $('.sales-inv-container').show();
        $('.sales-inv-container .title-value').html("Settled Invoices");
        fetchSalesInvoice(1);
        ShowInvoiceReportScreen();
    });

    $(document).off("click",'.pc-btn').on("click",'.pc-btn', function(e) {
        e.preventDefault();
        $('.dash-static-btn').removeClass('active');
        $(this).addClass('active');
        $('.left-pos-container').hide();
        $('.pos-order-container').hide();
        $('.sales-inv-container').show();
        $('.sales-inv-container .title-value').html("Pending Collection");
        fetchSalesInvoice(0);
        ShowInvoiceReportScreen();
    });

    $(document).off("click",'.rcpt-wise-btn').on("click",'.rcpt-wise-btn', function(e) {
        e.preventDefault();
        $('.progress-card').removeClass('active');
        $(this).addClass('active');
        const rcptAccId = $(this).data('rcpt-id');
        const rcptName = $(this).data('rcpt-name');
        $('.left-pos-container').hide();
        $('.pos-order-container').hide();
        $('.sales-inv-container').show();
        $('.sales-inv-container .title-value').html("Settled Invoices ("+rcptName+")");
        fetchSalesInvoice(1, rcptAccId);
        ShowInvoiceReportScreen();
    });

    $(document).off("click", ".cls-pen-inv-btn").on("click",'.cls-pen-inv-btn', function(e) {
        console.log("Click on Close Pending Invoice Button");
        e.preventDefault();
        hideReportScreen();
        popUIState();
    });

    function hideReportScreen(){
        $('.dash-static-btn').removeClass('active');
        $('.sales-inv-container').hide();
        $('.pos-order-container').hide();
        $('.left-pos-container').show();
        window.callbackfetchSales = null
    }
    window.hideReportScreen = hideReportScreen;

    $(document).off("click", ".mark-dl-btn").on("click", ".mark-dl-btn", function(e) {
        e.preventDefault();
        
        const deliveryStatus = 1;

        // Get all checked KOT IDs
        const kotIDs = $(".checkbox-input.chk-kitm:checked").map(function() {
            return $(this).data('kot-id');
        }).get();
        
        if (kotIDs.length === 0) {
            Toast.fire({
                icon: "error",
                title: "Please select at least one item to mark as delivered",
            });
            return;
        }

        console.log("Send Params KOT IDs for delivery:", kotIDs, deliveryStatus);

        // On confirmation, update status
        UpdateDeliveryItemStatus(kotIDs, deliveryStatus)
        .then((res) => {
            if (res.success) {
                Toast.fire({
                    icon: "success",
                    title: "Items marked as delivered successfully",
                });
            } else {
                Toast.fire({
                    icon: "error",
                    title: 'Failed to update delivery status: ' + res.message,
                });
            }
            
            $(".mark-dl-btn").text(`Mark Delivery`)
            $(".mark-delivery-btn").hide();
            fetchPendingKitchenKots(); // Refresh the display
        })
        .catch(error => {
            Toast.fire({
                icon: "error",
                title: 'Failed to update delivery status: ' + error,
            });
        });
    });
    
    $(document).off("click", "#syncCaptain").on("click", "#syncCaptain", function(e) {
        e.stopPropagation();
        e.preventDefault();
        
        console.log("Sync Captain Clicked! Dropdown remains open.");
        $(this).addClass('rotate');
        // On confirmation, update status
        SyncCaptain()
        .then((res) => {
            $(this).removeClass('rotate');
            if (res.success) {
                renderCaptainList();
                const dropdownToggle = $(this).closest('.dropdown').find('.dropdown-toggle');
                setTimeout(() => {
                        dropdownToggle.dropdown('hide'); // Close dropdown (forces recalculation on next open)
                        dropdownToggle.dropdown('show'); // Re-open dropdown (with new height calculation)
                }, 400);
            } else {
                Toast.fire({
                    icon: "error",
                    title: 'Failed to update delivery status: ' + res.message,
                });
            }            
        })
        .catch(error => {
            $(this).removeClass('rotate');
            Toast.fire({
                icon: "error",
                title: 'Failed to update delivery status: ' + error,
            });
        });
    });
    
    //special inst
    $(document).off("click", ".posSpecialInst").on("click", ".posSpecialInst", function(e) {
        e.preventDefault();
        const $button = $(this);
        const instName = $button.data("itemname");
        
        // Toggle active state
        $button.toggleClass('active');
        const isActive = $button.hasClass('active');
        
        // Get current values
        let currentValues = $("#spinst_array_list").val();
        let valuesArray = currentValues ? currentValues.split(",") : [];
        
        // Update the array
        if (isActive) {
            // Add if not already present
            if (!valuesArray.includes(instName)) {
                valuesArray.push(instName);
            }
        } else {
            // Remove if present
            valuesArray = valuesArray.filter(item => item.trim() !== instName);
        }
        
        // Update the fields
        const updatedValue = valuesArray.join(", ");
        $("#spinst_array_list").val(updatedValue); // Display with nice formatting
        
        // Optional: Update button appearance based on state
        $button.attr('aria-pressed', isActive);
    });

    
    // --- Running Table Right click to open menu ---
    const $customMenu = $("#customContextMenu");
    let currentRTableId = null; 

    $(document).off("contextmenu", ".resto-tbl-card.running-tbl").on("contextmenu", ".resto-tbl-card.running-tbl", function(event) {
        event.preventDefault(); 

        const card = $(this);
        currentRTableId = card.data("tbl-id");

        $customMenu.css({
            top: event.pageY,
            left: event.pageX,
            display: 'block' 
        });
    });

    $(document).on("click", function(event) {
        if ($customMenu.is(":visible") && !$(event.target).closest("#customContextMenu").length) {
            $customMenu.hide();
            currentRTableId = null; 
        }
    });

    $customMenu.on("click", ".dropdown-item", function(event) {
        event.preventDefault(); 
        $customMenu.hide();

        const clickedOption = $(this);

        if (clickedOption.hasClass("move-table-option")) {
            openMoveTableModal(currentRTableId);
        } else if (clickedOption.hasClass("close-table-option")) {
            ClosedTable(parseInt(currentRTableId))
            .then(res => {               
                if (res.success) {
                    fetchTables();
                    Toast.fire({
                        icon: "success",
                        title: res.message,
                    });
                } else {
                    Toast.fire({
                        icon: "error",
                        title: res.message
                    });
                }
            })
            .catch(err => {
                console.warn("Error ClosedTable: " + err );
            })
            .finally(() => {
                window.hideLoading();
            });
        } else if (clickedOption.hasClass("close-context-menu")) {
            console.log("Cancel clicked.");
        }

        currentRTableId = null; 
    });
    
    $customMenu.on("contextmenu", function(event) {
        event.preventDefault(); 
    });

    $(document).on('contextmenu', '.resto-tbl-card.running-tbl', function() {
        $('.dropdown-menu.show').removeClass('show'); 
    });
});

window.callbackfetchSales = null
window.callbackAnyMdl = null
window.smlActiveOrder = true

function fetchSalesInvoice(filterType = 0, rcptAccId = 0) {
    callbackfetchSales = function(){
        fetchSalesInvoice(filterType, rcptAccId);
        fetchTables();
    };
    if(config.appModeStatus == 0){
        $.ajax({
            url: ApiBasePath + "get_sales_inv",
            type: "POST",
            data: {
                frm_date: (OMSdate),
                to_date: (OMSdate),
                day_flag: DayCloseFlag,
                pymt_status: filterType,
                rcpt_acc_id: rcptAccId,
            },
            dataType: "json",
            beforeSend: function () {
                $("#pleaseWaitDialog").modal();
            },
            success: function (resp) {
                if (resp.status == 1) {
                    const invContainer = $('#sales_inv_table');
                    var invoiceData = resp.data.pending_invoice || [];
                    var html_data = "";
                    invoiceData.forEach(invoice => {

                        if(localStorage.getItem('receiptChannels')) {
                            var rcpt_channels = JSON.parse(localStorage.getItem('receiptChannels'));
                            var html_rcpt = "";
                            for (let k = 0; k < rcpt_channels.length; k++) {      
                                if(rcpt_channels[k].is_show == 1) {
                                    html_rcpt += `<div class="dropdown-item cp" onclick="updateInvoiceRcptFull(${invoice.id},${rcpt_channels[k].id},${invoice.inv_amt}, 1)">${rcpt_channels[k].rcpt_ch}</div>`;
                                }
                            }                                
                        }

                        let rcptButtonHtml = '';
                        if(invoice.pymt_status == 1) {
                            rcptButtonHtml = `<div class="cp" onclick="openRcptModal(${invoice.id}, 1)"><span class="material-icons-sharp text-success">check_circle</span></div>`;
                        } else {
                            rcptButtonHtml = `<div class="btn-group pending_pym_div">
                                <div class="cp dropdown-toggle" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false"><span class="material-icons-sharp text-warning">access_time_filled</span> </div>
                                <div class="dropdown-menu" style="left:auto;right:0;">
                                    ${html_rcpt}
                                <div class="dropdown-divider"></div>
                                <div class="dropdown-item cp" onclick="openRcptModal(${invoice.id}, 1)">Multi Payment</div>
                                </div>
                            </div>`;
                        }

                        // Build the table row
                        html_data += `
                        <tr>
                            <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${date_formate_invoice( DayCloseFlag == 0 ? invoice.inv_date : invoice.inv_date)}</td>
                            <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${invoice.inv_no}</td>
                            <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${invoice.tab_label}</td>
                            <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${invoice.cust_name}</td>
                            <td class="table_td_custom cp text-right" onclick="openInvDetails(${invoice.id})">₹${invoice.inv_amt}</td>
                            <td class="table_td_custom text-right">
                                <div class="d-flex justify-content-end align-items-center">
                                    ${rcptButtonHtml}
                                </div>                            
                            </td>
                        </tr>`;

                    });

                    $("#sales_inv_table tbody").html("");

                    invContainer.dataTable().fnClearTable();
                    invContainer.dataTable().fnDestroy();
                    invContainer.DataTable().destroy();

                    $("#sales_inv_table tbody").html(html_data);

                    invContainer.DataTable({
                        searching: false,
                        paging: true,
                        lengthChange: true,
                        ordering: true,
                        info: false,
                        // Set the vertical scrolling height in pixels
                        "scrollY": "100vh",
                        autoWidth: false,
                        responsive: true,
                        tabIndex: true,
                        dom: '<"float-left"B><"float-right"f>rt<"row"<"col-sm-4"l><"col-sm-4"i><"col-sm-4"p>>',
                        //order: [[0, "desc"]],
                        columnDefs: [
                            {
                                targets: [5],
                                orderable: false,
                            },
                            { 
                                type: 'sortStrNum',
                                targets: 2 // Apply to first column
                            },
                            {
                                targets: [1,4],
                                type: 'num',
                                render: function(data, type, row) {
                                    if (type === 'sort' || type === 'type') {
                                        const numericValue = parseInt(data.replace(/[^\d.-]/g, '')) || 0;
                                        return numericValue;
                                    }
                                    return data;
                                }
                            }
                        ],
                    });

                } else {
                    Toast.fire({
                        icon: "error",
                        title: resp.message,
                    });
                }
            
            },
            error: function (resp) {
                
            },
            complete: function(){
                $("#pleaseWaitDialog").modal('hide');
            }
        });
    } else {
        GetInvoiceList(parseInt(filterType), parseInt(rcptAccId))
        .then(resp => {
            console.log("Fetch Invoice Details ====> res: ", resp)
            if (resp.success) {
                const resData = resp.data;
                const invContainer = $('#sales_inv_table');
                var invoiceData = resp.data.invoices || [];
                var html_data = "";
                invoiceData.forEach(invoice => {
                    if(localStorage.getItem('receiptChannels')){
                        var rcpt_channels = JSON.parse(localStorage.getItem('receiptChannels'));
                        var html_rcpt = "";
                        for (let k = 0; k < rcpt_channels.length; k++) {      
                            if(rcpt_channels[k].is_show == 1){
                                html_rcpt += `<div class="dropdown-item cp" onclick="updateInvoiceRcptFull(${invoice.id},${rcpt_channels[k].id},${invoice.inv_total_amt}, 0)">${rcpt_channels[k].rcpt_ch}</div>`;
                            }
                        }                                
                    }

                    let rcptButtonHtml = '';
                    if(invoice.pymt_status == 1){
                        rcptButtonHtml = `<div class="cp" onclick="openRcptModal(${invoice.id}, 0)"><span class="material-icons-sharp text-success">check_circle</span></div>`;
                    } else {
                        rcptButtonHtml = `<div class="btn-group pending_pym_div">
                            <div class="cp dropdown-toggle" data-toggle="dropdown" aria-haspopup="true" aria-expanded="false"><span class="material-icons-sharp text-warning">access_time_filled</span> </div>
                            <div class="dropdown-menu" style="left:auto;right:0;">
                                ${html_rcpt}
                            <div class="dropdown-divider"></div>
                            <div class="dropdown-item cp" onclick="openRcptModal(${invoice.id}, 0)">Multi Payment</div>
                            </div>
                        </div>`;
                    }

                    // Build the table row
                    html_data += `
                    <tr>
                        <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${date_formate_invoice(invoice.inv_date)}</td>
                        <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${invoice.inv_no}</td>
                        <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${invoice.tab_label}</td>
                        <td class="table_td_custom cp" onclick="openInvDetails(${invoice.id})">${invoice.cust_name}</td>
                        <td class="table_td_custom cp text-right" onclick="openInvDetails(${invoice.id})">₹${invoice.inv_total_amt}</td>
                        <td class="table_td_custom text-right">
                            <div class="d-flex justify-content-end align-items-center">
                                ${rcptButtonHtml}
                            </div>                            
                        </td>
                    </tr>`;

                });

                $("#sales_inv_table tbody").html("");

                invContainer.dataTable().fnClearTable();
                invContainer.dataTable().fnDestroy();
                invContainer.DataTable().destroy();

                $("#sales_inv_table tbody").html(html_data);

                invContainer.DataTable({
                    searching: false,
                    paging: true,
                    lengthChange: true,
                    ordering: true,
                    info: false,
                    autoWidth: false,
                    responsive: true,
                    tabIndex: true,
                    dom: '<"float-left"B><"float-right"f>rt<"row"<"col-sm-4"l><"col-sm-4"i><"col-sm-4"p>>',
                    //order: [[0, "desc"]],
                    columnDefs: [
                        {
                            targets: [5],
                            orderable: false,
                        },
                        { 
                            type: 'sortStrNum',
                            targets: 2 // Apply to first column
                        },
                        {
                            targets: [1,4],
                            type: 'num',
                            render: function(data, type, row) {
                                if (type === 'sort' || type === 'type') {
                                    const numericValue = parseInt(data.replace(/[^\d.-]/g, '')) || 0;
                                    return numericValue;
                                }
                                return data;
                            }
                        }
                    ],
                });
            } else {
                console.error("get Invoice time go error",  resp.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error GetInvoiceList: " + err );
        })
        .finally(() => {

        });
    }
}
window.fetchSalesInvoice = fetchSalesInvoice

function openRcptModal(invoice_id, onlineMode = 0){
    callbackAnyMdl = function(){
        if (typeof callbackfetchSales === "function") {
            callbackfetchSales();
        }
        callbackAnyMdl = null;
    };
    if(onlineMode == 0){
        getRcptDetaisInvoice(invoice_id);
    } else {
        getRcptDetaisInvoiceOnline(invoice_id);
    }
}
window.openRcptModal = openRcptModal

function openInvDetails(invId){
    if(config.appModeStatus == 0) {
        renderOnlineInvoiceDetails(invId);
    } else {
        renderOfflineInvoiceDetails(invId);
    }

}
window.openInvDetails = openInvDetails;

function renderOfflineInvoiceDetails(invId) {
    $("#invoiceDetailsModal").modal("show");

    GetInvoiceByInvId(invId)
    .then(res => {
        //console.log("Fetch Invoice Details ====> res: ", res)
        if (res.success) {
            const resData = res.data;

            const { invoice_details: inv_d, kot_instance: order_details } = resData;

            if (!inv_d) {
                Toast.fire({
                    icon: 'error',
                    title: "Invoice details not found in the response."
                });
                $("#invoiceDetailsModal").modal("hide");
                return;
            }

            const canEditInvoice = true;
            const invEditButton = $(".inv_edit_btn");
            invEditButton.attr("data-id", inv_d.id);
            
            $(".inv_print_btn").attr("data-id", inv_d.id); 

            $("#ds_inv_no").html(inv_d.inv_no);
            var inv_time_24 = "";
            if (inv_d.inv_date) {
                var parts = inv_d.inv_date.split(" ");
                if (parts.length > 1) {
                    var timeParts = parts[1].split(":");
                    if (timeParts.length >= 2) {
                        inv_time_24 = timeParts[0] + ":" + timeParts[1]; // HH:MM
                    }
                }
            }
            $("#ds_inv_time").html(inv_time_24);
            $("#ds_inv_date").html(date_formate_invoice(inv_d.inv_date));
            // $("#ds_inv_time").html(get_time(inv_d.inv_date));
            $("#ds_created_name").html(inv_d.short_name);            
            $("#ds_rc_created").html(inv_d.pymt_rcvd_by);
            $("#ds_cust_name").html(inv_d.cust_name);
            $("#ds_cust_mobile").html(inv_d.cust_mobile);
            $("#ds_no_of_pple").html(inv_d.no_of_ppl);
            $("#ds_gst_no").html(inv_d.cust_gst_no);
            $("#ds_address").html(inv_d.cust_add);

            if (!inv_d.cust_add || String(inv_d.cust_add).trim() === "") {
                $("#ds_address_row").hide();
            } else {
                $("#ds_address_row").show();
            }
            if (!inv_d.cust_gst_no || String(inv_d.cust_gst_no).trim() === "") {
                $("#ds_gst_row").hide();
            } else {
                $("#ds_gst_row").show();
            }
            $("#ds_tab_lable").html(getTableSvgColorHtml(inv_d.order_type, inv_d.tab_label));

            $("#ds_rcpt_collection").html("");
            let isPaid = false;

            const rcptChannelsMap = {}; 
            if (localStorage.getItem('receiptChannels')) {
                const rcpt_channels = JSON.parse(localStorage.getItem('receiptChannels'));
                if (Array.isArray(rcpt_channels)) {
                    for (let k = 0; k < rcpt_channels.length; k++) {
                        rcptChannelsMap[rcpt_channels[k].id] = rcpt_channels[k].rcpt_ch;
                    }
                }
            }

            const rcptDetails = JSON.parse(inv_d.receipt || "[]") || [];
            if (rcptDetails && rcptDetails.length > 0) {
                const html_rcpt_fragments = rcptDetails.map(receipt =>  {
                    const channelName = rcptChannelsMap[receipt.acc_id] || "Unknown Channel";
                    return `
                    <div class="rcpt-chip">
                        <div>${channelName}</div>
                        <div class='divider-h'></div>
                        <div>₹${parseFloat(receipt.amt || 0).toFixed(2)}</div>
                    </div>`;
                });
                $("#ds_rcpt_collection").append(html_rcpt_fragments.join(''));
                isPaid = true;
            }
            $("#inv_ncv_edit").prop('disabled', isPaid);

            let html_all_items_flat = "";

            if (order_details && order_details.length > 0) {
                order_details.forEach(orderKot => {
                    if (orderKot.item && orderKot.item.length > 0) {
                        orderKot.item.forEach(kotItem => {
                            const itemDeleted = kotItem.soft_delete || 0;
                            if (itemDeleted == 0) {
                                const itemQty = parseInt(kotItem.item_qty || 0);
                                const itemPrice = parseFloat(kotItem.item_price || 0);
                                const itemTotalPrice = (itemQty * itemPrice).toFixed(2);

                                const itemRowHtml = `
                                    <tr>
                                        <td class="table_td_text_sm table_td_sm" scope="row">${kotItem.item_name}</td>
                                        <td class="table_td_text_sm table_td_sm text-center">${itemQty}</td>
                                        <td class="table_td_text_sm table_td_sm text-right">₹${itemPrice.toFixed(2)}</td>
                                        <td class="table_td_text_sm table_td_sm text-right">₹${itemTotalPrice}</td>
                                    </tr>
                                `;
                                html_all_items_flat += itemRowHtml;
                            }
                        });
                    }
                });
            }
            $("#all_item").html(html_all_items_flat);

            // --- Populate Invoice Footer Details ---
            let html_invoice_foot_data = `
                <tr>
                    <td class="table_td_text_sm table_td_sm text-right"></td>
                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">Total Amount:</td>
                    <td class="table_td_text_sm table_td_sm text-right" id="ds_total">₹${parseFloat(inv_d.item_total_amt || 0).toFixed(2)}</td>
                </tr>
                <tr>
                    <td class="table_td_text_sm table_td_sm text-right"></td>
                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">Discount:</td>
                    <td class="table_td_text_sm table_td_sm text-right" id="ds_disc">₹${parseFloat(inv_d.inv_disc || 0).toFixed(2)}</td>
                </tr>
                <tr>
                    <td class="table_td_text_sm table_td_sm"></td>
                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">Sub Total:</td>
                    <td class="table_td_text_sm table_td_sm text-right" id="ds_sub_tot">₹${parseFloat(inv_d.inv_amt_bf_tax || 0).toFixed(2)}</td>
                </tr>
            `;

            if (inv_d.inv_tax) {
                try {
                    const taxes = JSON.parse(inv_d.inv_tax);
                    if (Array.isArray(taxes)) {
                         taxes.forEach(tax => {
                            html_invoice_foot_data += `
                                <tr>
                                    <td class="table_td_text_sm table_td_sm text-right"></td>
                                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">
                                        ${tax.tax} @ ${tax.tax_rate}% :
                                    </td>
                                    <td class="table_td_text_sm table_td_sm text-right" id="ds_sgst">₹${parseFloat(tax.tax_amt || 0).toFixed(2)}</td>
                                </tr>
                            `;
                        });
                    }
                } catch (e) {
                    console.error("Error parsing inv_d.inv_tax:", e);
                    Toast.fire({
                        icon: 'warning',
                        title: "Failed to display tax details due to data format."
                    });
                }
            }
            
            // html_invoice_foot_data += `
            //     <tr>
            //         <td class="table_td_text table_td_sm primary_bg_50"></td>
            //         <td class="table_td_text table_td_sm text-right primary_bg_50 primary_500i" colspan="2">Grand Total:</td>
            //         <td class="table_td_text table_td_sm text-right primary_bg_50 primary_500i" id="ds_inv_amt">₹${parseFloat(inv_d.inv_total_amt || 0).toFixed(2)}</td>
            //     <tr>`;

            $("#invoice_total_details").html(html_invoice_foot_data);

            // --- Populate Customer Category ---
            const custCatString = localStorage.getItem("cust_cat");
            if (custCatString) {
                try {
                    const cust_cat = JSON.parse(custCatString);
                    if (Array.isArray(cust_cat) && cust_cat.length > 0) {
                        const matchedCat = cust_cat.find(cat => inv_d.cust_cat_id == cat.id);
                        if (matchedCat) {
                            $("#ds_cust_cat").html(matchedCat.cust_cat);
                        } else {
                            $("#ds_cust_cat").html("N/A");
                        }
                    }
                } catch (e) {
                    console.error("Error parsing cust_cat from localStorage:", e);
                    $("#ds_cust_cat").html("Error");
                }
            } else {
                $("#ds_cust_cat").html("N/A");
            }

        }
    })
    .catch(err => {
        console.warn("Error renderOfflineInvoiceDetails: " + err );
    })
    .finally(() => {
    });
}
window.renderOfflineInvoiceDetails = renderOfflineInvoiceDetails;

function renderOnlineInvoiceDetails(invId) {
    $("#invoiceDetailsModal").modal("show");
    $(function () {
        $('#invoiceDetailsModal [data-toggle="tooltip"]').tooltip();
    });

    const url = ApiBasePath + "get_inv_details";

    $.ajax({
        url: url,
        type: "POST",
        data: {
            inv_id: invId,
        },
        dataType: "json",
        success: function (data) {
            console.log("Invoice API Response:", data);

            if (!data || !data.data) {
                Toast.fire({
                    icon: 'error',
                    title: "Could not fetch invoice details: Invalid response."
                });
                $("#invoiceDetailsModal").modal("hide");
                return;
            }

            const { inv_details: inv_d, rcpt_details: rcpt_ch, order_details } = data.data;

            if (!inv_d) {
                Toast.fire({
                    icon: 'error',
                    title: "Invoice details not found in the response."
                });
                $("#invoiceDetailsModal").modal("hide");
                return;
            }

            const canEditInvoice = true;
            const invEditButton = $(".inv_edit_btn");
            invEditButton.attr("data-id", inv_d.id);
            
            $(".inv_print_btn").attr("data-id", inv_d.id); 

            $("#ds_inv_no").html(inv_d.inv_no);
            // var inv_date = date_formate_invoice(inv_d.inv_date);
            var inv_time_24 = "";
            if (inv_d.inv_date) {
                var parts = inv_d.inv_date.split(" ");
                if (parts.length > 1) {
                    var timeParts = parts[1].split(":");
                    if (timeParts.length >= 2) {
                        inv_time_24 = timeParts[0] + ":" + timeParts[1]; // HH:MM
                    }
                }
            }
            $("#ds_inv_date").html(date_formate_invoice(inv_d.inv_date));
            $("#ds_inv_time").html(inv_time_24);
            // $("#ds_inv_time").html(get_time(inv_d.inv_date));
            $("#ds_created_name").html(inv_d.inv_by);
            $("#ds_rc_created").html(inv_d.pymt_rcvd_by);
            $("#ds_cust_name").html(inv_d.cust_name);
            $("#ds_cust_mobile").html(inv_d.cust_mobile);
            $("#ds_no_of_pple").html(inv_d.no_of_ppl);
            $("#ds_gst_no").html(inv_d.cust_gst_no);
            $("#ds_address").html(inv_d.cust_add);
            if (!inv_d.cust_add || String(inv_d.cust_add).trim() === "") {
                $("#ds_address_row").hide();
            } else {
                $("#ds_address_row").show();
            }
            if (!inv_d.cust_gst_no || String(inv_d.cust_gst_no).trim() === "") {
                $("#ds_gst_row").hide();
            } else {
                $("#ds_gst_row").show();
            }
            $("#ds_tab_lable").html(getTableSvgColorHtml(inv_d.order_type, inv_d.tab_label));

            $("#ds_rcpt_collection").html("");
            let isPaid = false;
            if (rcpt_ch && rcpt_ch.length > 0) {
                const html_rcpt_fragments = rcpt_ch.map(receipt => `
                    <div class="rcpt-chip">
                        <div>${receipt.name}</div>
                        <div class='divider-h'></div>
                        <div>₹${parseFloat(receipt.amount || 0).toFixed(2)}</div>
                    </div>
                `);
                $("#ds_rcpt_collection").append(html_rcpt_fragments.join(''));
                isPaid = true;
            }
            $("#inv_ncv_edit").prop('disabled', isPaid);

            let html_all_items_flat = "";

            if (order_details && order_details.length > 0) {
                order_details.forEach(orderKot => {
                    if (orderKot.kots && orderKot.kots.length > 0) {
                        orderKot.kots.forEach(kotItem => {
                            const itemQty = parseInt(kotItem.qty || 0);
                            const itemPrice = parseFloat(kotItem.price || 0);
                            const itemTotalPrice = (itemQty * itemPrice).toFixed(2);

                            const itemRowHtml = `
                                <tr>
                                    <td class="table_td_text_sm table_td_sm" scope="row">${kotItem.item_name}</td>
                                    <td class="table_td_text_sm table_td_sm text-center">${itemQty}</td>
                                    <td class="table_td_text_sm table_td_sm text-right">₹${itemPrice.toFixed(2)}</td>
                                    <td class="table_td_text_sm table_td_sm text-right">₹${itemTotalPrice}</td>
                                </tr>
                            `;
                            html_all_items_flat += itemRowHtml;
                        });
                    }
                });
            }
            $("#all_item").html(html_all_items_flat);

            let html_invoice_foot_data = `
                <tr>
                    <td class="table_td_text_sm table_td_sm text-right"></td>
                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">Total Amount:</td>
                    <td class="table_td_text_sm table_td_sm text-right" id="ds_total">₹${parseFloat(inv_d.total_amt || 0).toFixed(2)}</td>
                </tr>
                <tr>
                    <td class="table_td_text_sm table_td_sm text-right"></td>
                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">Discount:</td>
                    <td class="table_td_text_sm table_td_sm text-right" id="ds_disc">₹${parseFloat(inv_d.inv_disc || 0).toFixed(2)}</td>
                </tr>
                <tr>
                    <td class="table_td_text_sm table_td_sm"></td>
                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">Sub Total:</td>
                    <td class="table_td_text_sm table_td_sm text-right" id="ds_sub_tot">₹${parseFloat(inv_d.amt_bf_tax || 0).toFixed(2)}</td>
                </tr>
            `;

            if (inv_d.inv_tax) {
                try {
                    const taxes = JSON.parse(inv_d.inv_tax);
                    if (Array.isArray(taxes)) {
                         taxes.forEach(tax => {
                            html_invoice_foot_data += `
                                <tr>
                                    <td class="table_td_text_sm table_td_sm text-right"></td>
                                    <td class="table_td_text_sm table_td_sm text-right" colspan="2">
                                        ${tax.tax} @ ${tax.tax_rate}% :
                                    </td>
                                    <td class="table_td_text_sm table_td_sm text-right" id="ds_sgst">₹${parseFloat(tax.tax_amt || 0).toFixed(2)}</td>
                                </tr>
                            `;
                        });
                    }
                } catch (e) {
                    console.error("Error parsing inv_d.inv_tax:", e);
                    Toast.fire({
                        icon: 'warning',
                        title: "Failed to display tax details due to data format."
                    });
                }
            }
            
            // html_invoice_foot_data += `
            //     <tr>
            //         <td class="table_td_text table_td_sm primary_bg_50"></td>
            //         <td class="table_td_text table_td_sm text-right primary_bg_50 primary_500i" colspan="2">Grand Total:</td>
            //         <td class="table_td_text table_td_sm text-right primary_bg_50 primary_500i" id="ds_inv_amt">₹${parseFloat(inv_d.inv_amt || 0).toFixed(2)}</td>
            //     <tr>`;

            $("#invoice_total_details").html(html_invoice_foot_data);
            $("#ds_inv_amt").html("₹"+parseFloat(inv_d.inv_amt).toFixed(2));
            const custCatString = localStorage.getItem("cust_cat");
            if (custCatString) {
                try {
                    const cust_cat = JSON.parse(custCatString);
                    if (Array.isArray(cust_cat) && cust_cat.length > 0) {
                        const matchedCat = cust_cat.find(cat => inv_d.cust_cat_id == cat.id);
                        if (matchedCat) {
                            $("#ds_cust_cat").html(matchedCat.cust_cat);
                        } else {
                            $("#ds_cust_cat").html("N/A");
                        }
                    }
                } catch (e) {
                    console.error("Error parsing cust_cat from localStorage:", e);
                    $("#ds_cust_cat").html("Error");
                }
            } else {
                $("#ds_cust_cat").html("N/A");
            }

        },
        error: function (jqXHR, textStatus, errorThrown) {
            let errorMessage = "An unknown error occurred while fetching invoice. Please contact support.";
            if (jqXHR.status === 400) {
                errorMessage = "Invalid invoice ID provided.";
            } else if (jqXHR.status === 404) {
                errorMessage = "Invoice not found.";
            } else if (jqXHR.status === 500) {
                errorMessage = "Server error occurred. Please try again later.";
            } else if (jqXHR.responseJSON && jqXHR.responseJSON.message) {
                 errorMessage = jqXHR.responseJSON.message;
            }

            console.error("AJAX Error in displayInvoice:", textStatus, errorThrown, jqXHR);
            Toast.fire({
                icon: 'error',
                title: errorMessage
            });
            $("#invoiceDetailsModal").modal("hide");
        },
        complete: function() {
            // Optional: Hide a loading spinner here
        }
    });
}
window.renderOnlineInvoiceDetails = renderOnlineInvoiceDetails;

function printInvoice(invId) {
    const printerSettingsString = localStorage.getItem('restoPrinterSettings');
    const printerSettings = printerSettingsString ? JSON.parse(printerSettingsString) : {};

    if(!printerSettings.saved_settings){
        $("#printer_box_dialog").modal("show");
        after_save_call_function = "printInvoice|" + invId;
        return false;
    }

    console.log("Print Invoice Id : ", invId);

    let isOnlineMode = false
    if(config.appModeStatus == 0) {
        isOnlineMode = true
    }

    console.log("Print Invoice isOnlineMode : ", isOnlineMode);

    PrintInvoice(parseInt(invId), isOnlineMode)
        .then(res => {
            console.log("Print Successfully PrintInvoice ====> res: ", res)
            
            if (res.success) {
                Toast.fire({
                    icon: "success",
                    title: res.message,
                });

            } else {
                console.error("PrintInvoice go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error saving KOT: " + err );
        })
        .finally(() => {
            window.hideLoading();
        });
}
window.printInvoice = printInvoice

function getRcptDetaisInvoice(invId) {

    GetInvoiceByInvId(invId)
    .then(res => {
        console.log("Fetch Invoice Details ====> res: ", res)
        if (res.success) {
            const resData = res.data;

            $("#multipayment_model").modal({
                backdrop: "static",
            });

            $("#rcpt_ch_body").html("");

            $(".receipt_box").each(function () {
                $(".receipt_box").removeClass("active");
            });

            display_all_rcpt_channel_modal();

            var invoice = resData.invoice_details;
            var sum = 0;
            var html_data = "";

            $("#cust_invoice_no").text(invoice.inv_no);
            $("#rcpt_cust_name").text(invoice.cust_name);

            $("#date_val").html(date_formate_invoice(invoice.inv_date));
            $("#time_val").html(get_current_time(invoice.inv_date));
            $("#cust_inv_id").val(invoice.id);
            $("#onlineMode").val(0);

            const total_amount = parseFloat(invoice.inv_total_amt);
            $("#rcpt_rmg_amt").html(parseFloat(total_amount).toFixed(2));

            if (invoice.receipt) {
                var rcpt_details_array = JSON.parse(invoice.receipt);
                for (
                    let index = 0;
                    index < rcpt_details_array.length;
                    index++
                ) {
                    var id = rcpt_details_array[index].acc_id;
                    var amt = parseInt(rcpt_details_array[index].amt);
                    var acc_name = $(".rcpt_id" + id).find('.subtitle_2').html();

                    $(".rcpt_id" + id).addClass("active");

                    html_data += `
                        <div class="row m-0 receipt_row" id="rcpt_ch_row_id_${id}">
                            <div class="col-auto px-0">
                                <span class="material-icons-outlined primary_500 line_height_36" onclick="delete_rcpt_ch_row(${id},'receipt_total_amt','rcpt_rmg_amt',0)">delete</span>
                            </div>
                            <div class="col pr-0 pl-2">
                                <p class="subtitle_2 neutral_700 line_height_36">${acc_name}</p>
                            </div>
                            <div class="col pr-0 pl-2">
                                <input type="hidden" name="resto_acc_id[]" value="${id}" autocomplete="off">
                                <input type="text" class="form-control input_box_custom text-right rcpt_ch_amt_sum decimal-validation" name="dr_amount[]" value="${amt}" placeholder="Amount" onfocus="remove_rch_amt(${id},0,this)" id="amount${id}">
                            </div>
                        </div>`;

                    sum = parseFloat(sum) + parseFloat(amt);
                }
                var remaining_amt = total_amount - sum;
                $("#rcpt_rmg_amt").html(
                    parseFloat(remaining_amt).toFixed(2)
                );
            }
            $("#rcpt_ch_body").html(html_data);
            $("#receipt_total_amt").html(
                parseFloat(total_amount).toFixed(2)
            );

            $(".after_order").removeClass("hide");
            $(".before_order").addClass("hide");

            if(GlobTables){
                $("#free_table_id").hide();
                const freeTable = GlobTables.some(
                    table => table.tab_label === invoice.tab_label && table.tab_status === 5
                );
                    
                if (freeTable) {
                    $("#free_table_id").show();
                }
                    
            }
        } else {
            clear_all_table();
            console.error("get Invoice time go error",  res.message)
            Toast.fire({
                icon: "error",
                title: res.message
            });
        }
    })
    .catch(err => {
        clear_all_table();
        console.error("get Catch GetInvoiceByTableId time go error",  err)
        Toast.fire({
            icon: "error",
            title: "Server Error! refresh after try"
        });
    })
    .finally(() => {
        $("#submit_kot_btn, #submit_kot_btn2").prop("disabled", false);
    });
    
}

function freeTable(){
    console.log("Free Table ID", selectedTableId);
    FreeTable(parseInt(selectedTableId))
    .then(res => {
        console.log("Free Successfully FreeTable ====> res: ", res)
        if (res.success) {
            $("#multipayment_model").modal('hide');
            selectedTableId = 0;
            fetchTables();
            Toast.fire({
                icon: "success",
                title: res.message,
            });

        } else {
            console.error("Free Table go error",  res.message)
            Toast.fire({
                icon: "error",
                title: res.message
            });
        }
    })
    .catch(err => {
        console.warn("Error Free Table: " + err );
    })
    .finally(() => {
        window.hideLoading();
    });
}
window.freeTable = freeTable;

function getRcptDetaisInvoiceOnline(orderId) {
    window.showLoading();
    $.ajax({
        url: ApiBasePath + "get_invoice",
        type: "POST",
        dataType: "json",
        data: {
            inv_id: orderId,
        },
        beforeSend: function () {
            
        },
        success: function (data) {
            window.showLoading();
            if (data.status == 1) {

                $("#multipayment_model").modal({
                    backdrop: "static",
                });

                $("#rcpt_ch_body").html("");

                $(".receipt_box").each(function () {
                    $(".receipt_box").removeClass("active");
                });

                display_all_rcpt_channel_modal();

                var invoice = data.data.inv_details;
                var sum = 0;
                var html_data = "";

                $("#cust_invoice_no").text(invoice.inv_no);
                $("#rcpt_cust_name").text(invoice.cust_name);

                $("#date_val").html(date_formate_invoice(invoice.inv_date));
                $("#time_val").html(get_current_time(invoice.inv_date));
                $("#cust_inv_id").val(invoice.id);
                $("#onlineMode").val(1);

                const total_amount = parseFloat(invoice.inv_amt);
                $("#rcpt_rmg_amt").html(parseFloat(total_amount).toFixed(2));

                if (invoice.rcpt_details) {
                    var rcpt_details_array = JSON.parse(invoice.rcpt_details);
                    for (
                        let index = 0;
                        index < rcpt_details_array.length;
                        index++
                    ) {
                        var id = rcpt_details_array[index].acc_id;
                        var amt = parseInt(rcpt_details_array[index].amt);
                        var acc_name = $(".rcpt_id" + id).find('.subtitle_2').html();

                        $(".rcpt_id" + id).addClass("active");

                        html_data += `
                            <div class="row m-0 receipt_row" id="rcpt_ch_row_id_${id}">
                                <div class="col-auto px-0">
                                    <span class="material-icons-outlined primary_500 line_height_36" onclick="delete_rcpt_ch_row(${id},'receipt_total_amt','rcpt_rmg_amt',0)">delete</span>
                                </div>
                                <div class="col pr-0 pl-2">
                                    <p class="subtitle_2 neutral_700 line_height_36">${acc_name}</p>
                                </div>
                                <div class="col pr-0 pl-2">
                                    <input type="hidden" name="resto_acc_id[]" value="${id}" autocomplete="off">
                                    <input type="text" class="form-control input_box_custom text-right rcpt_ch_amt_sum decimal-validation" name="dr_amount[]" value="${amt}" placeholder="Amount" onfocus="remove_rch_amt(${id},0,this)" id="amount${id}">
                                </div>
                            </div>`;

                        sum = parseFloat(sum) + parseFloat(amt);
                    }
                    var remaining_amt = total_amount - sum;
                    $("#rcpt_rmg_amt").html(
                        parseFloat(remaining_amt).toFixed(2)
                    );
                }
                $("#rcpt_ch_body").html(html_data);
                $("#receipt_total_amt").html(
                    parseFloat(total_amount).toFixed(2)
                );

                $(".after_order").removeClass("hide");
                $(".before_order").addClass("hide");

                selectedTableId = 0;
                if(GlobTables){ 
                    $("#free_table_id").hide();
                    let matchedTableId = 0;
                    const foundTable = GlobTables.find(table => {
                        return table.tab_label === invoice.tab_label &&
                            table.tab_status === 5 &&
                            table.oiid === orderId;
                    });

                    if (foundTable) {
                        matchedTableId = parseInt(foundTable.id);
                    }
                    if (matchedTableId != 0) {
                        selectedTableId = matchedTableId;
                        $("#free_table_id").show();
                    }
                }
                
            }
        },
        complete: function(){
            window.showLoading();
        }
    });
}

function updateInvoiceRcpt() {
    var inv_id = parseInt($('#cust_inv_id').val());

    var receipt = new Array();
    const resto_acc_id = document.getElementsByName("resto_acc_id[]");
    const items_price = document.getElementsByName("dr_amount[]");

    var value2 = '';
    for (let index = 0; index < items_price.length; index++) {

        if (items_price[index].value != 0 && items_price[index].value != '') {

            value2 = {
                "acc_id": parseInt(resto_acc_id[index].value),
                "amt": parseFloat(items_price[index].value)
            }
            receipt.push(value2);
        }
    }

    if (receipt.length == 0) {

        Toast.fire({
            icon: 'error',
            title: 'Please select receipt collection account.'
        });
        return false;
    }

    if (!check_rcpt_ch(0, 'receipt_total_amt')) {
        return false;
    }

    const onlinemode = $("#onlineMode").val() || 0;

    if(onlinemode == 1){
        var url = ApiBasePath + 'update_inv_rcpt';
        $.ajax({
            url: url,
            type: "POST",
            data: {
                rcpt_data: JSON.stringify(receipt),
                inv_id: inv_id,
            },
            dataType: 'json',
            before: function(resp) {  window.showLoading(); },
            success: function(resp) {
                if (resp.status == 1) {
                    Toast.fire({
                        icon: 'success',
                        title: 'Transaction Complete successfully.'
                    });
                    $('#multipayment_model').modal('hide');

                    if(selectedTableId != 0){ 
                        FreeTable(parseInt(selectedTableId))
                        .then(res => {
                            if (res.success) {
                                $("#multipayment_model").modal('hide');
                                fetchTables();
                            } else {
                                console.error("Free Table go error",  res.message)
                                Toast.fire({
                                    icon: "error",
                                    title: res.message
                                });
                            }
                        })
                        .catch(err => {
                            console.warn("Error Free Table: " + err );
                        })
                        .finally(() => {
                            window.hideLoading();
                        });
                    }
                    
                    if(callbackAnyMdl != undefined){
                        callbackAnyMdl();
                        return;
                    }

                }else if(resp.status == 0){
                    Toast.fire({
                        icon: 'error',
                        title: resp.message
                    });       
                    console.error("Error Update Rcpt invoice:", resp.message);  
                }
                
            },
            error: function(err) {
                Toast.fire({
                    icon: 'error',
                    title: err.message
                });
                console.error("Error syncing invoices:", err);
            },
            complete: function(){
                window.hideLoading();
            }
        });
    } else {
        window.showLoading();
        UpdateInvoiceRcpt(inv_id, receipt).then((res) => {
            console.log("UpdateInvoiceRcpt:", res);
            if (res.success) {
                Toast.fire({
                    icon: 'success',
                    title: res.message
                });
                $('#multipayment_model').modal('hide');
                $("#rcpt_ch_body").html("");
                $(".receipt_box").each(function () {
                    $(this).removeClass("active");
                });
                if(callbackAnyMdl != undefined){
                    callbackAnyMdl();
                } else {
                    fetchTables();
                }
                
            } else {
                Toast.fire({
                    icon: 'error',
                    title: res.message
                });
                console.error("Error Update Rcpt invoice:", res.error);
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
}
window.updateInvoiceRcpt = updateInvoiceRcpt;

function updateInvoiceRcptFull(inv_id, rcptAccId, rcptAmt, onlinemode = 0) {

    var receipt = new Array();
    var value2 = '';
    if (rcptAccId != 0 && rcptAmt != '') {
        value2 = {
            "acc_id": parseInt(rcptAccId),
            "amt": parseFloat(rcptAmt)
        }
        receipt.push(value2);
    }

    if (receipt.length == 0) {
        Toast.fire({
            icon: 'error',
            title: 'Please Refresh Try again Invalid Amount.'
        });
        return false;
    }

    if(onlinemode == 1){
        var url = ApiBasePath + 'update_inv_rcpt';
        $.ajax({
            url: url,
            type: "POST",
            data: {
                rcpt_data: JSON.stringify(receipt),
                inv_id: inv_id,
            },
            dataType: 'json',
            before: function() {  window.showLoading(); },
            success: function(resp) {
                if (resp.status == 1) {
                    Toast.fire({
                        icon: 'success',
                        title: 'Transaction Complete successfully.'
                    });
                    $('#multipayment_model').modal('hide');

                    if(callbackfetchSales != undefined){
                        callbackfetchSales();
                    }

                }else if(resp.status == 0){
                    Toast.fire({
                        icon: 'error',
                        title: resp.message
                    });       
                    console.error("Error Update Rcpt invoice:", resp.message);  
                }
            },
            error: function(err) {
                Toast.fire({
                    icon: 'error',
                    title: err.message
                });
                console.error("Error syncing invoices:", err);
            },
            complete: function(){
                window.hideLoading();
            }
        });
    } else {
        window.showLoading();
        UpdateInvoiceRcpt(inv_id, receipt).then((res) => {
            console.log("UpdateInvoiceRcpt:", res);
            if (res.success) {
                Toast.fire({
                    icon: 'success',
                    title: res.message
                });
                $('#multipayment_model').modal('hide');
                if(callbackfetchSales != undefined){
                    callbackfetchSales();
                }
                
            } else {
                Toast.fire({
                    icon: 'error',
                    title: res.message
                });
                console.error("Error Update Rcpt invoice:", res.error);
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
}
window.updateInvoiceRcptFull = updateInvoiceRcptFull;


function check_rcpt_ch(flag, tran_inv_amount) {

    var tot = get_amount_sum(flag);
    var main_amount = $('#' + tran_inv_amount).html();

    if (flag == 0) {
        $('#multipayment_model').modal('hide');
        screen = 7;
    }

    if (tot < parseFloat(main_amount)) {

        Toast.fire({
            icon: 'error',
            title: 'Receipt amount is less than Invoice amount..'
        });
        return false;
    }

    if (tot > parseInt(main_amount)) {

        Toast.fire({
            icon: 'error',
            title: 'Receipt amount is more than Invoice amount.'
        });
        return false;
    }
    return true;
}

export function init() {

    GetTables()
    .then(response => {
        if (!response.success) {
        throw new Error("Failed to fetch tables: " + (response.error || "Unknown error"));
        }

        GlobTables = response.data.tables;
    })
    .catch(err => {
        console.error("Failed to fetch tables:", err);
    })
    .finally(() => {
    });

    let currentCustTimeOut = null;

    function refreshCustOrderList() {
        if (currentCustTimeOut !== null) {
            clearTimeout(currentCustTimeOut);
            currentCustTimeOut = null;
        }

        if (config.appModeStatus === 0) {
            console.log("Fetching customer order notifications...");
            fetchCustmorOrderNoty();
        } else {
            console.log(`Customer order list refresh stopped. App is not in online mode (status: ${config.appModeStatus}).`);
        }

        currentCustTimeOut = setTimeout(() => {
            refreshCustOrderList(); 
        }, 120 * 1000);
    }

    refreshCustOrderList();
    
    function renderTableList(tables) {
        const tableContainers = document.getElementById("table_container");

        tableContainers.innerHTML = "";
        tables.forEach(table => {
            const sectionId = table.section_id || 1; // default to 1 if not found
            if (!tableContainers) return;

            let tatHtml = "";
            let tatBlinkClass = "";
            if (table.tat > 0) {
                const isTAT = table.tat;
                if(isTAT){
                    tatBlinkClass = "blinktat";
                }
            } 

            const button = document.createElement("button");
            let tblClass = ""
            switch(table.tab_status){
                case 1:
                    tblClass = 'free-tbl'
                break;
                case 2:
                    tblClass = 'running-tbl'
                break;
                case 3:
                    tblClass = 'close-tbl'
                break;
                case 4:
                    tblClass = 'reserve-tbl'
                break;
                case 5:
                    tblClass = 'pending-rc-tbl'
                break;
                default:
                    tblClass = "unknown-tbl"
                break;
            }
            var hoverDetails = ``
            if(table.tab_status == 2 || table.tab_status == 3 || table.tab_status == 5){
                tblClass += ' tbl-hvr-ext';
                hoverDetails = `<div class="tbl-hvr-card">
                <div class="row">
                <div class="col-6 d-flex align-items-center pr-1"><span class='material-icons fs22 pr-1'>access_time</span><span class="fs16 fw600">${calculateTimeSinceMH(table.invoice_created_at)}</span></div>
                    <div class="col-6 d-flex align-items-center justify-content-end pl-1"><span class='material-icons fs22 pr-0'>currency_rupee</span><span class="fs16 fw600">${table.inv_total_amt || 0}</span></div>
                </div></div>`;
            }

            button.className = `btn tbl-card resto-tbl-card ${tblClass}`;
            button.setAttribute("data-section-id", sectionId);
            button.setAttribute("data-order-id", table.inv_id || 0);
            button.setAttribute("data-oiid", table.oiid || 0);
            button.setAttribute("data-tbl-id", table.id);
            button.setAttribute("data-tab-type", table.tab_type);
            button.setAttribute("data-order-type", table.order_type);
            button.setAttribute("data-tbl-label", table.tab_label);
            button.setAttribute("data-tbl-status", table.tab_status);
            button.setAttribute("id", `pendingTableBtn-${table.id}`);

            button.innerHTML = getTableBadgeBKHtml(table.tab_type, table.tab_label, 27, tatBlinkClass) + hoverDetails;

            const wrapper = document.createElement("div");    
            wrapper.className = `p-0 tbl-col tbl-col-typ-${sectionId} ${table.tab_status != 1 ? 'tbl-col-active' : ''}`;
            wrapper.appendChild(button);
            tableContainers.appendChild(wrapper);
        });

        const currentSectionId = getCurrentTabSectionId();
        changeSection(currentSectionId);

        const isRuning = $("input[name='tbl_view']:checked").val() == 1 ? false : true; 
        toggleTBLView(isRuning);
        
        renderCaptainList();

    }

    function getTableBadgeBKHtml(tabType, tabLabel, iconSize = 20, overTATTimeClass = ""){
        let html_data = "";

        if (tabType == 1) {
            html_data +=
                '<div class="d-flex align-items-center justify-content-center">' +
                '<div class="d-flex align-items-center mr-2">'+
                '<svg class="'+overTATTimeClass+'" width="'+iconSize+'" height="'+iconSize+'" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                '<path d="M18.9996 4.93426V11.2989C18.8984 11.6466 18.7399 11.9591 18.3878 12.1088C18.2029 12.188 17.9961 12.2276 17.798 12.2408C17.4547 12.2628 17.1113 12.2452 16.7592 12.2452V15.2427C17.1113 15.2427 17.4547 15.2383 17.798 15.2427C18.0489 15.2471 18.1941 15.3527 18.2293 15.542C18.2734 15.7488 18.1589 15.9293 17.9476 15.9733C17.8728 15.9865 17.798 15.9953 17.7232 15.9953C16.8208 15.9953 15.9185 15.9953 15.0162 15.9953C14.6817 15.9953 14.5056 15.8677 14.5012 15.6256C14.4968 15.3791 14.6817 15.2427 15.025 15.2427C15.3419 15.2427 15.6544 15.2427 15.989 15.2427V12.2452H15.8041C15.2495 12.2452 14.6905 12.254 14.1359 12.2452C13.238 12.2276 12.7142 11.2989 13.172 10.5374C13.3964 10.1677 13.7442 9.99603 14.1755 9.99603C14.959 9.99603 15.7469 9.99603 16.5303 9.99603H16.7504V9.78915C16.7504 8.26182 16.7504 6.73008 16.7504 5.20275C16.7504 4.65696 17.0233 4.23881 17.4811 4.07155C18.0929 3.84707 18.7443 4.16839 18.9424 4.789C18.96 4.84182 18.982 4.88584 18.9996 4.93426Z" fill="#4E4E4E"/>' +
                '<path d="M15.2454 8.80316C15.241 9.08926 15.1266 9.23892 14.8405 9.24772C14.4355 9.25652 14.0966 9.41938 13.7621 9.61745C12.8774 10.1412 11.9927 10.1368 11.1036 9.61745C10.8835 9.4898 10.6502 9.38417 10.3949 9.25212V15.2382C10.4521 15.2426 10.5138 15.247 10.5754 15.247C10.9935 15.247 11.4073 15.2426 11.821 15.2514C12.1511 15.2558 12.3404 15.5287 12.2084 15.7884C12.1203 15.9645 11.9575 16.0041 11.7814 16.0041H10.5666C9.80071 16.0041 9.03044 16.0041 8.26458 16.0041C7.93446 16.0041 7.754 15.8676 7.754 15.6256C7.754 15.3835 7.93446 15.247 8.26458 15.247C8.70913 15.247 9.15369 15.247 9.61145 15.247V9.26532C9.44859 9.33575 9.30334 9.39737 9.16249 9.45899C8.80597 9.61745 8.46705 9.83312 8.09732 9.92996C7.4855 10.0884 6.87369 10.0004 6.3235 9.66587C5.95377 9.44139 5.58404 9.24772 5.13508 9.23892C4.87539 9.23451 4.76095 9.08486 4.75655 8.82517C4.75215 8.46865 4.74774 8.11212 4.75655 7.75119C4.78736 6.85768 5.40798 6.24587 6.31469 6.24147C8.77075 6.23266 11.2224 6.23266 13.6785 6.24147C14.616 6.24587 15.2366 6.87969 15.2454 7.81282C15.2498 8.14733 15.2498 8.47305 15.2454 8.80316Z" fill="#4E4E4E"/>' +
                '<path d="M6.5435 12.0209C6.32342 12.1881 6.07253 12.2497 5.79964 12.2453C5.20983 12.2453 4.61562 12.2453 4.01261 12.2453V15.234C4.06983 15.2384 4.13145 15.2428 4.19307 15.2428C4.48798 15.2428 4.77848 15.2384 5.07338 15.2472C5.32867 15.2516 5.49593 15.41 5.49593 15.6213C5.49593 15.837 5.32867 15.9954 5.07338 15.9954C4.10504 15.9999 3.14111 15.9999 2.17277 15.9954C1.91308 15.9954 1.75022 15.837 1.75462 15.6213C1.75462 15.4056 1.91748 15.2516 2.17717 15.2472C2.52929 15.2384 2.87701 15.2472 3.23794 15.2472V12.2497C2.88141 12.2497 2.52489 12.2497 2.17277 12.2497C1.78543 12.2497 1.46412 12.1089 1.23084 11.7964C1.07678 11.5939 1.00196 11.3606 1.00196 11.1097C1.00196 9.12464 0.997555 7.13955 1.00196 5.15005C1.00196 4.49862 1.50813 3.99685 2.12875 4.00125C2.75817 4.01005 3.24234 4.50303 3.24674 5.16326C3.25114 6.69939 3.24674 8.23553 3.24674 9.76727V10.0006H4.09624C4.68605 10.0006 5.28025 9.99615 5.87006 10.005C6.37624 10.0138 6.79438 10.3219 6.93523 10.7752C7.08929 11.2374 6.93964 11.7216 6.5435 12.0209Z" fill="#4E4E4E"/>' +
                "</svg></div>" + tabLabel + "</div>";
        } else if (tabType == 2) {
            html_data +=
                '<div class="d-flex align-items-center justify-content-center">' +
                '<div class="d-flex align-items-center mr-2">'+
                '<svg class="'+overTATTimeClass+'" width="'+iconSize+'" height="'+iconSize+'" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                '<path d="M16.295 9.89027C16.295 9.36498 16.2709 8.8397 16.2179 8.32405C16.0685 6.85903 15.6396 5.47594 14.965 4.16996C14.7963 3.84708 14.5264 3.68323 14.165 3.68323C11.2783 3.68323 8.39166 3.68323 5.50983 3.68323C5.13875 3.68323 4.86888 3.8519 4.69539 4.1796C3.82795 5.85666 3.35086 7.64455 3.34122 9.53847C3.32676 12.0974 3.3364 14.6612 3.3364 17.2202C3.3364 17.3165 3.34122 17.4129 3.36531 17.5045C3.49061 18.025 3.90506 18.3334 4.48335 18.3334C6.26161 18.3334 8.03987 18.3334 9.82295 18.3334C11.5771 18.3334 13.3361 18.3334 15.0903 18.3334C15.2204 18.3334 15.3553 18.3334 15.4854 18.2997C16.0011 18.1792 16.3095 17.7551 16.3095 17.1768C16.2999 14.748 16.3047 12.3191 16.295 9.89027ZM7.66398 6.96988C7.66398 6.70964 7.77 6.6229 8.04951 6.6229C8.3242 6.6229 8.42058 6.71446 8.4254 6.96506C8.43022 7.20119 8.4254 7.43251 8.4254 7.66865C8.4254 7.91442 8.4254 8.1602 8.4254 8.40598C8.4254 8.60356 8.36757 8.65657 8.16517 8.66139C7.66398 8.67103 7.66398 8.67103 7.66398 8.1602C7.66398 7.76503 7.66398 7.36986 7.66398 6.96988ZM9.46151 8.74813C9.43742 9.20113 9.22055 9.57703 8.82539 9.82762C8.66636 9.924 8.60853 10.0493 8.60853 10.2276C8.61334 11.7456 8.61334 13.2637 8.60853 14.7817C8.60853 15.119 8.41576 15.3552 8.11216 15.3889C7.77 15.4274 7.48567 15.172 7.48085 14.8106C7.47603 14.0395 7.48085 13.2685 7.48085 12.4974C7.48085 11.7312 7.48085 10.9698 7.48085 10.2035C7.48085 10.0445 7.42784 9.93364 7.28808 9.8469C6.84954 9.57221 6.6375 9.15776 6.61823 8.65175C6.59895 8.09273 6.60859 7.53371 6.61341 6.96988C6.61341 6.71928 6.72425 6.6229 6.9893 6.6229C7.25917 6.6229 7.37001 6.71928 7.37483 6.96506C7.37965 7.44697 7.37483 7.92888 7.37483 8.41079C7.37483 8.74813 7.50976 8.87825 7.8471 8.87825C7.98686 8.87825 8.12179 8.87825 8.26155 8.87825C8.56515 8.87343 8.70491 8.7385 8.70491 8.43971C8.70491 7.96744 8.70491 7.49998 8.70491 7.03252C8.70491 6.68073 8.9796 6.4976 9.29284 6.66145C9.37477 6.70482 9.45669 6.83976 9.46151 6.93132C9.47597 7.53371 9.49043 8.14092 9.46151 8.74813ZM12.3144 9.72642C12.2325 9.7987 12.1843 9.95774 12.1843 10.0734C12.1747 11.6203 12.1795 13.1673 12.1795 14.719C12.1795 14.801 12.1843 14.8877 12.165 14.9696C12.1072 15.2154 11.8711 15.3937 11.6253 15.3889C11.3747 15.3889 11.1482 15.2058 11.0904 14.96C11.0711 14.8781 11.0711 14.7913 11.0711 14.7094C11.0711 13.9383 11.0711 13.1673 11.0711 12.3962C11.0711 11.6203 11.0663 10.8396 11.0759 10.0638C11.0759 9.89027 11.0181 9.77461 10.8832 9.66377C10.2181 9.12403 10.0398 7.99153 10.4928 7.25902C10.7868 6.78193 11.3072 6.55061 11.8711 6.63735C12.3964 6.71928 12.8445 7.14818 12.9602 7.7313C13.1096 8.512 12.9457 9.19149 12.3144 9.72642Z" fill="#4E4E4E"/>' +
                '<path d="M14.7046 2.81572C14.6949 3.10004 14.5311 3.27353 14.2468 3.29763C14.1986 3.30245 14.1504 3.29763 14.1022 3.29763C11.2541 3.29763 8.40118 3.29763 5.55309 3.29763C5.49526 3.29763 5.43261 3.29763 5.37478 3.28799C5.12419 3.25425 4.96516 3.08077 4.95552 2.82535C4.9507 2.60849 4.9507 2.39163 4.95552 2.17477C4.96034 1.85189 5.13383 1.67359 5.45671 1.66877C5.9338 1.66395 6.40607 1.66877 6.88316 1.66877H9.8421C11.2637 1.66877 12.6806 1.66877 14.0974 1.66877C14.5648 1.66877 14.7094 1.81334 14.7094 2.28561C14.7094 2.46874 14.7094 2.64223 14.7046 2.81572Z" fill="#4E4E4E"/>' +
                "</svg></div>" + tabLabel + "</div>";
        } else if (tabType == 3) {
            html_data +=
                '<div class="d-flex align-items-center justify-content-center">' +
                '<div class="d-flex align-items-center mr-2">'+
                '<svg class="'+overTATTimeClass+'" width="'+iconSize+'" height="'+iconSize+'" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                '<g clip-path="url(#clip0_160_9307)">' +
                '<g clip-path="url(#clip1_160_9307)">' +
                '<path d="M19 11.9212C19 13.3726 19 14.8241 19 16.2755C19.0005 16.5683 18.8755 16.7858 18.612 16.906C18.3619 17.0202 18.1081 16.9855 17.9299 16.781C17.8205 16.6413 17.7491 16.4753 17.7227 16.2993C17.6878 16.104 17.7147 15.8972 17.7147 15.6808H2.28811C2.28811 15.8972 2.29187 16.0991 2.28758 16.3004C2.27953 16.6792 2.001 16.9634 1.64357 16.9623C1.5579 16.962 1.47315 16.9444 1.39433 16.9105C1.3155 16.8767 1.2442 16.8272 1.18463 16.7651C1.12506 16.703 1.07842 16.6296 1.04746 16.549C1.01651 16.4684 1.00187 16.3824 1.0044 16.2961C1.00172 14.7775 0.994741 13.2584 1.00708 11.7394C1.01567 10.6743 1.87595 9.83765 2.95198 9.83494C4.994 9.82953 7.03549 9.83332 9.07752 9.83332C11.6949 9.83332 14.3124 9.83332 16.9301 9.83332C18.1918 9.83332 18.9995 10.6483 19 11.9212Z" fill="#4E4E4E"/>' +
                '<path d="M17.0717 4.7609V8.52858H15.1435C15.1435 8.33159 15.1445 8.13839 15.1429 7.94519C15.1386 7.14749 14.5934 6.59549 13.8045 6.59279C13.1954 6.59062 12.5864 6.59062 11.9777 6.59279C11.2 6.59603 10.6499 7.14912 10.6446 7.93004C10.643 8.12486 10.644 8.31914 10.644 8.52533H9.35871V7.99498C9.3571 7.12963 8.82633 6.59333 7.96927 6.59279C7.38001 6.59224 6.79128 6.59116 6.20202 6.59279C5.41204 6.59549 4.8641 7.14641 4.85981 7.94086C4.85874 8.12973 4.85927 8.31806 4.85927 8.52154H2.94068C2.93746 8.45877 2.93155 8.39383 2.93155 8.32888C2.93102 7.13396 2.93102 5.93922 2.93155 4.74466C2.93155 4.2484 3.17878 4.00018 3.67323 4H16.3241C16.8259 4 17.0712 4.25002 17.0717 4.7609Z" fill="#4E4E4E"/>' +
                "</g>" +
                "</g>" +
                "<defs>" +
                '<clipPath id="clip0_160_9307">' +
                '<rect width="20" height="20" fill="white"/>' +
                "</clipPath>" +
                '<clipPath id="clip1_160_9307">' +
                '<rect width="18" height="12.9706" fill="white" transform="translate(1 4)"/>' +
                "</clipPath>" +
                "</defs>" +
                "</svg></div>" + tabLabel + "</div>";
        } else if (tabType == 4) {
            html_data +=
                '<div class="d-flex align-items-center justify-content-center">' +
                '<div class="d-flex align-items-center mr-2">'+
                '<svg width="'+iconSize+'" class="'+overTATTimeClass+'" height="'+iconSize+'" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                '<path d="M4.25938 10.2357C4.05736 10.2357 3.85534 10.2357 3.65332 10.2441H4.25938C4.57083 10.2357 4.88228 10.2357 5.18531 10.2357H4.25938Z" fill="#4E4E4E"/>' +
                '<path d="M18.2406 15.5218C18.1705 15.0442 17.9456 14.6027 17.6005 14.2651C17.2553 13.9276 16.809 13.7126 16.3299 13.6531C16.1952 13.6363 16.0689 13.6195 15.9258 13.6026C15.9998 13.2494 15.9655 12.8821 15.8273 12.5487C15.6891 12.2153 15.4536 11.9313 15.1514 11.734C14.8352 11.4317 14.5834 11.0685 14.4112 10.6664C14.2391 10.2642 14.1501 9.83135 14.1497 9.39389C14.3433 9.39389 14.4864 9.39389 14.6379 9.38547C14.7527 9.39042 14.8673 9.37132 14.9743 9.32939C15.0812 9.28746 15.1783 9.22363 15.2591 9.14198C15.34 9.06034 15.4028 8.9627 15.4437 8.85532C15.4846 8.74795 15.5026 8.63321 15.4965 8.51847C15.5049 8.36145 15.5049 8.2041 15.4965 8.04709C15.4991 7.93479 15.4785 7.82316 15.4359 7.71921C15.3933 7.61526 15.3298 7.52122 15.2492 7.44299C15.1686 7.36475 15.0727 7.30401 14.9675 7.26456C14.8623 7.22512 14.7501 7.20782 14.6379 7.21375C14.2086 7.20534 13.7709 7.21375 13.3332 7.21375C12.333 7.19294 11.3774 6.79625 10.6565 6.10264C10.5394 5.98776 10.4651 5.83627 10.446 5.67335C10.4234 5.43911 10.3205 5.21987 10.1549 5.0527C9.98924 4.88552 9.77096 4.78067 9.53693 4.75584C9.30016 4.72974 9.06207 4.79168 8.86802 4.92984C8.67398 5.068 8.53755 5.27272 8.48475 5.505C8.20697 6.75079 7.94602 8.005 7.70192 9.25921C7.66824 9.37545 7.66172 9.49788 7.68284 9.61705C7.70395 9.73622 7.75216 9.84894 7.82373 9.94654C7.8953 10.0441 7.98832 10.124 8.09563 10.1799C8.20294 10.2359 8.32167 10.2665 8.44266 10.2693C8.82986 10.3282 9.21707 10.3619 9.60427 10.3956C9.88205 10.4208 10.0083 10.5387 9.98302 10.8417C9.93251 11.4646 9.91568 12.0959 9.88201 12.7188C9.84834 13.2154 9.81467 13.7121 9.77258 14.2929C9.56176 14.0947 9.4112 13.8411 9.33822 13.5611C9.26525 13.2811 9.27285 12.9862 9.36012 12.7104C7.98807 12.7104 6.66652 12.702 5.34497 12.7104C5.29764 12.7157 5.25204 12.7312 5.21133 12.7559C5.17062 12.7806 5.1358 12.8139 5.10928 12.8535C4.80395 13.4879 4.53692 14.14 4.30962 14.8063C4.2118 15.0486 4.19417 15.3158 4.25931 15.5688C4.32445 15.8217 4.46893 16.0472 4.67157 16.2121C4.90813 16.3538 5.15931 16.4695 5.42073 16.5572C5.4691 16.9647 5.65915 17.3422 5.95766 17.6238C6.25617 17.9054 6.64414 18.0731 7.05377 18.0976C7.52391 18.1256 7.9866 17.9702 8.34452 17.6641C8.70245 17.358 8.92772 16.925 8.97296 16.4562H13.8719C14.1076 17.0454 14.1666 17.0707 14.6043 16.8097C14.7013 17.2616 14.9716 17.6574 15.3572 17.9124C15.7427 18.1673 16.2128 18.261 16.6666 18.1733C17.1097 18.0909 17.5034 17.8392 17.7642 17.4716C18.025 17.1039 18.1325 16.6492 18.0639 16.2037C18.0743 16.1076 18.0999 16.0139 18.1396 15.9259C18.1968 15.7982 18.231 15.6614 18.2406 15.5218ZM7.15478 17.5589C6.86345 17.5552 6.58375 17.444 6.36937 17.2467C6.15498 17.0494 6.02101 16.7799 5.99316 16.4898H8.34165C8.315 16.7848 8.17792 17.0589 7.95784 17.2571C7.73777 17.4553 7.45094 17.5631 7.15478 17.5589ZM12.4915 14.537H11.4225C11.5487 13.3922 11.6666 12.2558 11.7844 11.1279C11.8181 10.7912 11.8602 10.4629 11.8854 10.1346C11.9141 9.94073 11.8721 9.74303 11.767 9.57765C11.6619 9.41226 11.5007 9.29026 11.313 9.23396C10.9174 9.08239 10.5218 8.93934 10.1262 8.79624C10.075 8.78813 10.0264 8.76829 9.98423 8.73828C9.94203 8.70826 9.90734 8.66889 9.88288 8.62324C9.85843 8.57759 9.84487 8.5269 9.84326 8.47514C9.84166 8.42337 9.85205 8.37194 9.87363 8.32487C9.94939 8.08917 9.98306 7.85348 10.0504 7.56729C10.7176 8.07771 11.5017 8.41335 12.3315 8.54372C12.3989 8.55214 12.4831 8.73732 12.4831 8.84675C12.4915 10.1515 12.4915 11.4478 12.4915 12.7525V14.537ZM16.3467 17.643C16.0413 17.6517 15.7443 17.5417 15.5183 17.3361C15.2923 17.1305 15.1547 16.8453 15.1346 16.5404C15.1359 16.4613 15.1555 16.3836 15.1921 16.3135C15.2286 16.2433 15.281 16.1827 15.345 16.1363C15.8164 15.9511 16.3046 15.808 16.7844 15.6481C16.7928 15.6818 16.8012 15.707 16.8097 15.7407C17.3988 15.7407 17.5588 15.9175 17.5336 16.4983C17.5195 16.8046 17.3887 17.0939 17.1679 17.3068C16.9472 17.5197 16.6533 17.64 16.3467 17.643Z" fill="#4E4E4E"/>' +
                '<path d="M7.0202 6.47303V9.35182C7.02871 9.47226 7.01081 9.59311 6.96777 9.70592C6.92473 9.81873 6.85758 9.92079 6.771 10.005C6.68443 10.0891 6.58053 10.1534 6.46655 10.1932C6.35257 10.2331 6.23127 10.2476 6.11111 10.2357H5.18518C4.88211 10.2357 4.57071 10.2357 4.25926 10.244H3.6532C3.24916 10.244 2.84512 10.244 2.44949 10.2357C2.32644 10.2492 2.20193 10.235 2.08506 10.1942C1.96818 10.1534 1.86189 10.087 1.77396 9.9999C1.68602 9.91277 1.61866 9.8071 1.5768 9.69061C1.53494 9.57411 1.51962 9.44974 1.53199 9.32657V6.48145C1.52049 6.36104 1.5356 6.23957 1.57625 6.12565C1.61691 6.01173 1.6821 5.90813 1.76723 5.8222C1.85236 5.73627 1.95534 5.6701 2.06887 5.62838C2.18241 5.58666 2.30373 5.57041 2.42424 5.58078C3.6532 5.57236 4.89057 5.57236 6.11953 5.58078C6.23994 5.56927 6.36141 5.58438 6.47533 5.62503C6.58926 5.66569 6.69285 5.73088 6.77878 5.81601C6.86472 5.90114 6.93088 6.00412 6.9726 6.11766C7.01432 6.2312 7.03057 6.35252 7.0202 6.47303Z" fill="#4E4E4E"/>' +
                '<path d="M9.47824 11.2289V12.1633C8.00517 12.1633 6.5742 12.1633 5.15164 12.1549C5.10402 12.1498 5.05788 12.1353 5.01596 12.1122C4.97403 12.0891 4.93716 12.0578 4.90753 12.0202C4.80729 11.8948 4.72512 11.7559 4.66342 11.6077C4.39411 10.9175 4.51191 10.7407 5.24423 10.7407H8.97319C9.4109 10.7407 9.47824 10.8081 9.47824 11.2289Z" fill="#4E4E4E"/>' +
                '<path d="M11.6752 3.12284C11.6727 3.39337 11.59 3.65709 11.4377 3.88065C11.2853 4.1042 11.07 4.27755 10.8191 4.37877C10.5682 4.47999 10.293 4.50454 10.0281 4.44931C9.76327 4.39409 9.52075 4.26156 9.33122 4.0685C9.14169 3.87544 9.01366 3.63051 8.96333 3.36468C8.913 3.09886 8.94263 2.82408 9.04846 2.5751C9.1543 2.32611 9.33159 2.1141 9.55792 1.96588C9.78425 1.81765 10.0495 1.73987 10.32 1.74237C10.4997 1.74368 10.6774 1.78046 10.8429 1.85061C11.0084 1.92076 11.1584 2.0229 11.2843 2.15116C11.4102 2.27942 11.5095 2.43127 11.5766 2.59802C11.6437 2.76477 11.6772 2.94312 11.6752 3.12284Z" fill="#4E4E4E"/>' +
                "</svg></div>" +
                tabLabel +
                
                "</div>";
        }  else if (tabType == 8) {
            html_data +=
                '<div class="d-flex align-items-center justify-content-center">' +
                '<div class="d-flex align-items-center mr-2">'+
                '<svg width="'+iconSize+'" class="'+overTATTimeClass+'" height="'+iconSize+'" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                '<path d="M4.25938 10.2357C4.05736 10.2357 3.85534 10.2357 3.65332 10.2441H4.25938C4.57083 10.2357 4.88228 10.2357 5.18531 10.2357H4.25938Z" fill="#4E4E4E"/>' +
                '<path d="M18.2406 15.5218C18.1705 15.0442 17.9456 14.6027 17.6005 14.2651C17.2553 13.9276 16.809 13.7126 16.3299 13.6531C16.1952 13.6363 16.0689 13.6195 15.9258 13.6026C15.9998 13.2494 15.9655 12.8821 15.8273 12.5487C15.6891 12.2153 15.4536 11.9313 15.1514 11.734C14.8352 11.4317 14.5834 11.0685 14.4112 10.6664C14.2391 10.2642 14.1501 9.83135 14.1497 9.39389C14.3433 9.39389 14.4864 9.39389 14.6379 9.38547C14.7527 9.39042 14.8673 9.37132 14.9743 9.32939C15.0812 9.28746 15.1783 9.22363 15.2591 9.14198C15.34 9.06034 15.4028 8.9627 15.4437 8.85532C15.4846 8.74795 15.5026 8.63321 15.4965 8.51847C15.5049 8.36145 15.5049 8.2041 15.4965 8.04709C15.4991 7.93479 15.4785 7.82316 15.4359 7.71921C15.3933 7.61526 15.3298 7.52122 15.2492 7.44299C15.1686 7.36475 15.0727 7.30401 14.9675 7.26456C14.8623 7.22512 14.7501 7.20782 14.6379 7.21375C14.2086 7.20534 13.7709 7.21375 13.3332 7.21375C12.333 7.19294 11.3774 6.79625 10.6565 6.10264C10.5394 5.98776 10.4651 5.83627 10.446 5.67335C10.4234 5.43911 10.3205 5.21987 10.1549 5.0527C9.98924 4.88552 9.77096 4.78067 9.53693 4.75584C9.30016 4.72974 9.06207 4.79168 8.86802 4.92984C8.67398 5.068 8.53755 5.27272 8.48475 5.505C8.20697 6.75079 7.94602 8.005 7.70192 9.25921C7.66824 9.37545 7.66172 9.49788 7.68284 9.61705C7.70395 9.73622 7.75216 9.84894 7.82373 9.94654C7.8953 10.0441 7.98832 10.124 8.09563 10.1799C8.20294 10.2359 8.32167 10.2665 8.44266 10.2693C8.82986 10.3282 9.21707 10.3619 9.60427 10.3956C9.88205 10.4208 10.0083 10.5387 9.98302 10.8417C9.93251 11.4646 9.91568 12.0959 9.88201 12.7188C9.84834 13.2154 9.81467 13.7121 9.77258 14.2929C9.56176 14.0947 9.4112 13.8411 9.33822 13.5611C9.26525 13.2811 9.27285 12.9862 9.36012 12.7104C7.98807 12.7104 6.66652 12.702 5.34497 12.7104C5.29764 12.7157 5.25204 12.7312 5.21133 12.7559C5.17062 12.7806 5.1358 12.8139 5.10928 12.8535C4.80395 13.4879 4.53692 14.14 4.30962 14.8063C4.2118 15.0486 4.19417 15.3158 4.25931 15.5688C4.32445 15.8217 4.46893 16.0472 4.67157 16.2121C4.90813 16.3538 5.15931 16.4695 5.42073 16.5572C5.4691 16.9647 5.65915 17.3422 5.95766 17.6238C6.25617 17.9054 6.64414 18.0731 7.05377 18.0976C7.52391 18.1256 7.9866 17.9702 8.34452 17.6641C8.70245 17.358 8.92772 16.925 8.97296 16.4562H13.8719C14.1076 17.0454 14.1666 17.0707 14.6043 16.8097C14.7013 17.2616 14.9716 17.6574 15.3572 17.9124C15.7427 18.1673 16.2128 18.261 16.6666 18.1733C17.1097 18.0909 17.5034 17.8392 17.7642 17.4716C18.025 17.1039 18.1325 16.6492 18.0639 16.2037C18.0743 16.1076 18.0999 16.0139 18.1396 15.9259C18.1968 15.7982 18.231 15.6614 18.2406 15.5218ZM7.15478 17.5589C6.86345 17.5552 6.58375 17.444 6.36937 17.2467C6.15498 17.0494 6.02101 16.7799 5.99316 16.4898H8.34165C8.315 16.7848 8.17792 17.0589 7.95784 17.2571C7.73777 17.4553 7.45094 17.5631 7.15478 17.5589ZM12.4915 14.537H11.4225C11.5487 13.3922 11.6666 12.2558 11.7844 11.1279C11.8181 10.7912 11.8602 10.4629 11.8854 10.1346C11.9141 9.94073 11.8721 9.74303 11.767 9.57765C11.6619 9.41226 11.5007 9.29026 11.313 9.23396C10.9174 9.08239 10.5218 8.93934 10.1262 8.79624C10.075 8.78813 10.0264 8.76829 9.98423 8.73828C9.94203 8.70826 9.90734 8.66889 9.88288 8.62324C9.85843 8.57759 9.84487 8.5269 9.84326 8.47514C9.84166 8.42337 9.85205 8.37194 9.87363 8.32487C9.94939 8.08917 9.98306 7.85348 10.0504 7.56729C10.7176 8.07771 11.5017 8.41335 12.3315 8.54372C12.3989 8.55214 12.4831 8.73732 12.4831 8.84675C12.4915 10.1515 12.4915 11.4478 12.4915 12.7525V14.537ZM16.3467 17.643C16.0413 17.6517 15.7443 17.5417 15.5183 17.3361C15.2923 17.1305 15.1547 16.8453 15.1346 16.5404C15.1359 16.4613 15.1555 16.3836 15.1921 16.3135C15.2286 16.2433 15.281 16.1827 15.345 16.1363C15.8164 15.9511 16.3046 15.808 16.7844 15.6481C16.7928 15.6818 16.8012 15.707 16.8097 15.7407C17.3988 15.7407 17.5588 15.9175 17.5336 16.4983C17.5195 16.8046 17.3887 17.0939 17.1679 17.3068C16.9472 17.5197 16.6533 17.64 16.3467 17.643Z" fill="#4E4E4E"/>' +
                '<path d="M7.0202 6.47303V9.35182C7.02871 9.47226 7.01081 9.59311 6.96777 9.70592C6.92473 9.81873 6.85758 9.92079 6.771 10.005C6.68443 10.0891 6.58053 10.1534 6.46655 10.1932C6.35257 10.2331 6.23127 10.2476 6.11111 10.2357H5.18518C4.88211 10.2357 4.57071 10.2357 4.25926 10.244H3.6532C3.24916 10.244 2.84512 10.244 2.44949 10.2357C2.32644 10.2492 2.20193 10.235 2.08506 10.1942C1.96818 10.1534 1.86189 10.087 1.77396 9.9999C1.68602 9.91277 1.61866 9.8071 1.5768 9.69061C1.53494 9.57411 1.51962 9.44974 1.53199 9.32657V6.48145C1.52049 6.36104 1.5356 6.23957 1.57625 6.12565C1.61691 6.01173 1.6821 5.90813 1.76723 5.8222C1.85236 5.73627 1.95534 5.6701 2.06887 5.62838C2.18241 5.58666 2.30373 5.57041 2.42424 5.58078C3.6532 5.57236 4.89057 5.57236 6.11953 5.58078C6.23994 5.56927 6.36141 5.58438 6.47533 5.62503C6.58926 5.66569 6.69285 5.73088 6.77878 5.81601C6.86472 5.90114 6.93088 6.00412 6.9726 6.11766C7.01432 6.2312 7.03057 6.35252 7.0202 6.47303Z" fill="#4E4E4E"/>' +
                '<path d="M9.47824 11.2289V12.1633C8.00517 12.1633 6.5742 12.1633 5.15164 12.1549C5.10402 12.1498 5.05788 12.1353 5.01596 12.1122C4.97403 12.0891 4.93716 12.0578 4.90753 12.0202C4.80729 11.8948 4.72512 11.7559 4.66342 11.6077C4.39411 10.9175 4.51191 10.7407 5.24423 10.7407H8.97319C9.4109 10.7407 9.47824 10.8081 9.47824 11.2289Z" fill="#4E4E4E"/>' +
                '<path d="M11.6752 3.12284C11.6727 3.39337 11.59 3.65709 11.4377 3.88065C11.2853 4.1042 11.07 4.27755 10.8191 4.37877C10.5682 4.47999 10.293 4.50454 10.0281 4.44931C9.76327 4.39409 9.52075 4.26156 9.33122 4.0685C9.14169 3.87544 9.01366 3.63051 8.96333 3.36468C8.913 3.09886 8.94263 2.82408 9.04846 2.5751C9.1543 2.32611 9.33159 2.1141 9.55792 1.96588C9.78425 1.81765 10.0495 1.73987 10.32 1.74237C10.4997 1.74368 10.6774 1.78046 10.8429 1.85061C11.0084 1.92076 11.1584 2.0229 11.2843 2.15116C11.4102 2.27942 11.5095 2.43127 11.5766 2.59802C11.6437 2.76477 11.6772 2.94312 11.6752 3.12284Z" fill="#4E4E4E"/>' +
                "</svg></div>" +
                tabLabel +
                "</div>";
        }  else if (tabType == 9) {
            html_data +=
                '<div class="d-flex align-items-center justify-content-center">' +
                '<div class="d-flex align-items-center mr-2">'+
                '<svg width="'+iconSize+'" class="'+overTATTimeClass+'" height="'+iconSize+'" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                '<path d="M4.25938 10.2357C4.05736 10.2357 3.85534 10.2357 3.65332 10.2441H4.25938C4.57083 10.2357 4.88228 10.2357 5.18531 10.2357H4.25938Z" fill="#4E4E4E"/>' +
                '<path d="M18.2406 15.5218C18.1705 15.0442 17.9456 14.6027 17.6005 14.2651C17.2553 13.9276 16.809 13.7126 16.3299 13.6531C16.1952 13.6363 16.0689 13.6195 15.9258 13.6026C15.9998 13.2494 15.9655 12.8821 15.8273 12.5487C15.6891 12.2153 15.4536 11.9313 15.1514 11.734C14.8352 11.4317 14.5834 11.0685 14.4112 10.6664C14.2391 10.2642 14.1501 9.83135 14.1497 9.39389C14.3433 9.39389 14.4864 9.39389 14.6379 9.38547C14.7527 9.39042 14.8673 9.37132 14.9743 9.32939C15.0812 9.28746 15.1783 9.22363 15.2591 9.14198C15.34 9.06034 15.4028 8.9627 15.4437 8.85532C15.4846 8.74795 15.5026 8.63321 15.4965 8.51847C15.5049 8.36145 15.5049 8.2041 15.4965 8.04709C15.4991 7.93479 15.4785 7.82316 15.4359 7.71921C15.3933 7.61526 15.3298 7.52122 15.2492 7.44299C15.1686 7.36475 15.0727 7.30401 14.9675 7.26456C14.8623 7.22512 14.7501 7.20782 14.6379 7.21375C14.2086 7.20534 13.7709 7.21375 13.3332 7.21375C12.333 7.19294 11.3774 6.79625 10.6565 6.10264C10.5394 5.98776 10.4651 5.83627 10.446 5.67335C10.4234 5.43911 10.3205 5.21987 10.1549 5.0527C9.98924 4.88552 9.77096 4.78067 9.53693 4.75584C9.30016 4.72974 9.06207 4.79168 8.86802 4.92984C8.67398 5.068 8.53755 5.27272 8.48475 5.505C8.20697 6.75079 7.94602 8.005 7.70192 9.25921C7.66824 9.37545 7.66172 9.49788 7.68284 9.61705C7.70395 9.73622 7.75216 9.84894 7.82373 9.94654C7.8953 10.0441 7.98832 10.124 8.09563 10.1799C8.20294 10.2359 8.32167 10.2665 8.44266 10.2693C8.82986 10.3282 9.21707 10.3619 9.60427 10.3956C9.88205 10.4208 10.0083 10.5387 9.98302 10.8417C9.93251 11.4646 9.91568 12.0959 9.88201 12.7188C9.84834 13.2154 9.81467 13.7121 9.77258 14.2929C9.56176 14.0947 9.4112 13.8411 9.33822 13.5611C9.26525 13.2811 9.27285 12.9862 9.36012 12.7104C7.98807 12.7104 6.66652 12.702 5.34497 12.7104C5.29764 12.7157 5.25204 12.7312 5.21133 12.7559C5.17062 12.7806 5.1358 12.8139 5.10928 12.8535C4.80395 13.4879 4.53692 14.14 4.30962 14.8063C4.2118 15.0486 4.19417 15.3158 4.25931 15.5688C4.32445 15.8217 4.46893 16.0472 4.67157 16.2121C4.90813 16.3538 5.15931 16.4695 5.42073 16.5572C5.4691 16.9647 5.65915 17.3422 5.95766 17.6238C6.25617 17.9054 6.64414 18.0731 7.05377 18.0976C7.52391 18.1256 7.9866 17.9702 8.34452 17.6641C8.70245 17.358 8.92772 16.925 8.97296 16.4562H13.8719C14.1076 17.0454 14.1666 17.0707 14.6043 16.8097C14.7013 17.2616 14.9716 17.6574 15.3572 17.9124C15.7427 18.1673 16.2128 18.261 16.6666 18.1733C17.1097 18.0909 17.5034 17.8392 17.7642 17.4716C18.025 17.1039 18.1325 16.6492 18.0639 16.2037C18.0743 16.1076 18.0999 16.0139 18.1396 15.9259C18.1968 15.7982 18.231 15.6614 18.2406 15.5218ZM7.15478 17.5589C6.86345 17.5552 6.58375 17.444 6.36937 17.2467C6.15498 17.0494 6.02101 16.7799 5.99316 16.4898H8.34165C8.315 16.7848 8.17792 17.0589 7.95784 17.2571C7.73777 17.4553 7.45094 17.5631 7.15478 17.5589ZM12.4915 14.537H11.4225C11.5487 13.3922 11.6666 12.2558 11.7844 11.1279C11.8181 10.7912 11.8602 10.4629 11.8854 10.1346C11.9141 9.94073 11.8721 9.74303 11.767 9.57765C11.6619 9.41226 11.5007 9.29026 11.313 9.23396C10.9174 9.08239 10.5218 8.93934 10.1262 8.79624C10.075 8.78813 10.0264 8.76829 9.98423 8.73828C9.94203 8.70826 9.90734 8.66889 9.88288 8.62324C9.85843 8.57759 9.84487 8.5269 9.84326 8.47514C9.84166 8.42337 9.85205 8.37194 9.87363 8.32487C9.94939 8.08917 9.98306 7.85348 10.0504 7.56729C10.7176 8.07771 11.5017 8.41335 12.3315 8.54372C12.3989 8.55214 12.4831 8.73732 12.4831 8.84675C12.4915 10.1515 12.4915 11.4478 12.4915 12.7525V14.537ZM16.3467 17.643C16.0413 17.6517 15.7443 17.5417 15.5183 17.3361C15.2923 17.1305 15.1547 16.8453 15.1346 16.5404C15.1359 16.4613 15.1555 16.3836 15.1921 16.3135C15.2286 16.2433 15.281 16.1827 15.345 16.1363C15.8164 15.9511 16.3046 15.808 16.7844 15.6481C16.7928 15.6818 16.8012 15.707 16.8097 15.7407C17.3988 15.7407 17.5588 15.9175 17.5336 16.4983C17.5195 16.8046 17.3887 17.0939 17.1679 17.3068C16.9472 17.5197 16.6533 17.64 16.3467 17.643Z" fill="#4E4E4E"/>' +
                '<path d="M7.0202 6.47303V9.35182C7.02871 9.47226 7.01081 9.59311 6.96777 9.70592C6.92473 9.81873 6.85758 9.92079 6.771 10.005C6.68443 10.0891 6.58053 10.1534 6.46655 10.1932C6.35257 10.2331 6.23127 10.2476 6.11111 10.2357H5.18518C4.88211 10.2357 4.57071 10.2357 4.25926 10.244H3.6532C3.24916 10.244 2.84512 10.244 2.44949 10.2357C2.32644 10.2492 2.20193 10.235 2.08506 10.1942C1.96818 10.1534 1.86189 10.087 1.77396 9.9999C1.68602 9.91277 1.61866 9.8071 1.5768 9.69061C1.53494 9.57411 1.51962 9.44974 1.53199 9.32657V6.48145C1.52049 6.36104 1.5356 6.23957 1.57625 6.12565C1.61691 6.01173 1.6821 5.90813 1.76723 5.8222C1.85236 5.73627 1.95534 5.6701 2.06887 5.62838C2.18241 5.58666 2.30373 5.57041 2.42424 5.58078C3.6532 5.57236 4.89057 5.57236 6.11953 5.58078C6.23994 5.56927 6.36141 5.58438 6.47533 5.62503C6.58926 5.66569 6.69285 5.73088 6.77878 5.81601C6.86472 5.90114 6.93088 6.00412 6.9726 6.11766C7.01432 6.2312 7.03057 6.35252 7.0202 6.47303Z" fill="#4E4E4E"/>' +
                '<path d="M9.47824 11.2289V12.1633C8.00517 12.1633 6.5742 12.1633 5.15164 12.1549C5.10402 12.1498 5.05788 12.1353 5.01596 12.1122C4.97403 12.0891 4.93716 12.0578 4.90753 12.0202C4.80729 11.8948 4.72512 11.7559 4.66342 11.6077C4.39411 10.9175 4.51191 10.7407 5.24423 10.7407H8.97319C9.4109 10.7407 9.47824 10.8081 9.47824 11.2289Z" fill="#4E4E4E"/>' +
                '<path d="M11.6752 3.12284C11.6727 3.39337 11.59 3.65709 11.4377 3.88065C11.2853 4.1042 11.07 4.27755 10.8191 4.37877C10.5682 4.47999 10.293 4.50454 10.0281 4.44931C9.76327 4.39409 9.52075 4.26156 9.33122 4.0685C9.14169 3.87544 9.01366 3.63051 8.96333 3.36468C8.913 3.09886 8.94263 2.82408 9.04846 2.5751C9.1543 2.32611 9.33159 2.1141 9.55792 1.96588C9.78425 1.81765 10.0495 1.73987 10.32 1.74237C10.4997 1.74368 10.6774 1.78046 10.8429 1.85061C11.0084 1.92076 11.1584 2.0229 11.2843 2.15116C11.4102 2.27942 11.5095 2.43127 11.5766 2.59802C11.6437 2.76477 11.6772 2.94312 11.6752 3.12284Z" fill="#4E4E4E"/>' +
                "</svg></div>" +
                tabLabel +
                "</div>";
        }  else {
            html_data += '<div class="d-flex align-items-center justify-content-center">' +
            tabType + " -> " +
            tabLabel +
            "</div>";
        }
        return html_data;


    }

    function initPOSData() {
        // Fetch POS data and then fetch tables
        GetPOSInitData()
        .then(response => {
            console.log("POS data response:", response);
            if (!response.success) {
                logoutBtn();
                throw new Error("Failed to fetch POS data: " + (response.error || "Unknown error"));
            }
            // Handle the POS data as needed

            const data = response.data;

            if(data.defaultInvoiceTemplate){
                localStorage.setItem('def_invoice_template', data.defaultInvoiceTemplate);
                const DefaultInvoiceTemplate = JSON.parse(data.defaultInvoiceTemplate);
                localStorage.setItem('def_invoice_type', DefaultInvoiceTemplate.invoicing);
            }

            localStorage.setItem('sections', JSON.stringify(data.sections));
            localStorage.setItem('menus', JSON.stringify(data.menus));
            localStorage.setItem('invoiceTemplates', JSON.stringify(data.invoiceTemplates));
            localStorage.setItem('invoiceSettings', JSON.stringify(data.invoiceSettings));
            localStorage.setItem('restoPrinterSettings', JSON.stringify(data.restoPrinterSettings));
            localStorage.setItem('receiptChannels', JSON.stringify(data.receiptChannels));
            localStorage.setItem('userInfo', JSON.stringify(data.userInfo));
            localStorage.setItem('promoCodes', JSON.stringify(data.promoCodes));
            localStorage.setItem('printerNames', JSON.stringify(data.printerNames));


            renderPrintterSettings();
            
            OMSdate = data.userInfo[0].oms_date;
            DayCloseFlag = data.userInfo[0].is_day_close || 0;
            window.IsDT = data.userInfo[0].isdt || 0;
            window.TAT = data.userInfo[0].tat || 0;
            UPIQRCPath = data.userInfo[0].upi_qrc || null;

            $(".crnt-oms-date").html(date_formate_invoice(OMSdate))
            if(DayCloseFlag == 1){
                $("#day-end-container").html(`<a class="dropdown-item one-page-link py-3 d-flex align-items-center" href="javascript:void(0)" onclick="checkDayEnd()">
                                                <span class="material-icons-round mr-2 d-flex" style="padding-left:1px">
                                                    <svg width="18" height="18" viewBox="0 0 51 53" fill="#435064" xmlns="http://www.w3.org/2000/svg">
                                                        <path d="M27.6112 30.2578V33.3539H23.3892V30.2578C23.3892 29.6979 23.6116 29.1609 24.0075 28.7651C24.4034 28.3692 24.9403 28.1468 25.5002 28.1468C26.0601 28.1468 26.597 28.3692 26.9929 28.7651C27.3888 29.1609 27.6112 29.6979 27.6112 30.2578ZM50.8323 21.9545V44.3311C50.9959 45.4781 50.8903 46.6475 50.5238 47.7466C50.1574 48.8457 49.54 49.8444 48.7208 50.6637C47.9015 51.483 46.9028 52.1003 45.8037 52.4667C44.7046 52.8332 43.5352 52.9388 42.3882 52.7752H8.61213C7.46513 52.9388 6.29579 52.8332 5.19667 52.4667C4.09755 52.1003 3.09883 51.483 2.27957 50.6637C1.46031 49.8444 0.843005 48.8457 0.476524 47.7466C0.110044 46.6475 0.00444916 45.4781 0.1681 44.3311V21.9545C0.1681 21.8436 0.189941 21.7338 0.232376 21.6313C0.274811 21.5289 0.337009 21.4358 0.415419 21.3574C0.493829 21.279 0.586916 21.2168 0.689363 21.1743C0.791811 21.1319 0.901613 21.1101 1.0125 21.1101H49.9879C50.0987 21.1101 50.2085 21.1319 50.311 21.1743C50.4134 21.2168 50.5065 21.279 50.5849 21.3574C50.6633 21.4358 50.7255 21.5289 50.768 21.6313C50.8104 21.7338 50.8323 21.8436 50.8323 21.9545ZM33.9442 37.1537C34.0492 36.4105 33.8971 35.6537 33.5132 35.0087C33.1293 34.3638 32.5366 33.8693 31.8332 33.6072V30.2578C31.8332 28.5781 31.166 26.9673 29.9783 25.7796C28.7906 24.592 27.1798 23.9247 25.5002 23.9247C23.8206 23.9247 22.2097 24.592 21.0221 25.7796C19.8344 26.9673 19.1672 28.5781 19.1672 30.2578V33.6072C18.4664 33.8688 17.8757 34.3611 17.492 35.0031C17.1083 35.6451 16.9546 36.3986 17.0562 37.1396V43.0505C16.9823 43.5667 17.0296 44.093 17.1944 44.5877C17.3593 45.0824 17.6371 45.5319 18.0058 45.9006C18.3745 46.2694 18.824 46.5471 19.3188 46.712C19.8135 46.8768 20.3398 46.9242 20.856 46.8503H30.1444C30.6606 46.9242 31.1869 46.8768 31.6816 46.712C32.1763 46.5471 32.6259 46.2694 32.9946 45.9006C33.3633 45.5319 33.6411 45.0824 33.8059 44.5877C33.9707 44.093 34.0181 43.5667 33.9442 43.0505V37.1537ZM42.3882 6.33302H38.8699V2.11101C38.8699 1.55113 38.6475 1.01419 38.2516 0.618299C37.8557 0.222409 37.3188 0 36.7589 0C36.199 0 35.6621 0.222409 35.2662 0.618299C34.8703 1.01419 34.6479 1.55113 34.6479 2.11101V6.33302H16.3525V2.11101C16.3525 1.55113 16.1301 1.01419 15.7342 0.618299C15.3383 0.222409 14.8013 0 14.2415 0C13.6816 0 13.1447 0.222409 12.7488 0.618299C12.3529 1.01419 12.1305 1.55113 12.1305 2.11101V6.33302H8.61213C7.46513 6.16937 6.29579 6.27496 5.19667 6.64145C4.09755 7.00793 3.09883 7.62523 2.27957 8.44449C1.46031 9.26375 0.843005 10.2625 0.476524 11.3616C0.110044 12.4607 0.00444916 13.6301 0.1681 14.777V16.0436C0.1681 16.2676 0.257063 16.4824 0.415419 16.6407C0.573776 16.7991 0.788553 16.8881 1.0125 16.8881H49.9879C50.2118 16.8881 50.4266 16.7991 50.5849 16.6407C50.7433 16.4824 50.8323 16.2676 50.8323 16.0436V14.777C50.9959 13.6301 50.8903 12.4607 50.5238 11.3616C50.1574 10.2625 49.54 9.26375 48.7208 8.44449C47.9015 7.62523 46.9028 7.00793 45.8037 6.64145C44.7046 6.27496 43.5352 6.16937 42.3882 6.33302Z" fill=""></path>
                                                    </svg>
                                                </span> Day End
                                            </a>`).show();
                $("#omsDate").html(date_formate_invoice(data.userInfo[0].oms_date));
            } else {
                $("#day-end-container").html('').hide();
                $("#omsDate").html(getCurrentDateYYYYMMDD());
            }

            updateTabSections(data.sections);

            const printerSettings = data.restoPrinterSettings || {};
            
            if(printerSettings.print_invoice_enabled){
                $(".create_invoice_cls").html("Generate & Print Invoice");
            } else {
                $(".create_invoice_cls").html("Generate Invoice");
            }

            if(printerSettings.print_kot_enabled){                    
                $(".check_save_kot").html("Save & Print");
            } else {
                $(".check_save_kot").html("Save");
            }

            if(IsDT == 0){
                $(".delivery-track-col").hide();
                $(".pmd-floating-action").show();
                $(".tbl-nact").show();
                smlActiveOrder = false;
                toggleTBLView(false);
            } else { 
                $(".delivery-track-col").show();
                $(".pmd-floating-action").hide();
                $(".tbl-nact").hide();
                $("#all_tbl_view").prop("checked", true).trigger('click');
                smlActiveOrder = false;     
                $("#dine_room_in_body").addClass("active-tables");
                toggleTBLView(false);   
            }
            
            
            const completeMenu = data.menus.length > 0 ? true : false;
            const completeInvTMP = data.invoiceTemplates.length > 0 ? true : false;
            const completeRCPTChanels = data.receiptChannels.length > 0 ? true : false;
            const completeTables = data.sections.length > 0 ? true : false;

            if(!completeMenu || !completeInvTMP || !completeRCPTChanels || !completeTables) {
                $("#requiredItems").html(`<p class="pb-1 cmpt-tables d-flex align-items-center flex-wrap">${completeTables ? `<i class="material-icons text-success mr-1">check_box</i>` : `<i class="material-icons mr-1">check_box_outline_blank</i>`}<strong class="neutral_800">Tables </strong><span class="fs14"> - add at least one table</span></p>
                <p class="pb-1 cmpt-menu d-flex align-items-center flex-wrap">${completeMenu ? `<i class="material-icons text-success mr-1">check_box</i>` : `<i class="material-icons mr-1">check_box_outline_blank</i>`}<strong class="neutral_800">Menu Items </strong><span class="fs14"> - add at least one item</span></p>
                <p class="pb-1 cmpt-rcpt d-flex align-items-center flex-wrap">${completeRCPTChanels ? `<i class="material-icons text-success mr-1">check_box</i>` : `<i class="material-icons mr-1">check_box_outline_blank</i>`}<strong class="neutral_800">Receipt Accounts </strong><span class="fs14"> - add at least one account</span></p>
                <p class="pb-1 cmpt-inv-tmp d-flex align-items-center flex-wrap">${completeInvTMP ? `<i class="material-icons text-success mr-1">check_box</i>` : `<i class="material-icons mr-1">check_box_outline_blank</i>`}<strong class="neutral_800">Invoice Templates </strong><span class="fs14"> - add at least one template</span></p>
                `);               
                $("#incompleteSetupAlert").modal("show");
            }
        })
        .catch(err => {
            console.error("Failed to fetch POS data:", err);
        });
    }

    function updateTabSections(tab_sections) {
        // Clear existing content
        $('.sel_tab_sectionsbox').empty();

        if ((IsDT == 1 && tab_sections.length > 1) || tab_sections.length > 4) {
            var selectHtml = ``;
            
            $.each(tab_sections, function(index, section) {
                selectHtml += `<option value="${section.id}" data-tab-type="${section.tab_type}">${section.section}</option>`;
            });
            
            $('.sel_tab_sectionsbox').html(`<select class="form-control sel_tab_sections" id="select_tab_sections" style="max-width:250px;">
                ${selectHtml}
                </select>`);

            $('#select_tab_sections').select2({
                templateSelection: optionFormat,
                templateResult: optionFormat
            });
        }  else {
            var pillsHtml = '<div id="tab-sections-nav" class="tab-sections">';
                    
            $.each(tab_sections, function(index, section) {
                let iconHtml = '';

                // Determine icon based on tab_type
                switch(section.tab_type) {
                    case 1:
                        iconHtml = `<svg class="mr-2" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M18.9996 4.93426V11.2989C18.8984 11.6466 18.7399 11.9591 18.3878 12.1088C18.2029 12.188 17.9961 12.2276 17.798 12.2408C17.4547 12.2628 17.1113 12.2452 16.7592 12.2452V15.2427C17.1113 15.2427 17.4547 15.2383 17.798 15.2427C18.0489 15.2471 18.1941 15.3527 18.2293 15.542C18.2734 15.7488 18.1589 15.9293 17.9476 15.9733C17.8728 15.9865 17.798 15.9953 17.7232 15.9953C16.8208 15.9953 15.9185 15.9953 15.0162 15.9953C14.6817 15.9953 14.5056 15.8677 14.5012 15.6256C14.4968 15.3791 14.6817 15.2427 15.025 15.2427C15.3419 15.2427 15.6544 15.2427 15.989 15.2427V12.2452H15.8041C15.2495 12.2452 14.6905 12.254 14.1359 12.2452C13.238 12.2276 12.7142 11.2989 13.172 10.5374C13.3964 10.1677 13.7442 9.99603 14.1755 9.99603C14.959 9.99603 15.7469 9.99603 16.5303 9.99603H16.7504V9.78915C16.7504 8.26182 16.7504 6.73008 16.7504 5.20275C16.7504 4.65696 17.0233 4.23881 17.4811 4.07155C18.0929 3.84707 18.7443 4.16839 18.9424 4.789C18.96 4.84182 18.982 4.88584 18.9996 4.93426Z" fill="#54647D"></path><path d="M15.2454 8.80316C15.241 9.08926 15.1266 9.23892 14.8405 9.24772C14.4355 9.25652 14.0966 9.41938 13.7621 9.61745C12.8774 10.1412 11.9927 10.1368 11.1036 9.61745C10.8835 9.4898 10.6502 9.38417 10.3949 9.25212V15.2382C10.4521 15.2426 10.5138 15.247 10.5754 15.247C10.9935 15.247 11.4073 15.2426 11.821 15.2514C12.1511 15.2558 12.3404 15.5287 12.2084 15.7884C12.1203 15.9645 11.9575 16.0041 11.7814 16.0041H10.5666C9.80071 16.0041 9.03044 16.0041 8.26458 16.0041C7.93446 16.0041 7.754 15.8676 7.754 15.6256C7.754 15.3835 7.93446 15.247 8.26458 15.247C8.70913 15.247 9.15369 15.247 9.61145 15.247V9.26532C9.44859 9.33575 9.30334 9.39737 9.16249 9.45899C8.80597 9.61745 8.46705 9.83312 8.09732 9.92996C7.4855 10.0884 6.87369 10.0004 6.3235 9.66587C5.95377 9.44139 5.58404 9.24772 5.13508 9.23892C4.87539 9.23451 4.76095 9.08486 4.75655 8.82517C4.75215 8.46865 4.74774 8.11212 4.75655 7.75119C4.78736 6.85768 5.40798 6.24587 6.31469 6.24147C8.77075 6.23266 11.2224 6.23266 13.6785 6.24147C14.616 6.24587 15.2366 6.87969 15.2454 7.81282C15.2498 8.14733 15.2498 8.47305 15.2454 8.80316Z" fill="#54647D"></path><path d="M6.5435 12.0209C6.32342 12.1881 6.07253 12.2497 5.79964 12.2453C5.20983 12.2453 4.61562 12.2453 4.01261 12.2453V15.234C4.06983 15.2384 4.13145 15.2428 4.19307 15.2428C4.48798 15.2428 4.77848 15.2384 5.07338 15.2472C5.32867 15.2516 5.49593 15.41 5.49593 15.6213C5.49593 15.837 5.32867 15.9954 5.07338 15.9954C4.10504 15.9999 3.14111 15.9999 2.17277 15.9954C1.91308 15.9954 1.75022 15.837 1.75462 15.6213C1.75462 15.4056 1.91748 15.2516 2.17717 15.2472C2.52929 15.2384 2.87701 15.2472 3.23794 15.2472V12.2497C2.88141 12.2497 2.52489 12.2497 2.17277 12.2497C1.78543 12.2497 1.46412 12.1089 1.23084 11.7964C1.07678 11.5939 1.00196 11.3606 1.00196 11.1097C1.00196 9.12464 0.997555 7.13955 1.00196 5.15005C1.00196 4.49862 1.50813 3.99685 2.12875 4.00125C2.75817 4.01005 3.24234 4.50303 3.24674 5.16326C3.25114 6.69939 3.24674 8.23553 3.24674 9.76727V10.0006H4.09624C4.68605 10.0006 5.28025 9.99615 5.87006 10.005C6.37624 10.0138 6.79438 10.3219 6.93523 10.7752C7.08929 11.2374 6.93964 11.7216 6.5435 12.0209Z" fill="#54647D"></path></svg>`;
                        break;
                    case 2:
                        iconHtml = `<svg class="mr-2" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M16.295 9.89027C16.295 9.36498 16.2709 8.8397 16.2179 8.32405C16.0685 6.85903 15.6396 5.47594 14.965 4.16996C14.7963 3.84708 14.5264 3.68323 14.165 3.68323C11.2783 3.68323 8.39166 3.68323 5.50983 3.68323C5.13875 3.68323 4.86888 3.8519 4.69539 4.1796C3.82795 5.85666 3.35086 7.64455 3.34122 9.53847C3.32676 12.0974 3.3364 14.6612 3.3364 17.2202C3.3364 17.3165 3.34122 17.4129 3.36531 17.5045C3.49061 18.025 3.90506 18.3334 4.48335 18.3334C6.26161 18.3334 8.03987 18.3334 9.82295 18.3334C11.5771 18.3334 13.3361 18.3334 15.0903 18.3334C15.2204 18.3334 15.3553 18.3334 15.4854 18.2997C16.0011 18.1792 16.3095 17.7551 16.3095 17.1768C16.2999 14.748 16.3047 12.3191 16.295 9.89027ZM7.66398 6.96988C7.66398 6.70964 7.77 6.6229 8.04951 6.6229C8.3242 6.6229 8.42058 6.71446 8.4254 6.96506C8.43022 7.20119 8.4254 7.43251 8.4254 7.66865C8.4254 7.91442 8.4254 8.1602 8.4254 8.40598C8.4254 8.60356 8.36757 8.65657 8.16517 8.66139C7.66398 8.67103 7.66398 8.67103 7.66398 8.1602C7.66398 7.76503 7.66398 7.36986 7.66398 6.96988ZM9.46151 8.74813C9.43742 9.20113 9.22055 9.57703 8.82539 9.82762C8.66636 9.924 8.60853 10.0493 8.60853 10.2276C8.61334 11.7456 8.61334 13.2637 8.60853 14.7817C8.60853 15.119 8.41576 15.3552 8.11216 15.3889C7.77 15.4274 7.48567 15.172 7.48085 14.8106C7.47603 14.0395 7.48085 13.2685 7.48085 12.4974C7.48085 11.7312 7.48085 10.9698 7.48085 10.2035C7.48085 10.0445 7.42784 9.93364 7.28808 9.8469C6.84954 9.57221 6.6375 9.15776 6.61823 8.65175C6.59895 8.09273 6.60859 7.53371 6.61341 6.96988C6.61341 6.71928 6.72425 6.6229 6.9893 6.6229C7.25917 6.6229 7.37001 6.71928 7.37483 6.96506C7.37965 7.44697 7.37483 7.92888 7.37483 8.41079C7.37483 8.74813 7.50976 8.87825 7.8471 8.87825C7.98686 8.87825 8.12179 8.87825 8.26155 8.87825C8.56515 8.87343 8.70491 8.7385 8.70491 8.43971C8.70491 7.96744 8.70491 7.49998 8.70491 7.03252C8.70491 6.68073 8.9796 6.4976 9.29284 6.66145C9.37477 6.70482 9.45669 6.83976 9.46151 6.93132C9.47597 7.53371 9.49043 8.14092 9.46151 8.74813ZM12.3144 9.72642C12.2325 9.7987 12.1843 9.95774 12.1843 10.0734C12.1747 11.6203 12.1795 13.1673 12.1795 14.719C12.1795 14.801 12.1843 14.8877 12.165 14.9696C12.1072 15.2154 11.8711 15.3937 11.6253 15.3889C11.3747 15.3889 11.1482 15.2058 11.0904 14.96C11.0711 14.8781 11.0711 14.7913 11.0711 14.7094C11.0711 13.9383 11.0711 13.1673 11.0711 12.3962C11.0711 11.6203 11.0663 10.8396 11.0759 10.0638C11.0759 9.89027 11.0181 9.77461 10.8832 9.66377C10.2181 9.12403 10.0398 7.99153 10.4928 7.25902C10.7868 6.78193 11.3072 6.55061 11.8711 6.63735C12.3964 6.71928 12.8445 7.14818 12.9602 7.7313C13.1096 8.512 12.9457 9.19149 12.3144 9.72642Z" fill="#54647D"></path><path d="M14.7046 2.81572C14.6949 3.10004 14.5311 3.27353 14.2468 3.29763C14.1986 3.30245 14.1504 3.29763 14.1022 3.29763C11.2541 3.29763 8.40118 3.29763 5.55309 3.29763C5.49526 3.29763 5.43261 3.29763 5.37478 3.28799C5.12419 3.25425 4.96516 3.08077 4.95552 2.82535C4.9507 2.60849 4.9507 2.39163 4.95552 2.17477C4.96034 1.85189 5.13383 1.67359 5.45671 1.66877C5.9338 1.66395 6.40607 1.66877 6.88316 1.66877H9.8421C11.2637 1.66877 12.6806 1.66877 14.0974 1.66877C14.5648 1.66877 14.7094 1.81334 14.7094 2.28561C14.7094 2.46874 14.7094 2.64223 14.7046 2.81572Z" fill="#54647D"></path></svg>`;
                        break;
                    case 3:
                        iconHtml = `<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="#54647D" xmlns="http://www.w3.org/2000/svg"><g clip-path="url(#clip0_160_9307)"><g clip-path="url(#clip1_160_9307)"><path d="M19 11.9212C19 13.3726 19 14.8241 19 16.2755C19.0005 16.5683 18.8755 16.7858 18.612 16.906C18.3619 17.0202 18.1081 16.9855 17.9299 16.781C17.8205 16.6413 17.7491 16.4753 17.7227 16.2993C17.6878 16.104 17.7147 15.8972 17.7147 15.6808H2.28811C2.28811 15.8972 2.29187 16.0991 2.28758 16.3004C2.27953 16.6792 2.001 16.9634 1.64357 16.9623C1.5579 16.962 1.47315 16.9444 1.39433 16.9105C1.3155 16.8767 1.2442 16.8272 1.18463 16.7651C1.12506 16.703 1.07842 16.6296 1.04746 16.549C1.01651 16.4684 1.00187 16.3824 1.0044 16.2961C1.00172 14.7775 0.994741 13.2584 1.00708 11.7394C1.01567 10.6743 1.87595 9.83765 2.95198 9.83494C4.994 9.82953 7.03549 9.83332 9.07752 9.83332C11.6949 9.83332 14.3124 9.83332 16.9301 9.83332C18.1918 9.83332 18.9995 10.6483 19 11.9212Z" fill=""></path><path d="M17.0717 4.7609V8.52858H15.1435C15.1435 8.33159 15.1445 8.13839 15.1429 7.94519C15.1386 7.14749 14.5934 6.59549 13.8045 6.59279C13.1954 6.59062 12.5864 6.59062 11.9777 6.59279C11.2 6.59603 10.6499 7.14912 10.6446 7.93004C10.643 8.12486 10.644 8.31914 10.644 8.52533H9.35871V7.99498C9.3571 7.12963 8.82633 6.59333 7.96927 6.59279C7.38001 6.59224 6.79128 6.59116 6.20202 6.59279C5.41204 6.59549 4.8641 7.14641 4.85981 7.94086C4.85874 8.12973 4.85927 8.31806 4.85927 8.52154H2.94068C2.93746 8.45877 2.93155 8.39383 2.93155 8.32888C2.93102 7.13396 2.93102 5.93922 2.93155 4.74466C2.93155 4.2484 3.17878 4.00018 3.67323 4H16.3241C16.8259 4 17.0712 4.25002 17.0717 4.7609Z" fill=""></path></g></g><defs><clipPath id="clip0_160_9307"><rect width="20" height="20" fill="white"></rect></clipPath><clipPath id="clip1_160_9307"><rect width="18" height="12.9706" fill="white" transform="translate(1 4)"></rect></clipPath></defs></svg>`;
                        break;
                    case 4:
                        iconHtml = `<svg class="mr-20" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M4.25938 10.2357C4.05736 10.2357 3.85534 10.2357 3.65332 10.2441H4.25938C4.57083 10.2357 4.88228 10.2357 5.18531 10.2357H4.25938Z" fill="#54647D"></path><path d="M18.2406 15.5218C18.1705 15.0442 17.9456 14.6027 17.6005 14.2651C17.2553 13.9276 16.809 13.7126 16.3299 13.6531C16.1952 13.6363 16.0689 13.6195 15.9258 13.6026C15.9998 13.2494 15.9655 12.8821 15.8273 12.5487C15.6891 12.2153 15.4536 11.9313 15.1514 11.734C14.8352 11.4317 14.5834 11.0685 14.4112 10.6664C14.2391 10.2642 14.1501 9.83135 14.1497 9.39389C14.3433 9.39389 14.4864 9.39389 14.6379 9.38547C14.7527 9.39042 14.8673 9.37132 14.9743 9.32939C15.0812 9.28746 15.1783 9.22363 15.2591 9.14198C15.34 9.06034 15.4028 8.9627 15.4437 8.85532C15.4846 8.74795 15.5026 8.63321 15.4965 8.51847C15.5049 8.36145 15.5049 8.2041 15.4965 8.04709C15.4991 7.93479 15.4785 7.82316 15.4359 7.71921C15.3933 7.61526 15.3298 7.52122 15.2492 7.44299C15.1686 7.36475 15.0727 7.30401 14.9675 7.26456C14.8623 7.22512 14.7501 7.20782 14.6379 7.21375C14.2086 7.20534 13.7709 7.21375 13.3332 7.21375C12.333 7.19294 11.3774 6.79625 10.6565 6.10264C10.5394 5.98776 10.4651 5.83627 10.446 5.67335C10.4234 5.43911 10.3205 5.21987 10.1549 5.0527C9.98924 4.88552 9.77096 4.78067 9.53693 4.75584C9.30016 4.72974 9.06207 4.79168 8.86802 4.92984C8.67398 5.068 8.53755 5.27272 8.48475 5.505C8.20697 6.75079 7.94602 8.005 7.70192 9.25921C7.66824 9.37545 7.66172 9.49788 7.68284 9.61705C7.70395 9.73622 7.75216 9.84894 7.82373 9.94654C7.8953 10.0441 7.98832 10.124 8.09563 10.1799C8.20294 10.2359 8.32167 10.2665 8.44266 10.2693C8.82986 10.3282 9.21707 10.3619 9.60427 10.3956C9.88205 10.4208 10.0083 10.5387 9.98302 10.8417C9.93251 11.4646 9.91568 12.0959 9.88201 12.7188C9.84834 13.2154 9.81467 13.7121 9.77258 14.2929C9.56176 14.0947 9.4112 13.8411 9.33822 13.5611C9.26525 13.2811 9.27285 12.9862 9.36012 12.7104C7.98807 12.7104 6.66652 12.702 5.34497 12.7104C5.29764 12.7157 5.25204 12.7312 5.21133 12.7559C5.17062 12.7806 5.1358 12.8139 5.10928 12.8535C4.80395 13.4879 4.53692 14.14 4.30962 14.8063C4.2118 15.0486 4.19417 15.3158 4.25931 15.5688C4.32445 15.8217 4.46893 16.0472 4.67157 16.2121C4.90813 16.3538 5.15931 16.4695 5.42073 16.5572C5.4691 16.9647 5.65915 17.3422 5.95766 17.6238C6.25617 17.9054 6.64414 18.0731 7.05377 18.0976C7.52391 18.1256 7.9866 17.9702 8.34452 17.6641C8.70245 17.358 8.92772 16.925 8.97296 16.4562H13.8719C14.1076 17.0454 14.1666 17.0707 14.6043 16.8097C14.7013 17.2616 14.9716 17.6574 15.3572 17.9124C15.7427 18.1673 16.2128 18.261 16.6666 18.1733C17.1097 18.0909 17.5034 17.8392 17.7642 17.4716C18.025 17.1039 18.1325 16.6492 18.0639 16.2037C18.0743 16.1076 18.0999 16.0139 18.1396 15.9259C18.1968 15.7982 18.231 15.6614 18.2406 15.5218ZM7.15478 17.5589C6.86345 17.5552 6.58375 17.444 6.36937 17.2467C6.15498 17.0494 6.02101 16.7799 5.99316 16.4898H8.34165C8.315 16.7848 8.17792 17.0589 7.95784 17.2571C7.73777 17.4553 7.45094 17.5631 7.15478 17.5589ZM12.4915 14.537H11.4225C11.5487 13.3922 11.6666 12.2558 11.7844 11.1279C11.8181 10.7912 11.8602 10.4629 11.8854 10.1346C11.9141 9.94073 11.8721 9.74303 11.767 9.57765C11.6619 9.41226 11.5007 9.29026 11.313 9.23396C10.9174 9.08239 10.5218 8.93934 10.1262 8.79624C10.075 8.78813 10.0264 8.76829 9.98423 8.73828C9.94203 8.70826 9.90734 8.66889 9.88288 8.62324C9.85843 8.57759 9.84487 8.5269 9.84326 8.47514C9.84166 8.42337 9.85205 8.37194 9.87363 8.32487C9.94939 8.08917 9.98306 7.85348 10.0504 7.56729C10.7176 8.07771 11.5017 8.41335 12.3315 8.54372C12.3989 8.55214 12.4831 8.73732 12.4831 8.84675C12.4915 10.1515 12.4915 11.4478 12.4915 12.7525V14.537ZM16.3467 17.643C16.0413 17.6517 15.7443 17.5417 15.5183 17.3361C15.2923 17.1305 15.1547 16.8453 15.1346 16.5404C15.1359 16.4613 15.1555 16.3836 15.1921 16.3135C15.2286 16.2433 15.281 16.1827 15.345 16.1363C15.8164 15.9511 16.3046 15.808 16.7844 15.6481C16.7928 15.6818 16.8012 15.707 16.8097 15.7407C17.3988 15.7407 17.5588 15.9175 17.5336 16.4983C17.5195 16.8046 17.3887 17.0939 17.1679 17.3068C16.9472 17.5197 16.6533 17.64 16.3467 17.643Z" fill="#54647D"></path><path d="M7.0202 6.47303V9.35182C7.02871 9.47226 7.01081 9.59311 6.96777 9.70592C6.92473 9.81873 6.85758 9.92079 6.771 10.005C6.68443 10.0891 6.58053 10.1534 6.46655 10.1932C6.35257 10.2331 6.23127 10.2476 6.11111 10.2357H5.18518C4.88211 10.2357 4.57071 10.2357 4.25926 10.244H3.6532C3.24916 10.244 2.84512 10.244 2.44949 10.2357C2.32644 10.2492 2.20193 10.235 2.08506 10.1942C1.96818 10.1534 1.86189 10.087 1.77396 9.9999C1.68602 9.91277 1.61866 9.8071 1.5768 9.69061C1.53494 9.57411 1.51962 9.44974 1.53199 9.32657V6.48145C1.52049 6.36104 1.5356 6.23957 1.57625 6.12565C1.61691 6.01173 1.6821 5.90813 1.76723 5.8222C1.85236 5.73627 1.95534 5.6701 2.06887 5.62838C2.18241 5.58666 2.30373 5.57041 2.42424 5.58078C3.6532 5.57236 4.89057 5.57236 6.11953 5.58078C6.23994 5.56927 6.36141 5.58438 6.47533 5.62503C6.58926 5.66569 6.69285 5.73088 6.77878 5.81601C6.86472 5.90114 6.93088 6.00412 6.9726 6.11766C7.01432 6.2312 7.03057 6.35252 7.0202 6.47303Z" fill="#54647D"></path><path d="M9.47824 11.2289V12.1633C8.00517 12.1633 6.5742 12.1633 5.15164 12.1549C5.10402 12.1498 5.05788 12.1353 5.01596 12.1122C4.97403 12.0891 4.93716 12.0578 4.90753 12.0202C4.80729 11.8948 4.72512 11.7559 4.66342 11.6077C4.39411 10.9175 4.51191 10.7407 5.24423 10.7407H8.97319C9.4109 10.7407 9.47824 10.8081 9.47824 11.2289Z" fill="#54647D"></path><path d="M11.6752 3.12284C11.6727 3.39337 11.59 3.65709 11.4377 3.88065C11.2853 4.1042 11.07 4.27755 10.8191 4.37877C10.5682 4.47999 10.293 4.50454 10.0281 4.44931C9.76327 4.39409 9.52075 4.26156 9.33122 4.0685C9.14169 3.87544 9.01366 3.63051 8.96333 3.36468C8.913 3.09886 8.94263 2.82408 9.04846 2.5751C9.1543 2.32611 9.33159 2.1141 9.55792 1.96588C9.78425 1.81765 10.0495 1.73987 10.32 1.74237C10.4997 1.74368 10.6774 1.78046 10.8429 1.85061C11.0084 1.92076 11.1584 2.0229 11.2843 2.15116C11.4102 2.27942 11.5095 2.43127 11.5766 2.59802C11.6437 2.76477 11.6772 2.94312 11.6752 3.12284Z" fill="#54647D"></path></svg>`;
                }
                pillsHtml += `
                    <label class="tab_section-pill ${index == 0 ? 'active' : ''}">
                        <input type="radio" class="tab_section" name="tab_section[]" ${index == 0 ? 'checked' : ''} value="${section.id}" data-tab-type="${section.tab_type}" id="tab_section${section.id}">
                        ${iconHtml}
                        <span class="text">${section.section}</span>
                    </label>`;
            });
            pillsHtml +="</div>";
            $('.sel_tab_sectionsbox').html(pillsHtml);
        }

        fetchTables();
    }

    function getTabTypeSVG(tabType) {
        let html_data = "";
        if (tabType == 1) {
            html_data += '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="#212529" xmlns="http://www.w3.org/2000/svg">' + '<path d="M18.9996 4.93426V11.2989C18.8984 11.6466 18.7399 11.9591 18.3878 12.1088C18.2029 12.188 17.9961 12.2276 17.798 12.2408C17.4547 12.2628 17.1113 12.2452 16.7592 12.2452V15.2427C17.1113 15.2427 17.4547 15.2383 17.798 15.2427C18.0489 15.2471 18.1941 15.3527 18.2293 15.542C18.2734 15.7488 18.1589 15.9293 17.9476 15.9733C17.8728 15.9865 17.798 15.9953 17.7232 15.9953C16.8208 15.9953 15.9185 15.9953 15.0162 15.9953C14.6817 15.9953 14.5056 15.8677 14.5012 15.6256C14.4968 15.3791 14.6817 15.2427 15.025 15.2427C15.3419 15.2427 15.6544 15.2427 15.989 15.2427V12.2452H15.8041C15.2495 12.2452 14.6905 12.254 14.1359 12.2452C13.238 12.2276 12.7142 11.2989 13.172 10.5374C13.3964 10.1677 13.7442 9.99603 14.1755 9.99603C14.959 9.99603 15.7469 9.99603 16.5303 9.99603H16.7504V9.78915C16.7504 8.26182 16.7504 6.73008 16.7504 5.20275C16.7504 4.65696 17.0233 4.23881 17.4811 4.07155C18.0929 3.84707 18.7443 4.16839 18.9424 4.789C18.96 4.84182 18.982 4.88584 18.9996 4.93426Z" fill=""/>' + '<path d="M15.2454 8.80316C15.241 9.08926 15.1266 9.23892 14.8405 9.24772C14.4355 9.25652 14.0966 9.41938 13.7621 9.61745C12.8774 10.1412 11.9927 10.1368 11.1036 9.61745C10.8835 9.4898 10.6502 9.38417 10.3949 9.25212V15.2382C10.4521 15.2426 10.5138 15.247 10.5754 15.247C10.9935 15.247 11.4073 15.2426 11.821 15.2514C12.1511 15.2558 12.3404 15.5287 12.2084 15.7884C12.1203 15.9645 11.9575 16.0041 11.7814 16.0041H10.5666C9.80071 16.0041 9.03044 16.0041 8.26458 16.0041C7.93446 16.0041 7.754 15.8676 7.754 15.6256C7.754 15.3835 7.93446 15.247 8.26458 15.247C8.70913 15.247 9.15369 15.247 9.61145 15.247V9.26532C9.44859 9.33575 9.30334 9.39737 9.16249 9.45899C8.80597 9.61745 8.46705 9.83312 8.09732 9.92996C7.4855 10.0884 6.87369 10.0004 6.3235 9.66587C5.95377 9.44139 5.58404 9.24772 5.13508 9.23892C4.87539 9.23451 4.76095 9.08486 4.75655 8.82517C4.75215 8.46865 4.74774 8.11212 4.75655 7.75119C4.78736 6.85768 5.40798 6.24587 6.31469 6.24147C8.77075 6.23266 11.2224 6.23266 13.6785 6.24147C14.616 6.24587 15.2366 6.87969 15.2454 7.81282C15.2498 8.14733 15.2498 8.47305 15.2454 8.80316Z" fill=""/>' + '<path d="M6.5435 12.0209C6.32342 12.1881 6.07253 12.2497 5.79964 12.2453C5.20983 12.2453 4.61562 12.2453 4.01261 12.2453V15.234C4.06983 15.2384 4.13145 15.2428 4.19307 15.2428C4.48798 15.2428 4.77848 15.2384 5.07338 15.2472C5.32867 15.2516 5.49593 15.41 5.49593 15.6213C5.49593 15.837 5.32867 15.9954 5.07338 15.9954C4.10504 15.9999 3.14111 15.9999 2.17277 15.9954C1.91308 15.9954 1.75022 15.837 1.75462 15.6213C1.75462 15.4056 1.91748 15.2516 2.17717 15.2472C2.52929 15.2384 2.87701 15.2472 3.23794 15.2472V12.2497C2.88141 12.2497 2.52489 12.2497 2.17277 12.2497C1.78543 12.2497 1.46412 12.1089 1.23084 11.7964C1.07678 11.5939 1.00196 11.3606 1.00196 11.1097C1.00196 9.12464 0.997555 7.13955 1.00196 5.15005C1.00196 4.49862 1.50813 3.99685 2.12875 4.00125C2.75817 4.01005 3.24234 4.50303 3.24674 5.16326C3.25114 6.69939 3.24674 8.23553 3.24674 9.76727V10.0006H4.09624C4.68605 10.0006 5.28025 9.99615 5.87006 10.005C6.37624 10.0138 6.79438 10.3219 6.93523 10.7752C7.08929 11.2374 6.93964 11.7216 6.5435 12.0209Z" fill=""/>' + "</svg>";
        } else if (tabType == 2) {
            html_data += '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="#212529" xmlns="http://www.w3.org/2000/svg">' + '<path d="M16.295 9.89027C16.295 9.36498 16.2709 8.8397 16.2179 8.32405C16.0685 6.85903 15.6396 5.47594 14.965 4.16996C14.7963 3.84708 14.5264 3.68323 14.165 3.68323C11.2783 3.68323 8.39166 3.68323 5.50983 3.68323C5.13875 3.68323 4.86888 3.8519 4.69539 4.1796C3.82795 5.85666 3.35086 7.64455 3.34122 9.53847C3.32676 12.0974 3.3364 14.6612 3.3364 17.2202C3.3364 17.3165 3.34122 17.4129 3.36531 17.5045C3.49061 18.025 3.90506 18.3334 4.48335 18.3334C6.26161 18.3334 8.03987 18.3334 9.82295 18.3334C11.5771 18.3334 13.3361 18.3334 15.0903 18.3334C15.2204 18.3334 15.3553 18.3334 15.4854 18.2997C16.0011 18.1792 16.3095 17.7551 16.3095 17.1768C16.2999 14.748 16.3047 12.3191 16.295 9.89027ZM7.66398 6.96988C7.66398 6.70964 7.77 6.6229 8.04951 6.6229C8.3242 6.6229 8.42058 6.71446 8.4254 6.96506C8.43022 7.20119 8.4254 7.43251 8.4254 7.66865C8.4254 7.91442 8.4254 8.1602 8.4254 8.40598C8.4254 8.60356 8.36757 8.65657 8.16517 8.66139C7.66398 8.67103 7.66398 8.67103 7.66398 8.1602C7.66398 7.76503 7.66398 7.36986 7.66398 6.96988ZM9.46151 8.74813C9.43742 9.20113 9.22055 9.57703 8.82539 9.82762C8.66636 9.924 8.60853 10.0493 8.60853 10.2276C8.61334 11.7456 8.61334 13.2637 8.60853 14.7817C8.60853 15.119 8.41576 15.3552 8.11216 15.3889C7.77 15.4274 7.48567 15.172 7.48085 14.8106C7.47603 14.0395 7.48085 13.2685 7.48085 12.4974C7.48085 11.7312 7.48085 10.9698 7.48085 10.2035C7.48085 10.0445 7.42784 9.93364 7.28808 9.8469C6.84954 9.57221 6.6375 9.15776 6.61823 8.65175C6.59895 8.09273 6.60859 7.53371 6.61341 6.96988C6.61341 6.71928 6.72425 6.6229 6.9893 6.6229C7.25917 6.6229 7.37001 6.71928 7.37483 6.96506C7.37965 7.44697 7.37483 7.92888 7.37483 8.41079C7.37483 8.74813 7.50976 8.87825 7.8471 8.87825C7.98686 8.87825 8.12179 8.87825 8.26155 8.87825C8.56515 8.87343 8.70491 8.7385 8.70491 8.43971C8.70491 7.96744 8.70491 7.49998 8.70491 7.03252C8.70491 6.68073 8.9796 6.4976 9.29284 6.66145C9.37477 6.70482 9.45669 6.83976 9.46151 6.93132C9.47597 7.53371 9.49043 8.14092 9.46151 8.74813ZM12.3144 9.72642C12.2325 9.7987 12.1843 9.95774 12.1843 10.0734C12.1747 11.6203 12.1795 13.1673 12.1795 14.719C12.1795 14.801 12.1843 14.8877 12.165 14.9696C12.1072 15.2154 11.8711 15.3937 11.6253 15.3889C11.3747 15.3889 11.1482 15.2058 11.0904 14.96C11.0711 14.8781 11.0711 14.7913 11.0711 14.7094C11.0711 13.9383 11.0711 13.1673 11.0711 12.3962C11.0711 11.6203 11.0663 10.8396 11.0759 10.0638C11.0759 9.89027 11.0181 9.77461 10.8832 9.66377C10.2181 9.12403 10.0398 7.99153 10.4928 7.25902C10.7868 6.78193 11.3072 6.55061 11.8711 6.63735C12.3964 6.71928 12.8445 7.14818 12.9602 7.7313C13.1096 8.512 12.9457 9.19149 12.3144 9.72642Z" fill=""/>' + '<path d="M14.7046 2.81572C14.6949 3.10004 14.5311 3.27353 14.2468 3.29763C14.1986 3.30245 14.1504 3.29763 14.1022 3.29763C11.2541 3.29763 8.40118 3.29763 5.55309 3.29763C5.49526 3.29763 5.43261 3.29763 5.37478 3.28799C5.12419 3.25425 4.96516 3.08077 4.95552 2.82535C4.9507 2.60849 4.9507 2.39163 4.95552 2.17477C4.96034 1.85189 5.13383 1.67359 5.45671 1.66877C5.9338 1.66395 6.40607 1.66877 6.88316 1.66877H9.8421C11.2637 1.66877 12.6806 1.66877 14.0974 1.66877C14.5648 1.66877 14.7094 1.81334 14.7094 2.28561C14.7094 2.46874 14.7094 2.64223 14.7046 2.81572Z" fill=""/>' + "</svg>";
        } else if (tabType == 3) {
            html_data += '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="#212529" xmlns="http://www.w3.org/2000/svg">' + '<g clip-path="url(#clip0_160_9307)">' + '<g clip-path="url(#clip1_160_9307)">' + '<path d="M19 11.9212C19 13.3726 19 14.8241 19 16.2755C19.0005 16.5683 18.8755 16.7858 18.612 16.906C18.3619 17.0202 18.1081 16.9855 17.9299 16.781C17.8205 16.6413 17.7491 16.4753 17.7227 16.2993C17.6878 16.104 17.7147 15.8972 17.7147 15.6808H2.28811C2.28811 15.8972 2.29187 16.0991 2.28758 16.3004C2.27953 16.6792 2.001 16.9634 1.64357 16.9623C1.5579 16.962 1.47315 16.9444 1.39433 16.9105C1.3155 16.8767 1.2442 16.8272 1.18463 16.7651C1.12506 16.703 1.07842 16.6296 1.04746 16.549C1.01651 16.4684 1.00187 16.3824 1.0044 16.2961C1.00172 14.7775 0.994741 13.2584 1.00708 11.7394C1.01567 10.6743 1.87595 9.83765 2.95198 9.83494C4.994 9.82953 7.03549 9.83332 9.07752 9.83332C11.6949 9.83332 14.3124 9.83332 16.9301 9.83332C18.1918 9.83332 18.9995 10.6483 19 11.9212Z" fill=""/>' + '<path d="M17.0717 4.7609V8.52858H15.1435C15.1435 8.33159 15.1445 8.13839 15.1429 7.94519C15.1386 7.14749 14.5934 6.59549 13.8045 6.59279C13.1954 6.59062 12.5864 6.59062 11.9777 6.59279C11.2 6.59603 10.6499 7.14912 10.6446 7.93004C10.643 8.12486 10.644 8.31914 10.644 8.52533H9.35871V7.99498C9.3571 7.12963 8.82633 6.59333 7.96927 6.59279C7.38001 6.59224 6.79128 6.59116 6.20202 6.59279C5.41204 6.59549 4.8641 7.14641 4.85981 7.94086C4.85874 8.12973 4.85927 8.31806 4.85927 8.52154H2.94068C2.93746 8.45877 2.93155 8.39383 2.93155 8.32888C2.93102 7.13396 2.93102 5.93922 2.93155 4.74466C2.93155 4.2484 3.17878 4.00018 3.67323 4H16.3241C16.8259 4 17.0712 4.25002 17.0717 4.7609Z" fill=""/>' + "</g>" + "</g>" + "<defs>" + '<clipPath id="clip0_160_9307">' + '<rect width="20" height="20" fill="white"/>' + "</clipPath>" + '<clipPath id="clip1_160_9307">' + '<rect width="18" height="12.9706" fill="white" transform="translate(1 4)"/>' + "</clipPath>" + "</defs>" + "</svg>";
        } else if (tabType == 4) {
            html_data += '<svg width="20" class="mr-1" height="20" viewBox="0 0 20 20" fill="#212529" xmlns="http://www.w3.org/2000/svg">' + '<path d="M4.25938 10.2357C4.05736 10.2357 3.85534 10.2357 3.65332 10.2441H4.25938C4.57083 10.2357 4.88228 10.2357 5.18531 10.2357H4.25938Z" fill=""/>' + '<path d="M18.2406 15.5218C18.1705 15.0442 17.9456 14.6027 17.6005 14.2651C17.2553 13.9276 16.809 13.7126 16.3299 13.6531C16.1952 13.6363 16.0689 13.6195 15.9258 13.6026C15.9998 13.2494 15.9655 12.8821 15.8273 12.5487C15.6891 12.2153 15.4536 11.9313 15.1514 11.734C14.8352 11.4317 14.5834 11.0685 14.4112 10.6664C14.2391 10.2642 14.1501 9.83135 14.1497 9.39389C14.3433 9.39389 14.4864 9.39389 14.6379 9.38547C14.7527 9.39042 14.8673 9.37132 14.9743 9.32939C15.0812 9.28746 15.1783 9.22363 15.2591 9.14198C15.34 9.06034 15.4028 8.9627 15.4437 8.85532C15.4846 8.74795 15.5026 8.63321 15.4965 8.51847C15.5049 8.36145 15.5049 8.2041 15.4965 8.04709C15.4991 7.93479 15.4785 7.82316 15.4359 7.71921C15.3933 7.61526 15.3298 7.52122 15.2492 7.44299C15.1686 7.36475 15.0727 7.30401 14.9675 7.26456C14.8623 7.22512 14.7501 7.20782 14.6379 7.21375C14.2086 7.20534 13.7709 7.21375 13.3332 7.21375C12.333 7.19294 11.3774 6.79625 10.6565 6.10264C10.5394 5.98776 10.4651 5.83627 10.446 5.67335C10.4234 5.43911 10.3205 5.21987 10.1549 5.0527C9.98924 4.88552 9.77096 4.78067 9.53693 4.75584C9.30016 4.72974 9.06207 4.79168 8.86802 4.92984C8.67398 5.068 8.53755 5.27272 8.48475 5.505C8.20697 6.75079 7.94602 8.005 7.70192 9.25921C7.66824 9.37545 7.66172 9.49788 7.68284 9.61705C7.70395 9.73622 7.75216 9.84894 7.82373 9.94654C7.8953 10.0441 7.98832 10.124 8.09563 10.1799C8.20294 10.2359 8.32167 10.2665 8.44266 10.2693C8.82986 10.3282 9.21707 10.3619 9.60427 10.3956C9.88205 10.4208 10.0083 10.5387 9.98302 10.8417C9.93251 11.4646 9.91568 12.0959 9.88201 12.7188C9.84834 13.2154 9.81467 13.7121 9.77258 14.2929C9.56176 14.0947 9.4112 13.8411 9.33822 13.5611C9.26525 13.2811 9.27285 12.9862 9.36012 12.7104C7.98807 12.7104 6.66652 12.702 5.34497 12.7104C5.29764 12.7157 5.25204 12.7312 5.21133 12.7559C5.17062 12.7806 5.1358 12.8139 5.10928 12.8535C4.80395 13.4879 4.53692 14.14 4.30962 14.8063C4.2118 15.0486 4.19417 15.3158 4.25931 15.5688C4.32445 15.8217 4.46893 16.0472 4.67157 16.2121C4.90813 16.3538 5.15931 16.4695 5.42073 16.5572C5.4691 16.9647 5.65915 17.3422 5.95766 17.6238C6.25617 17.9054 6.64414 18.0731 7.05377 18.0976C7.52391 18.1256 7.9866 17.9702 8.34452 17.6641C8.70245 17.358 8.92772 16.925 8.97296 16.4562H13.8719C14.1076 17.0454 14.1666 17.0707 14.6043 16.8097C14.7013 17.2616 14.9716 17.6574 15.3572 17.9124C15.7427 18.1673 16.2128 18.261 16.6666 18.1733C17.1097 18.0909 17.5034 17.8392 17.7642 17.4716C18.025 17.1039 18.1325 16.6492 18.0639 16.2037C18.0743 16.1076 18.0999 16.0139 18.1396 15.9259C18.1968 15.7982 18.231 15.6614 18.2406 15.5218ZM7.15478 17.5589C6.86345 17.5552 6.58375 17.444 6.36937 17.2467C6.15498 17.0494 6.02101 16.7799 5.99316 16.4898H8.34165C8.315 16.7848 8.17792 17.0589 7.95784 17.2571C7.73777 17.4553 7.45094 17.5631 7.15478 17.5589ZM12.4915 14.537H11.4225C11.5487 13.3922 11.6666 12.2558 11.7844 11.1279C11.8181 10.7912 11.8602 10.4629 11.8854 10.1346C11.9141 9.94073 11.8721 9.74303 11.767 9.57765C11.6619 9.41226 11.5007 9.29026 11.313 9.23396C10.9174 9.08239 10.5218 8.93934 10.1262 8.79624C10.075 8.78813 10.0264 8.76829 9.98423 8.73828C9.94203 8.70826 9.90734 8.66889 9.88288 8.62324C9.85843 8.57759 9.84487 8.5269 9.84326 8.47514C9.84166 8.42337 9.85205 8.37194 9.87363 8.32487C9.94939 8.08917 9.98306 7.85348 10.0504 7.56729C10.7176 8.07771 11.5017 8.41335 12.3315 8.54372C12.3989 8.55214 12.4831 8.73732 12.4831 8.84675C12.4915 10.1515 12.4915 11.4478 12.4915 12.7525V14.537ZM16.3467 17.643C16.0413 17.6517 15.7443 17.5417 15.5183 17.3361C15.2923 17.1305 15.1547 16.8453 15.1346 16.5404C15.1359 16.4613 15.1555 16.3836 15.1921 16.3135C15.2286 16.2433 15.281 16.1827 15.345 16.1363C15.8164 15.9511 16.3046 15.808 16.7844 15.6481C16.7928 15.6818 16.8012 15.707 16.8097 15.7407C17.3988 15.7407 17.5588 15.9175 17.5336 16.4983C17.5195 16.8046 17.3887 17.0939 17.1679 17.3068C16.9472 17.5197 16.6533 17.64 16.3467 17.643Z" fill=""/>' + '<path d="M7.0202 6.47303V9.35182C7.02871 9.47226 7.01081 9.59311 6.96777 9.70592C6.92473 9.81873 6.85758 9.92079 6.771 10.005C6.68443 10.0891 6.58053 10.1534 6.46655 10.1932C6.35257 10.2331 6.23127 10.2476 6.11111 10.2357H5.18518C4.88211 10.2357 4.57071 10.2357 4.25926 10.244H3.6532C3.24916 10.244 2.84512 10.244 2.44949 10.2357C2.32644 10.2492 2.20193 10.235 2.08506 10.1942C1.96818 10.1534 1.86189 10.087 1.77396 9.9999C1.68602 9.91277 1.61866 9.8071 1.5768 9.69061C1.53494 9.57411 1.51962 9.44974 1.53199 9.32657V6.48145C1.52049 6.36104 1.5356 6.23957 1.57625 6.12565C1.61691 6.01173 1.6821 5.90813 1.76723 5.8222C1.85236 5.73627 1.95534 5.6701 2.06887 5.62838C2.18241 5.58666 2.30373 5.57041 2.42424 5.58078C3.6532 5.57236 4.89057 5.57236 6.11953 5.58078C6.23994 5.56927 6.36141 5.58438 6.47533 5.62503C6.58926 5.66569 6.69285 5.73088 6.77878 5.81601C6.86472 5.90114 6.93088 6.00412 6.9726 6.11766C7.01432 6.2312 7.03057 6.35252 7.0202 6.47303Z" fill=""/>' + '<path d="M9.47824 11.2289V12.1633C8.00517 12.1633 6.5742 12.1633 5.15164 12.1549C5.10402 12.1498 5.05788 12.1353 5.01596 12.1122C4.97403 12.0891 4.93716 12.0578 4.90753 12.0202C4.80729 11.8948 4.72512 11.7559 4.66342 11.6077C4.39411 10.9175 4.51191 10.7407 5.24423 10.7407H8.97319C9.4109 10.7407 9.47824 10.8081 9.47824 11.2289Z" fill=""/>' + '<path d="M11.6752 3.12284C11.6727 3.39337 11.59 3.65709 11.4377 3.88065C11.2853 4.1042 11.07 4.27755 10.8191 4.37877C10.5682 4.47999 10.293 4.50454 10.0281 4.44931C9.76327 4.39409 9.52075 4.26156 9.33122 4.0685C9.14169 3.87544 9.01366 3.63051 8.96333 3.36468C8.913 3.09886 8.94263 2.82408 9.04846 2.5751C9.1543 2.32611 9.33159 2.1141 9.55792 1.96588C9.78425 1.81765 10.0495 1.73987 10.32 1.74237C10.4997 1.74368 10.6774 1.78046 10.8429 1.85061C11.0084 1.92076 11.1584 2.0229 11.2843 2.15116C11.4102 2.27942 11.5095 2.43127 11.5766 2.59802C11.6437 2.76477 11.6772 2.94312 11.6752 3.12284Z" fill=""/>' + "</svg>";
        }
        return html_data;
    }

    // Format options
    window.optionFormat = function(item) {
        if (!item.id) {
            return item.text;
        }

        var span = document.createElement('span');
        var tabType = item.element.getAttribute('data-tab-type');
        var template = '';

        template += "<div class='d-flex align-items-center'>"
        template += getTabTypeSVG(tabType);
        template += item.text;
        template += "</div>";

        span.innerHTML = template;

        return $(span);
    }

    $(document).on("change", "input[name='tbl_view']", function (e) {
        const isRuning = $(this).attr('id') == "all_tbl_view" ? false : true; 
        toggleTBLView(isRuning);
    });
    
    function fetchTables() {
        $(".rldOMS").addClass("rotate");
        GetTables()
        .then(response => {
            console.log("Fetched tables:", response);
            if (!response.success) {
                throw new Error("Failed to fetch tables: " + (response.error || "Unknown error"));
            }

            GlobTables = response.data.tables;
            renderTableList(response.data.tables);
            renderPlaceOrderContainer();

            fetchPendingKitchenKots();
            
            fetchDashReports();
            
        })
        .catch(err => {
            console.error("Failed to fetch tables:", err);
        })
        .finally(() => {
            setTimeout(() => {
                $(".rldOMS").removeClass("rotate");
            }, 500);
        });      
    }
    window.fetchTables = fetchTables;

    function renderPlaceOrderContainer() {
        let tabSections = [];
        if(localStorage.getItem('sections')){
            tabSections = JSON.parse(localStorage.getItem('sections'));
        }

        // Get the container where tabs will be rendered
        const container = $('#onl-place-order-container');
        
        // Clear existing content
        container.html('');
        
        // Create the tab navigation
        const tabNav = $('<ul>', {
            class: 'nav row m-0 nav-tabs tab_box',
            style: 'height: auto !important;',
            role: 'tablist'
        });
        
        // Create the tab content container
        const tabContent = $('<div>', {
            class: 'tab-content'
        });
        
        // Loop through each section to create tabs and content panes
        tabSections.forEach((section, index) => {
            // Create tab navigation item
            const isActive = index === 0;
            
            const navItem = $('<li>', {
                class: 'col-auto m-0 p-0 nav-item'
            });
            
            const navLink = $('<a>', {
                class: `nav-link subtitle_2 neutral_700 d-flex align-items-center justify-content-center text-center ${isActive ? 'active' : ''}`,
                id: `section${section.id}-tab`,
                href: `#section${section.id}_tab_cnt`,
                role: 'tab',
                'data-toggle': 'tab',
                'aria-controls': `section${section.id}`,
                'aria-selected': isActive ? 'true' : 'false',
                style: 'height:100%;',
                text: section.section
            }).on('click', function() {
                change_temp_tab(section.id);
            });
            
            navItem.append(navLink);
            tabNav.append(navItem);
            
            // Create tab content pane
            const tabPane = $('<div>', {
                id: `section${section.id}_tab_cnt`,
                class: `container tab-pane p-0 ${isActive ? 'active show' : ''}`,
                role: 'tabpanel',
                'aria-labelledby': `section${section.id}-tab`
            });
            
            const tabPaneContent = $('<div>', {
                class: 'row m-0 onl-secction',
                id: `section${section.id}_body`
            });
            
            tabPane.append($('<br>'), tabPaneContent);
            tabContent.append(tabPane);
        });
        
        // Append everything to the container
        container.append(tabNav, tabContent);
        
        // Initialize the first tab if needed
        if (tabSections.length > 0) {
            change_temp_tab(tabSections[0].id);
        }
    }
    window.renderPlaceOrderContainer = renderPlaceOrderContainer;

    function change_temp_tab(type_val) {
        //dine 1 takeaway 2 room 3 delivery 4
        temp_tab_type = type_val;
    }

    function genrateTotalcollectionChart(rcptData) {
        // 1. Validate the incoming data
        if (!rcptData || !Array.isArray(rcptData)) {
            console.warn("Invalid or non-array rcptData:", rcptData);
            $("#ttlClctChart").html(''); // Clear the chart area
            return; 
        }

        // 2. Create a sorted copy of the data by 'id'
        const sortedData = [...rcptData].sort((a, b) => a.id - b.id);

        // If there's no data, clear the chart and exit early.
        if (sortedData.length === 0) {
            $("#ttlClctChart").html('');
            return;
        }

        let html_r = '';
        
        // 3. Calculate the total using the sorted data (more efficient with .reduce)
        const total = sortedData.reduce((sum, item) => sum + parseFloat(item.amount), 0);

        // 4. Generate the HTML using the sorted data
        for (let i = 0; i < sortedData.length; i++) {

            if (sortedData[i].amount <= 0) continue; // Skip entries with zero or negative amounts

            // Handle case where total is 0 to avoid division by zero
            const perc = total > 0 ? (sortedData[i].amount * 100) / total : 0;
            
            html_r +=
                '<div class="col-12">' +
                    '<div class="progress-card rcpt-wise-btn cp" data-rcpt-id="' + sortedData[i].id + '" data-rcpt-name="' + sortedData[i].name + '">' +
                        '<div class="progress_bar_data">' +
                            '<p class="data_heading text-left">' +
                                sortedData[i].name +
                            "</p>" +
                            '<div class="d-flex"><p class="data_amount">₹</p><p class="data_amount">' +
                                parseFloat(sortedData[i].amount).toFixed(2) +
                            "</p></div>" +
                        "</div>" +
                        '<div class="progressbar">' +
                            '<div style=" background-color: rgba(247, 75, 72, 0.24);border-radius: 3px;height: 6px;">' +
                                '<div style="background-color: #ab2421;width:' +
                                    perc.toFixed(2) +
                                    '%; height: 6px;border-radius: 3px;">' +
                                "</div>" +
                            "</div>" +
                        "</div>" +
                    "</div>" +
                "</div>";
        }

        $("#ttlClctChart").html(html_r);
    }
    window.genrateTotalcollectionChart = genrateTotalcollectionChart;

    // Fetch and render tables on dashboard load
    initPOSData();

    document.getElementById("tablesBtn")?.addEventListener("click", fetchTables);

}

function getCurrentTabSectionId() {
    const selectBox = $("#select_tab_sections");
    if(selectBox.length){
        const sectionId = selectBox.val();
        return sectionId;
    } else {
        const $checkedRadio = $('.tab_section:checked');
        if ($checkedRadio.length) {
            const sectionId = $checkedRadio.val();
            return sectionId;
        } else {
            console.warn('No tab is currently checked.');
            return null;
        }
    }
}
window.getCurrentTabSectionId = getCurrentTabSectionId;

function toggleTBLView(isRuning = false){
    $("#table_details").removeClass("hide");
    if(isRuning){
        $(".tbl-col").removeClass("active");
        const currentSectionId = getCurrentTabSectionId();
        $(`.tbl-col-active.tbl-col-typ-${currentSectionId}`).addClass("active");
        if($(`.tbl-col-active.tbl-col-typ-${currentSectionId}`).length == 0){
            $(".no-active-tbl-msg").removeClass("hide");
        } else {
            $(".no-active-tbl-msg").addClass("hide");
        }
    } else {
        $(".no-active-tbl-msg").addClass("hide");
        $(".tbl-col").removeClass("active");
        const currentSectionId = getCurrentTabSectionId();
        $(`.tbl-col-typ-${currentSectionId}`).addClass("active");        
        $("#all_tbl_view").prop("checked", true).trigger('click');
    }
    
}

function fetchPendingKitchenKots(){
    console.log("Start pendingKitchenKots function", IsDT)
    if (IsDT == 0) return;
    console.log("Run pendingKitchenKots function")
    PendingKitchenKotItems()
    .then(response => {
        console.log("PendingKitchenKotItems data fetched successfully:", response);
        if (!response.success) {  
            throw new Error("Failed to fetch PendingKitchenKotItems data: " + (response.error || "Unknown error"));
        }
    
        // Handle the POS data as needed
        const data = response.data;
        renderKitchenWrapper(data);
    })
    .catch(err => {
        console.error("Failed to fetch PendingKitchenKotItems data:", err);
    });
}
window.fetchPendingKitchenKots = fetchPendingKitchenKots;

function renderKitchenWrapper(resData) {
    const pendingKots = resData?.pending_kots || [];

    updateKitchenDisplay(pendingKots, false);

    $('.kitchen-tab-chip').off('click').on('click', function() {
        $('.kitchen-tab-chip').removeClass('active');
        $(this).addClass('active');
        if ($(this).find('#tst-count').length) {
            currentFilter = 'all';
        } else if ($(this).find('#wst-count').length) {
            currentFilter = 'wst';
        } else if ($(this).find('#bst-count').length) {
            currentFilter = 'bst';
        }
        $(".mark-dl-btn").text(`Mark Delivery`)
        $(".mark-delivery-btn").hide();
        updateKitchenDisplay(pendingKots);
    });
}

function updateKitchenDisplay(pendingKots, checkboxState = true) {

    //console.log("updateKitchenDisplay -> pendingKots : ", pendingKots)
    let totalCount = 0;
    let wstCount = 0;
    let bstCount = 0;

    (async function() {
        await getMenuItems();
    })(); 

    const tableContainer = $("#kitchen-table");
    const dataTable = tableContainer.DataTable();
    const currentSort = dataTable ? dataTable.order() : [[0, "asc"]]; 
    const activeTablesFiltter = [];
    let selectedTableFilter = $("#sel-table-dt").val() || 0;

    if (selectedTableFilter != 0) {
        const isFilterPresentInKots = pendingKots.some(kot => {
            return String(selectedTableFilter) == String(kot.table_id);
        });
        if(!isFilterPresentInKots) {
            $("#sel-table-dt").val(0);
            selectedTableFilter = 0;
        }
    }

    const tableRows = pendingKots.map(kot => {
        
        const itemDetails = getItemDetails(kot.item_id);
        const itemName = itemDetails?.item_name || `Item ${kot.item_id}`;
        const isNonVeg = itemDetails?.is_nonveg || 0;
        const estTime = itemDetails?.delivery_time || 0;
        const duration = calculateTimeMinute(kot.created_at);
        const durationText = calculateTimeSince(kot.created_at);
        
        const isBehindServiceTime = parseInt(duration) > parseInt(estTime);
        
        totalCount++;
        if (isBehindServiceTime) bstCount++;
        else wstCount++;
        
        let tableDisplay = '--';
        if(kot.item_id) {
            const tableDetails = fetchTableGlobalTables(kot.table_id);
            tableDisplay = tableDetails?.tab_label || '--';
            if (!activeTablesFiltter.some(item => item.id === kot.table_id)) {
                activeTablesFiltter.push({
                    id: kot.table_id,
                    tab_type: tableDetails.tab_type,
                    label: tableDetails.tab_label
                });
            }
        }

        if (currentFilter === 'wst' && isBehindServiceTime) return '';
        if (currentFilter === 'bst' && !isBehindServiceTime) return '';
        if(selectedTableFilter != 0 && selectedTableFilter != kot.table_id) return '';

        const NVImages = isNonVeg ? 
            `<img class="material-symbols-sharp pr-1" src="./assets/images/nonVeg.svg">` : 
            `<img class="material-symbols-sharp pr-1" src="./assets/images/veg.svg">`;

        
        const captainDisplay = kot.captain; 
        const bstItemClass = isBehindServiceTime ? 'bst-item' : '';        
        const kotCheckbox = document.querySelector(`#kot-${kot.kot_item_id}`);
        const isChecked = checkboxState && kotCheckbox ? kotCheckbox.checked : false;
        
        return `
            <tr data-kot-id="${kot.kot_item_id}" data-status="${isBehindServiceTime ? 'bst' : 'wst'}" class="kit-itm-row ${bstItemClass}">
                <td width="52%">
                    <div class="d-flex align-items-center">
                        ${NVImages}
                        ${itemName}
                        <span class="badge badge-kitchen ml-2">x${parseInt(kot.item_qty)}</span>
                    </div>
                </td>
                <td width="10%" class="primary_500 text-center">${tableDisplay}</td>
                <td width="10%" class="text-center">${captainDisplay}</td>
                <td width="10%" class="text-center">${estTime} Min</td>
                <td width="10%" class="text-center"><div class="duration" data-created-at="${kot.created_at}" data-est="${estTime}">${durationText}</div></td>
                <td width="8%" class="text-center">
                    <div class="form-group mb-0">
                        <svg class="checkbox-symbol">
                            <symbol id="check-${kot.kot_item_id}" viewBox="0 0 12 10">
                                <polyline points="1.5 6 4.5 9 10.5 1" stroke-linecap="round" stroke-linejoin="round" stroke-width="2"></polyline>
                            </symbol>
                        </svg>
                        <input class="checkbox-input chk-kitm" name="delivery_items[]" id="kot-${kot.kot_item_id}" type="checkbox" 
                                data-kot-id="${kot.kot_item_id}" ${isChecked ? 'checked' : ''}>
                        <label class="checkbox nh subtitle_2 justify-content-center p-1" for="kot-${kot.kot_item_id}">
                            <span class="border-primary">
                                <svg width="12px" height="10px">
                                <use xlink:href="#check-${kot.kot_item_id}"></use>
                            </svg>
                        </span>
                    </label>
                </div>
            </td>
        </tr>
        `;
    }).join('');   

    var selectHtml = ``;

    selectHtml = `<option value="0" data-tab-type="0" ${selectedTableFilter == 0 ? 'selected' : ''}>All Tables</option>`;
    
    $.each(activeTablesFiltter, function(index, table) {
        selectHtml += `<option value="${table.id}" data-tab-type="${table.tab_type}" ${selectedTableFilter == table.id ? 'selected' : ''}>${table.label}</option>`;
    });
    
    $('#tableDTFilter').html(`<select class="form-control sel_tab_sections" id="sel-table-dt" style="max-width:250px;">
        ${selectHtml}
        </select>`).show();

    $('#sel-table-dt').select2({
        templateSelection: optionFormat,
        templateResult: optionFormat
    });
    
    // Update counters
    $("#tst-count").text(totalCount);
    $("#wst-count").text(wstCount);
    $("#bst-count").text(bstCount);
    
    if ($.fn.DataTable.isDataTable(tableContainer)) {
        tableContainer.DataTable().destroy();
    }

    tableContainer.find("tbody").html(tableRows);

    let emptyMessage = `<img src="./assets/images/no-found-tst-items.png"/>`; 
    if(currentFilter == "bst"){
        emptyMessage = `<img src="./assets/images/no-found-bst-items.png"/>`;
    } else if(currentFilter == "wst"){
        emptyMessage = `<img src="./assets/images/no-found-wst-items.png"/>`;
    }

    const newDataTable = tableContainer.DataTable({
        searching: false,
        paging: false,
        lengthChange: false,
        ordering: true,
        info: false,
        autoWidth: false,
        responsive: false,
        tabIndex: true,
        dom: '<"float-left"B><"float-right"f>rt<"row"<"col-sm-4"l><"col-sm-4"i><"col-sm-4"p>>',
        order: currentSort,
        language: {
            emptyTable: `<div class="no-kitchen-data-message">${emptyMessage}</div>`
        },
        columnDefs: [
            {
                targets: [2, 3, 5],
                orderable: false,
            },
            { 
                type: 'sortStrNum',
                targets: 1 
            },
            { 
                type: 'sortStrNum',
                targets: 4 
            }
        ],
        initComplete: function() {
            // Add custom styling if needed
            /* if (this.api().data().length === 0) {
                $('.dataTables_empty').addClass('custom-empty-message');
            } */
        }
    });

    const scrollPosition = tableContainer.scrollTop();
    tableContainer.scrollTop(scrollPosition);
    
    $(".checkbox-input.chk-kitm").off('change').on('change', function() {
        const kotId = $(this).data('kot-id');
        const isComplete = this.checked;
        const MDCount = $(".checkbox-input.chk-kitm:checked").length;
        if(MDCount > 0){
            $(".sel-all-delivery-btn").hide();
            //$(".mark-delivery-btn").text(`Mark Delivery (${MDCount})`).show();
            $(".mark-dl-btn").text(`Mark Delivery (${MDCount})`)
            $(".mark-delivery-btn").show();
        } else {
            //$(".mark-delivery-btn").text(`Mark Delivery`).hide();
            $(".mark-dl-btn").text(`Mark Delivery`)
            $(".mark-delivery-btn").hide();
            $(".sel-all-delivery-btn").show();
        }
    });
    
    $('#sel-table-dt').off('change').on('change', function() {
        updateKitchenDisplay(pendingKots);
    });
    
    /* if(pendingKots.length <= 0){
        $(".sel-all-delivery-btn").hide();
    } else if(!checkboxState) {
        $(".sel-all-delivery-btn").show();
    } */

   /*  if(!checkboxState){
        //$(".mark-delivery-btn").text(`Mark Delivery`).hide();
        $(".mark-dl-btn").text(`Mark Delivery`)
        $(".mark-delivery-btn").hide();
        $(".sel-all-delivery-btn").show(); 
    } */
    $(".checkbox-input.chk-kitm").trigger('change');

    
    startDurationTimers();

    return newDataTable;
}

let durationIntervalId = null;

function startDurationTimers() {
    console.log("Starting duration timers");
    if (durationIntervalId) {
        clearInterval(durationIntervalId);
    }

    const updateAllDurations = () => {
        const durationElements = document.querySelectorAll('.duration');
        
        durationElements.forEach(element => {
            const createdAtString = element.dataset.createdAt;
            const estTime = element.dataset.est;

            if (!createdAtString) return; 

            
            const newDuration = calculateTimeMinute(createdAtString);
            const newDurationText = calculateTimeSince(createdAtString);

            element.textContent = `${newDurationText}`;
            
            const isBehind = parseInt(newDuration) > parseInt(estTime);
            element.closest('tr').classList.toggle('bst-item', isBehind);
        });
    };

    updateAllDurations();
    durationIntervalId = setInterval(updateAllDurations, 10000);
}

async function getMenuItems() {
    try {

        if(MenuItems.length != 0) return MenuItems;

        const cachedMenu = localStorage.getItem("menus") || [];
        
        let menuData = [];
        if (cachedMenu) {
        menuData = JSON.parse(cachedMenu);
        } else {
            console.error("Failed to retrieve menu data");
        }

        const itemsMap = {};
        
        menuData.forEach(category => {
        category.items.forEach(item => {
            itemsMap[item.id] = {
            ...item,
            sp_inst: JSON.parse(item.sp_inst || '[]'),
            item_tax: JSON.parse(item.item_tax || '[]'),
            pt_prices: item.pt_prices || {}
            };        
        });
        });

        MenuItems = itemsMap;
        return MenuItems;

    } catch (error) {
        console.error("Menu loading failed", error);
        MenuItems = [];
        return MenuItems;
    }
}


function getItemDetails(id) {
    return MenuItems[id];
}

function fetchTableGlobalTables(tableId) {
    return GlobTables.find(item => item.id === tableId);
}

function fetchDashReports(){
    //console.log("Fetch Dash Reports ::", ApiBasePath);
    if(config.appModeStatus == 0){
        $.ajax({
            url: ApiBasePath + "get_dsbd_right_pan_data",
            type: "POST",
            dataType: "json",
            success: function (response) {
                console.log("data: ", response);
                if (response.status == 1) {
                    
                    const invSummary = response.data?.stats || [];
                    $("#no_of_inv").html(invSummary.noi || 0);
                    $("#ttl_sales").html("₹"+invSummary.ts || 0);
                    $("#ttl_clct").html("₹"+invSummary.tc || 0);
                    $("#pnd_clct").html("₹"+invSummary.tpc || 0);

                    const rcptSummary = response.data?.rcpt ;
                    genrateTotalcollectionChart(rcptSummary);
                }
            },
            error: function () {},
        });
    } else {
        GetDashReports()
        .then(response => {
            console.log("Dash fetched Reports:", response);
            if (!response.success) {
            throw new Error("Failed to fetch Dash Reports: " + (response.message || "Unknown error"));
            }

            const invSummary = response.data.summary;
            $("#no_of_inv").html(invSummary.TotalInvoices);
            $("#ttl_sales").html("₹"+invSummary.TotalSalesAmount);
            $("#ttl_clct").html("₹"+invSummary.TotalCollectedAmount);
            $("#pnd_clct").html("₹"+invSummary.TotalPendingAmount);

            const rcptSummary = response.data.rcpt;
            genrateTotalcollectionChart(rcptSummary);
        })
        .catch(err => {
            console.error("Failed to Dash tables:", err);
        });
    }
}
window.fetchDashReports = fetchDashReports


function addKotItem(item_id) {
    if(editInvId == 0) {
        if (GlobalOrderType == 1) {
            $(".create_inv_btn").attr("disabled", true);
            $("#q_payment_rcpt").find('label').css("pointer-events", "none");
            $(".event").addClass("event_ptr");
        } else {
            $(".create_inv_btn").attr("disabled", false);
            $("#q_payment_rcpt").find('label').css("pointer-events", "unset");
            $(".event").removeClass("event_ptr");
        }
    } else {
        $(".create_inv_btn").attr("disabled", false);
        $("#q_payment_rcpt").find('label').css("pointer-events", "unset");
        $(".event").removeClass("event_ptr");
    }

    $("#o_d_amt").val(0);
    $("#rncv_id").val(0);

    $("#rncv_2").removeClass("btn_clr");
    $("#rncv_3").removeClass("btn_clr");

    if (editKotId == 0) {
        $("#rncv_3").addClass("hide");
        add_item(item_id);
        ShowAddKotScreen();
    } else {
        $("#rncv_3").removeClass("hide");
        update_item(item_id);
    }
}

function add_item(item_id) {
    $(".item_id" + item_id).addClass("select_item");

    if (GlobalOrderType == 1) {
        $(".kot_save_details").removeClass("hide");
    } else {
        $(".kot_save_details").addClass("hide");
    }

    const result = all_menu_item_array.find((o) => {
        return o.id === item_id;
    });

    var countRow = $("#new_kot_wise_details tr").length;
    var countRowcnt = item_count_on_box + countRow + 1;
    var itemHtml = "";
    var emptyvalue = "";
    var sp_inst = JSON.parse(result.sp_inst || "[]");
    var item_id = item_id;
    var item_name = result.item_name;
    var price = result.item_price;
    var delivery_time = result.delivery_time;
    var total = 1 * parseInt(price);
    var item_tax_data = result.item_tax;

    var html_data = "";
    html_data +=
        '<tr class="border_b itm' +
        countRowcnt +
        " " +
        (countRow == 0 || true ? "active" : "") +
        '">' +
        '<td class="item_line_tb" scope="row" width="60%">';
    html_data +=
        '<input type="hidden" value="' +
        item_id +
        '" class="items_names" name="item_id[]">';
    html_data +=
        '<input type="hidden" value="' +
        item_name +
        '" class="items_names_value" name="items_names_value[]">';
    html_data +=
        '<input type="hidden" value="' +
        price +
        '" class="item_price" name="price[]">';
    html_data +=
        '<input type="hidden" value="' +
        delivery_time +
        '" class="delivery_time" name="delivery_time[]">';
    html_data +=
        '<input type="hidden" class="item_instruction" name="item_instruction[]" id="item_instruction' +
        countRowcnt +
        '" >';
    html_data +=
        '<input type="hidden" class="kot_id" name="kot_id[]" id="kot_id' +
        countRowcnt +
        '" value="0" >';
    html_data +=
        '<input type="hidden" class="itm_rncv" name="rncv_arr[]" id="rncv_v' +
        countRowcnt +
        '" value="0" >';
    html_data +=
        '<input type="hidden" class="item_tax" name="item_tax_arr[]" id="item_tax' +
        countRowcnt +
        "\" value='" +
        item_tax_data +
        "' >";

    html_data +=
        '<div class="d-flex flex-column">' +
        '<div class="d-flex align-items-center justify-content-start">' +
        '<span class="material-icons-outlined primary_500 cp" onclick="delKotItem(' +
        countRowcnt +
        "," +
        item_id +
        ',0)">delete </span>' +
        '<span class="material-icons-outlined cp" onclick="add_sp_inst(\'' +
        item_name +
        "','" +
        countRowcnt +
        "'," +
        item_id +
        ",'" +
        emptyvalue +
        "')\" > edit_note </span></span>" +
        
        '<span role="button" style="cursor: pointer;" class="d-flex align-items-center justify-content-start"><span class="body_2 text_30_char neutral_600" data-toggle="tooltip" data-placement="bottom" title="' + item_name + '">' +
        item_name +
        "</span>" +
        "</div>" +
        '<p class="captain_lg primary_500 mt-0 pl-5 spitm' +
        countRowcnt +
        '"></p>' +
        "</div>" +
        "</td>" +
        '<td class="item_line_tb body_2 neutral_600  text-center align-middle" width="25%" >' +
        '<div class="d-flex align-items-center justify-content-center">' +
        '<button id="minus" onclick="minus_qty(' +
        countRowcnt +
        ')"><span class="material-icons-round icon_font_16 neutral_500" >remove </span></button>' +
        '<input type="text"  size="3" class=" item_' +
        item_id +
        " input-value line_height_22 items_qtys qty" +
        countRowcnt +
        ' text-center" value="1" name="qty_add_item[]" onchange="change_qty(\'' +
        countRowcnt +
        "');\">" +
        '<button id="plus" onclick="plus_qty(' +
        countRowcnt +
        ')"><span class="material-icons-round icon_font_16 neutral_500">add </span></button></div>' +
        '<span class="hide" id="price_amount' +
        countRowcnt +
        '">' +
        price +
        "</span>" +
        "</td>" +
        '<td class="item_line_tb " width="15%" style="text-align:right;"><p name="totalamount[]" class="captain_lg neutral_500 mb-0 unitprice' +
        countRowcnt +
        '" id="totalamount' +
        countRowcnt +
        '" data-row="' +
        countRowcnt +
        '">' +
        parseFloat(price).toFixed(2) +
        '</p><p name="totalamount[]" class="total_price  Subtitle_2 neutral_700 mb-0 subtotalprice' +
        countRowcnt +
        '" data-row="' +
        countRowcnt +
        '"  id="totalamount' +
        countRowcnt +
        '" data-row="' +
        countRowcnt +
        '" >' +
        parseFloat(total).toFixed(2) +
        "</p></td>" +
        "</tr>";

    $(".kot_body_active tr.active").removeClass("active");
    $("#new_kot_wise_details").prepend(html_data);

    //calculation all item
    let isEditInv = false;
    if(editInvId != 0){
        isEditInv = true
    }
    cal_item(isEditInv);
    if(editInvId == 0){
        $("#main_table_header").removeClass("hide");
    } else {
        $("#main_table_header").addClass("hide");
    }
}

function update_item(item_id) {
    console.log("Update Item ID:", item_id);
    $(".item_id" + item_id).addClass("select_item");

    const result = all_menu_item_array.find((o) => {
        return o.id === item_id;
    });

    var countRow = $("#kot_table_body" + editKotIndex + " tr").length;
    var countRowcnt = countRow + 1;
    var itemHtml = "";
    var emptyvalue = "";
    var sp_inst = JSON.parse(result.sp_inst);
    var item_id = item_id;
    var item_name = result.item_name;
    var price = result.item_price;
    var delivery_time = result.delivery_time;
    var total = 1 * parseInt(price);
    var item_tax_data = result.item_tax;

    var html_data = "";
    html_data +=
        '<tr class="border_b itm' +
        countRowcnt +
        " " +
        (countRowcnt == 1 || true ? "active" : "") +
        '">' +
        '<td class="item_line_tb" scope="row">';
    html_data +=
        '<input type="hidden" value="0" class="edit_kot_id" name="edit_kot_id[]">';
    html_data +=
        '<input type="hidden" value="' +
        item_id +
        '" class="edit_items_names" name="item_id[]">';
    html_data +=
        '<input type="hidden" value="' +
        item_name +
        '" class="edit_items_names_value" name="items_names_value[]">';
    html_data +=
        '<input type="hidden" value="' +
        price +
        '" class="edit_item_price" name="price[]">';
    html_data +=
        '<input type="hidden" value="' +
        delivery_time +
        '" class="edit_delivery_time" name="delivery_time[]">';
    html_data +=
        '<input type="hidden" class="edit_item_instruction" name="edit_item_instruction[]" id="item_instruction' +
        countRowcnt +
        '" value="">';
    html_data +=
        '<input type="hidden" class="edit_itm_rncv" name="rncv_arr[]" id="rncv_v' +
        countRowcnt +
        '" value="0" >';
    html_data +=
        '<input type="hidden" class="itm_tax" name="item_tax_arr[]" id="item_tax' +
        countRowcnt +
        "\" value='" +
        item_tax_data +
        "' >";

    html_data +=
        '<div class="d-flex flex-column">' +
        '<div class="d-flex align-items-center justify-content-start">' +
        '<span class="material-icons-outlined primary_500" onclick="delKotItem(' +
        countRowcnt +
        "," +
        item_id +
        ',0)">delete </span>' +
        '<span class="material-icons-outlined cp" onclick="add_sp_inst(\'' +
        item_name +
        "','" +
        countRowcnt +
        "'," +
        item_id +
        ",'" +
        emptyvalue +
        "')\" > edit_note </span></span>" +
        '<span role="button" style="cursor: pointer;" class="d-flex align-items-center justify-content-start"><span class="body_2 neutral_600 text_30_char" data-toggle="tooltip" data-placement="bottom" title="' + item_name + '">' +
        item_name +
        "</span>" +
        "</div>" +
        '<p class="captain_lg primary_500 mt-0 pl-5 spitm' +
        countRowcnt +
        '"></p>' +
        "</div>" +
        "</td>" +
        '<td class="item_line_tb body_2 neutral_600 d-flex justify-content-center text-center" >' +
        '<div class="d-flex align-items-center">' +
        '<button id="minus" onclick="minus_qty(' +
        countRowcnt +
        ')"><span class="material-icons-round icon_font_16 neutral_500" >remove </span></button>' +
        '<input type="text" size="3" class=" item_' +
        item_id +
        " input-value edit_items_qtys  line_height_22 qty" +
        countRowcnt +
        ' text-center" value="1" name="qty_add_item[]" onchange="change_qty(\'' +
        countRowcnt +
        "');\">" +
        '<button id="plus" onclick="plus_qty(' +
        countRowcnt +
        ')"><span class="material-icons-round icon_font_16 neutral_500">add </span></button></div>' +
        '<span  class="hide nprice"  id="price_amount' +
        countRowcnt +
        '">' +
        price +
        "</span>" +
        "</td>" +
        '<td class="item_line_tb" style="text-align: right;" width="10%" ><p name="totalamount[]" class="captain_lg neutral_500  mb-0 unitprice' +
        countRowcnt +
        '" id="totalamount' +
        countRowcnt +
        '" data-row="' +
        countRowcnt +
        '">' +
        parseFloat(price).toFixed(2) +
        '</p><p name="totalamount[]" class="total_price Subtitle_2 neutral_700  mb-0 subtotalprice' +
        countRowcnt +
        '" id="totalamount' +
        countRowcnt +
        '" data-row="' +
        countRowcnt +
        '">' +
        parseFloat(total).toFixed(2) +
        "</p> </td>" +
        "</tr>";

    $(".kot_body_active tr.active").removeClass("active");
    $("#kot_table_body" + editKotIndex).prepend(html_data);
    //calculation all item
    cal_item();
    $("#kot_table_footer" + editKotIndex).removeClass("hide");
}

/* Delete Saved KOT ITEM */
function delSavedKotItem(count, item_id, old_kot_id) {

    var check_cls = $('.item_name' + count).hasClass("line_t");

    if (check_cls) {
        $('.item_name' + count).removeClass('kot_tr_none').removeClass('line_t');
        $('.unitprice' + count).removeClass('kot_tr_none').removeClass('line_t');
        $('.subtotalprice' + count).removeClass('kot_tr_none').removeClass('line_t');
        $('.sp_int' + count).removeClass('kot_tr_none');
        $('.minus' + count).removeClass('kot_tr_none');
        $('.plus' + count).removeClass('kot_tr_none');
        $('.qty' + count).val(1);
        let main_price = $('.subtotalprice' + count).html();
        $('#price_amount' + count).html(main_price);
        $('.edit_item_price' + count).val(main_price);
        cal_item();
    } else {
        $('.item_name' + count).addClass('kot_tr_none').addClass('line_t');
        $('.unitprice' + count).addClass('kot_tr_none').addClass('line_t');
        $('.subtotalprice' + count).addClass('kot_tr_none').addClass('line_t');
        $('.sp_int' + count).addClass('kot_tr_none');
        $('.minus' + count).addClass('kot_tr_none');
        $('.plus' + count).addClass('kot_tr_none');
        $('.qty' + count).val(0);
        let main_price = $('#price_amount' + count).html();
        $('#price_amount' + count).html('00');
        $('.subtotalprice' + count).html(0);
        $('.edit_item_price' + count).val(0);
        cal_item();
        $('.subtotalprice' + count).html(main_price);
    }
}
window.delSavedKotItem = delSavedKotItem;

function delKotItem(count,item_id,old_kot_id){

    var selItem = count;
    $('.itm' + selItem).remove();
    var itemId = item_id;
    var kot_id = old_kot_id

    if(kot_id > 0){
        delete_kot_id.push(kot_id);
    }

    $('.item_id'+itemId).removeClass('select_item');    
    var final_total = 0;
    $('.total_price').each(function(){
        final_total += parseFloat($(this).text());
    });
    calculation_total(final_total);
}
window.delKotItem = delKotItem;


function minus_qty(val) {
    var selVal = val;
    var qtyVal = $(".qty" + selVal).val();
    if (qtyVal == "1") {
    } else {
        qtyVal = parseInt(qtyVal) - parseInt(1);
        var priceVal = $("#price_amount" + selVal).text();
        var total_amt = qtyVal * priceVal;

        $(".subtotalprice" + selVal).html(parseFloat(total_amt).toFixed(2));
        var final_total = 0;
        $(".total_price").each(function () {
            var val = $(this).text();
            final_total += parseFloat(val);
        });

        $("#t_ttl_amt").html(final_total.toFixed(2));
        $("#t_ttl_amt2").html(final_total.toFixed(2));

        $(".qty" + selVal).val(qtyVal);

        calculation_total(final_total);
    }
}
window.minus_qty = minus_qty;

// qnty plus
function plus_qty(val) {
    var selVal = val;
    var qtyVal = $(".qty" + selVal).val();
    qtyVal = parseInt(qtyVal) + parseInt(1);
    $(".qty" + selVal).val(qtyVal);

    var priceVal = $("#price_amount" + selVal).text();
    var total_amt = qtyVal * priceVal;
    $(".subtotalprice" + selVal).html(parseFloat(total_amt).toFixed(2));
    var final_total = 0;

    $(".total_price").each(function () {
        var val = $(this).text();
        final_total += parseFloat(val);
    });

    $("#t_ttl_amt").html(final_total.toFixed(2));
    $("#t_ttl_amt2").html(final_total.toFixed(2));

    calculation_total(final_total);
}
window.plus_qty = plus_qty;

function cal_item(isEditInv = false) {
    var final_total = 0;
    $(".total_price").each(function () {
        var val = $(this).text();
        final_total += parseFloat(val);
    });

    $("#total_inv_amount").text(final_total.toFixed(2));
    calculation_total(final_total, isEditInv);
}

function calculation_total(total_price, isEditInv = false) {

    console.log("Start Calculate", total_price)
    $('#total_inv_amount').text(parseFloat(total_price).toFixed(2));

    var total_inv_disc_pct = $('#total_inv_pct').val();
    if (total_inv_disc_pct > 0) {
        calculate_discount(0, total_inv_disc_pct, total_price);
    }
    var inv_disc_amt = parseFloat($('#total_inv_disc').text());

    var inv_disc_pct = 0
    if (inv_disc_amt > 0) {
        inv_disc_pct = (inv_disc_amt * 100 / total_price)
    }

    //new tax calculation on the itemwise
    var total_tax = 0;
    var total_amount_bf_tax = 0;
    var tax_groups_arr = {};

    var invoicing = localStorage.getItem('def_invoice_type') ?? 1;
    if ($("#inv_tmpl_id").val() != 0) {
        if ($('option:selected', $("#inv_tmpl_id")).attr('data-invoicing') != undefined) {
            invoicing = $('option:selected', $("#inv_tmpl_id")).attr('data-invoicing');
        }
    }

    $('.total_price').each(function(key) {
        var index = $(this).attr("data-row");

        if (parseFloat($("#price_amount" + (index)).html()) != 0) {

            const tax_json = $("#item_tax" + (index)).val();
            let item_price = $(this).text();

            let item_rate = item_price;
            if (inv_disc_amt > 0) {
                const item_disc_amt = (item_price * inv_disc_pct) / 100;
                item_rate = parseFloat(item_price) - parseFloat(item_disc_amt);
            }
            //console.log(tax_json,'=========');
            if (tax_json && invoicing != 0) {
                const tax_arr = JSON.parse(tax_json);
                let item_tax = 0;
                $.each(tax_arr, function(key, tax) {
                    if (invoicing == 1) {
                        item_tax = (item_rate * tax.tax_rate) / 100;
                    } else {
                        if (tax.tax == "SGST" || tax.tax == "CGST") {
                            item_tax = ((item_rate * (tax.tax_rate * 2)) / (parseFloat(100) +
                                parseFloat(tax.tax_rate) + parseFloat(tax.tax_rate))) / 2;
                        } else {
                            item_tax = (item_rate * tax.tax_rate) / (parseFloat(100) + parseFloat(
                                tax.tax_rate));
                        }
                    }
                    total_tax += item_tax;
                    if (tax_groups_arr[tax.tax]) {
                        if (tax_groups_arr[tax.tax][tax.tax_rate]) {
                            tax_groups_arr[tax.tax][tax.tax_rate] = parseFloat(tax_groups_arr[tax
                                .tax][tax.tax_rate] + item_tax);
                        } else {
                            tax_groups_arr[tax.tax][tax.tax_rate] = parseFloat(item_tax);
                        }
                    } else {
                        tax_groups_arr[tax.tax] = {};
                        tax_groups_arr[tax.tax][tax.tax_rate] = parseFloat(item_tax);
                    }
                });

            }

            total_amount_bf_tax += parseFloat(item_rate);
        }

    });
    let $tax_html = '';
    $.each(tax_groups_arr, function(tax_class, taxg) {
        $.each(taxg, function(pct, tax_amt) {
            if (parseFloat(tax_amt) > 0) {
                $tax_html += '<div class="row m-0">' +
                    '<div class="col-6 border_b my-2"><p class="body_2_b d-inline-block neutral_700">' + tax_class + '(<span id="take_sgst">' + parseFloat(pct).toFixed(2) + '</span>%)</p></div>' +
                    '<div class="col-6 border_b my-2 text-right "><p class="body_2 d-inline-block  neutral_700">' + parseFloat(tax_amt).toFixed(2) + '</p></div>' +
                    '</div>';
            }
        });
    });

    if (invoicing == 2) {
        total_amount_bf_tax -= total_tax;
    }

    $('#taxes_display .modal-body').html($tax_html);
    $('#total_b_tax').text(total_amount_bf_tax.toFixed(2));
    $('#take_sgst_val').text(total_tax.toFixed(2));

    const total_amount_with_tax = total_amount_bf_tax + total_tax;

    $('.grand_total').html(Math.round(total_amount_with_tax).toFixed(2));
    $('#receipt_total_amt').html(Math.round(total_amount_with_tax).toFixed(2));
    if ($("#q_payment_rcpt").find("input.rcpt_rdo:checked").length > 0 && !isEditInv) {
        $("#q_payment_rcpt").find("input.rcpt_rdo:checked").trigger('click');
        $("#q_payment_rcpt").find("input.rcpt_rdo:checked").trigger('click');
    }
    $("#grand_total").val(Math.round(total_amount_with_tax).toFixed(2));
    return true;
}

function calculate_discount(isFixed, promo_amt_val, total) {
    if (isFixed) {
        // Fixed / Flat Discount
        $("#total_inv_pct").val(0);
        promo_amt_val = parseFloat(promo_amt_val).toFixed(2);
        $("#total_inv_disc").html(promo_amt_val);
        DiscType = 1;
    } else {
        // Percentage Discount
        $("#total_inv_pct").val(promo_amt_val);
        const total_disc = total * (promo_amt_val / 100);
        promo_amt_val = parseFloat(total_disc).toFixed(2);
        $("#total_inv_disc").html(promo_amt_val);
        DiscType = 2;
    }
}

function changeSection(sectionId, is_refresh = true) {  
    $(".tbl-col").removeClass('active');
    $(".tbl-col-typ-" + sectionId).addClass('active');
    const isRuning = $("input[name='tbl_view']:checked").val() == 1 ? false : true; 
    toggleTBLView(isRuning);
}

$(document).off("click", ".resto-tbl-card").on("click", ".resto-tbl-card", function (event) {
    event.preventDefault();

    console.log("Click resto-tbl-card");
    $("#inv_ncv").val(0);

    selectedTableId = $(this).data("tbl-id");
    selectedSectionId = $(this).data("section-id");

    const tblStatus = $(this).data("tbl-status");
    GlobalTabType = $(this).data("tab-type");
    GlobalOrderType = $(this).data("order-type");
    const tabLabel = $(this).data("tbl-label");
    let ptId = 0;
 
    if(localStorage.getItem('sections')){
        const sections = JSON.parse(localStorage.getItem('sections'));
        const section = sections.find((o) => {
            //console.log("o:", o.id, sectionId, o);
            return o.id == selectedSectionId;
        });
        ptId = section.id;
    }
    const currentPtid = $("#price_template_id").val();
    if(currentPtid != ptId || !$("#all_category_items").hasClass('loaded')){
        get_df_menu(ptId, true);
    }

    if(GlobalOrderType == 1) {
        if(GlobalTabType == 1) { // NONE OF USED
            $(".dine-in-btn").removeClass("hide");
        } else {
            $(".dine-in-btn").addClass("hide");
        }
        $("#running_order_body, .table_row").removeClass("hide");
        $("#empty_image").addClass("hide");
    } else {
        $(".dine-in-btn").addClass("hide");
        $("#empty_image").removeClass("hide");
    }

    if (tblStatus == 1 || tblStatus == 2 || tblStatus == 3) {
        //console.log(tabType);
        if (GlobalTabType == 1) {
            $(".room_dine_name").html("Table No:");
            $(".vw-tt-dr .roomIcon").addClass("hide");
            $(".vw-tt-dr .dineInIcon").removeClass("hide");
        }else if (GlobalTabType == 3) {
            $(".room_dine_name").html("Room No:");
            $(".vw-tt-dr .dineInIcon").addClass("hide");
            $(".vw-tt-dr .roomIcon").removeClass("hide");
        }
        var html_data = "";

        // Loop through GlobTables and construct HTML options
        GlobTables.forEach(tableData => {
            const { id: tblId, section_id, tab_label, tab_status } = tableData;

            // Check if the table should be selected and if it matches the conditions
            const isSelected = tblId == selectedTableId ? "selected" : "";
            const isValidSection = selectedSectionId == section_id && tab_status != 4 && tab_status != 5;

            // If the table is in the selected section and status is valid, create an option
            if (isValidSection) {
                html_data += `<option value="${tblId}" ${isSelected}>${tab_label}</option>`;
            }
        });

        $("#room_dine_select").html(html_data);
        if(tblStatus == 3 || tblStatus == 2) {
            $(".table_select ").addClass('disabled');
            $("#room_dine_select").prop('disabled', true);
        } else {
            $(".table_select ").removeClass('disabled');
            $("#room_dine_select").prop('disabled', false);
        }
        reset_new_kot_details();
    }

    $(".kot_box_content").removeClass(function() {
        return "tabType1 tabType2 tabType3 tabType4";
    });
        
    $(".grand_total").html("0.00");
    $("#grand_total").val("0.00");
    if (tblStatus == 1) {

         if (GlobalOrderType == 1) {
            $(".vw-tt-dr").removeClass("hide");
            $(".vw-tt-sk").addClass("hide");
        } else {
            $(".vw-tt-dr").addClass("hide");
            $(".vw-tt-sk").removeClass("hide");
        }

        //add_kot_header();
        GlobalRunningOrderId = 0;
        $(".create_inv_btn").attr("disabled", true);
        $(".event").addClass("event_ptr");

        $("#order_timer_id").html("0");
        //$("#posOrderModal").modal("show");
        /* $(".left-pos-container").hide();
        $(".sales-inv-container").hide();
        $(".pos-order-container").show(); */
        ShowPOSOrderScreen();
        $(".kot_box_content").addClass("tabType"+GlobalTabType);
    } else if (tblStatus == 2 || tblStatus == 3) {

        // show hide dine in and takeaway
        $(".vw-tt-dr").removeClass("hide");
        $(".vw-tt-sk").addClass("hide");
        $(".create_inv_btn").attr("disabled", false);
        $(".event").removeClass("event_ptr");

        getKotDetails(selectedTableId);
    }
    addCustOrderToTableOrder();

    //receipt button hide show
    $(".after_order").addClass("hide");
    $(".before_order").removeClass("hide");
    $(".dine-in-btn").addClass("hide");

    $(".edit_inv_title").addClass("hide");
    /* $(".edit_inv_title .edit_inv_id").html(""); */
    $(".tab-bar").removeClass("disabled");
    display_all_rcpt_channel();
});

function renderOnlineEditInvoiceModal(inv_id) {
    reset_new_kot_details();
    console.log(" Run renderOnlineEditInvoiceModal")
    editInvId = inv_id;

    $(".inv_print_btn").attr("data-id", editInvId); 

    $(".after_order").addClass("hide");
    $(".before_order").removeClass("hide");
    display_all_rcpt_channel();
    $("#rcpt_ch_body").html("");
    $(".table_select").addClass("hide");

    $("#new_kot_wise_details").html("");

    var url = ApiBasePath + "get_invoice";
    $.ajax({
        url: url,
        type: "POST",
        data: {
            inv_id: inv_id,
        },
        dataType: "json",
        before: function (data) {},
        success: function (data) {
            var item_data = data.data;
            var inv_details = data.data.inv_details;

            $("#invoiceDetailsModal").modal("hide");
            //open Edit invoice modal
            //$("#posOrderModal").modal("show");
            /* $(".left-pos-container").hide();
            $(".sales-inv-container").hide();
            $(".pos-order-container").show(); */
            ShowPOSOrderScreen();
            var cust_name = inv_details.cust_name;
            if (cust_name == null) {
                cust_name = "";
            }
            var cust_mobile = inv_details.cust_mobile;

            if (
                cust_mobile == null ||
                cust_mobile == "xxxxxxxxxx" ||
                cust_mobile == "xxxxx-xxxxx" ||
                cust_mobile == "-"
            ) {
                cust_mobile = "";
            }

            let ptId = 0;
            const currentPtid = $("#price_template_id").val();
            if(currentPtid != ptId || !$("#all_category_items").hasClass('loaded')){
                get_df_menu(ptId, true);
            }
            
            $("#customer_name").val(cust_name);
            $("#customer_mobile").val(cust_mobile);
            //console.log("ORDER TYPE:" + inv_details.order_type);
            if (parseInt(inv_details.order_type) == 4) {
                $("#customer_address").val(inv_details.cust_add);
                $("#cust_add_fields").show();
            } else {
                $("#customer_address").val("");
                $("#cust_add_fields").hide();
            }
            $("#total_person").val(inv_details.no_of_ppl);
            $("#customer_gst").val(inv_details.cust_gst_no);

            var items = item_data.kot;

            if (inv_details.disc_type == 2) {
                $("#total_inv_pct").val(inv_details.discount_percentage);
            } else {
                $("#total_inv_pct").val(0);
            }
            $("#total_inv_disc").html(inv_details.inv_disc);

            $("#promo_amt_val").val(inv_details.discount_percentage);

            console.log("inv_details.disc_code_id: ", inv_details.disc_code_id, inv_details.disc_type)
            if (inv_details.disc_code_id == 0) {
                if (inv_details.disc_type == 1) {
                    $("#cust_disc_id").prop("checked", true);
                    $("#cust_disc_1").prop("checked", true);
                }
                if (inv_details.disc_type == 2) {
                    $("#cust_disc_id").prop("checked", true);
                    $("#cust_disc_2").prop("checked", true);
                }
            } else {
                $("#cust_disc_id").prop("checked", false);
                $("#cust_disc_1").prop("checked", false);
                $("#cust_disc_2").prop("checked", false);
            }
            DiscType = inv_details.disc_type;
            DiscCodeId = inv_details.disc_code_id;
            //$('#tip').val(inv_details.tip);

            $(".new-inv").addClass("hide");
            $(".edit-inv").removeClass("hide");
            $("#cust_invoice_no").html(inv_details.inv_no);
            $("#date_val").html(date_formate_invoice(inv_details.inv_date));
            $("#time_val").html(get_current_time(inv_details.inv_date));
            $("#rcpt_cust_name").text(inv_details.cust_name);
            $("#receipt_total_amt").html(parseFloat(inv_details.inv_amt).toFixed(2));
            $("#total_inv_amount").html(parseFloat(inv_details.inv_amt).toFixed(2));
            $("#inv_tmpl_id").val(inv_details.inv_tmpl_id);
            $("#inv_ncv").val(inv_details.inv_ncv);
            $(".edit_inv_title").removeClass("hide");
            $("#edit_inv_no").html("#"+inv_details.inv_no);
            let tab_label_html = inv_details.tab_label;
            if (inv_details.order_type == 1) {
                tab_label_html =
                    '<div class="dine_in_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                    '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                    '<path d="M18.9996 4.93426V11.2989C18.8984 11.6466 18.7399 11.9591 18.3878 12.1088C18.2029 12.188 17.9961 12.2276 17.798 12.2408C17.4547 12.2628 17.1113 12.2452 16.7592 12.2452V15.2427C17.1113 15.2427 17.4547 15.2383 17.798 15.2427C18.0489 15.2471 18.1941 15.3527 18.2293 15.542C18.2734 15.7488 18.1589 15.9293 17.9476 15.9733C17.8728 15.9865 17.798 15.9953 17.7232 15.9953C16.8208 15.9953 15.9185 15.9953 15.0162 15.9953C14.6817 15.9953 14.5056 15.8677 14.5012 15.6256C14.4968 15.3791 14.6817 15.2427 15.025 15.2427C15.3419 15.2427 15.6544 15.2427 15.989 15.2427V12.2452H15.8041C15.2495 12.2452 14.6905 12.254 14.1359 12.2452C13.238 12.2276 12.7142 11.2989 13.172 10.5374C13.3964 10.1677 13.7442 9.99603 14.1755 9.99603C14.959 9.99603 15.7469 9.99603 16.5303 9.99603H16.7504V9.78915C16.7504 8.26182 16.7504 6.73008 16.7504 5.20275C16.7504 4.65696 17.0233 4.23881 17.4811 4.07155C18.0929 3.84707 18.7443 4.16839 18.9424 4.789C18.96 4.84182 18.982 4.88584 18.9996 4.93426Z" fill="#2A9007"/>' +
                    '<path d="M15.2454 8.80316C15.241 9.08926 15.1266 9.23892 14.8405 9.24772C14.4355 9.25652 14.0966 9.41938 13.7621 9.61745C12.8774 10.1412 11.9927 10.1368 11.1036 9.61745C10.8835 9.4898 10.6502 9.38417 10.3949 9.25212V15.2382C10.4521 15.2426 10.5138 15.247 10.5754 15.247C10.9935 15.247 11.4073 15.2426 11.821 15.2514C12.1511 15.2558 12.3404 15.5287 12.2084 15.7884C12.1203 15.9645 11.9575 16.0041 11.7814 16.0041H10.5666C9.80071 16.0041 9.03044 16.0041 8.26458 16.0041C7.93446 16.0041 7.754 15.8676 7.754 15.6256C7.754 15.3835 7.93446 15.247 8.26458 15.247C8.70913 15.247 9.15369 15.247 9.61145 15.247V9.26532C9.44859 9.33575 9.30334 9.39737 9.16249 9.45899C8.80597 9.61745 8.46705 9.83312 8.09732 9.92996C7.4855 10.0884 6.87369 10.0004 6.3235 9.66587C5.95377 9.44139 5.58404 9.24772 5.13508 9.23892C4.87539 9.23451 4.76095 9.08486 4.75655 8.82517C4.75215 8.46865 4.74774 8.11212 4.75655 7.75119C4.78736 6.85768 5.40798 6.24587 6.31469 6.24147C8.77075 6.23266 11.2224 6.23266 13.6785 6.24147C14.616 6.24587 15.2366 6.87969 15.2454 7.81282C15.2498 8.14733 15.2498 8.47305 15.2454 8.80316Z" fill="#2A9007"/>' +
                    '<path d="M6.5435 12.0209C6.32342 12.1881 6.07253 12.2497 5.79964 12.2453C5.20983 12.2453 4.61562 12.2453 4.01261 12.2453V15.234C4.06983 15.2384 4.13145 15.2428 4.19307 15.2428C4.48798 15.2428 4.77848 15.2384 5.07338 15.2472C5.32867 15.2516 5.49593 15.41 5.49593 15.6213C5.49593 15.837 5.32867 15.9954 5.07338 15.9954C4.10504 15.9999 3.14111 15.9999 2.17277 15.9954C1.91308 15.9954 1.75022 15.837 1.75462 15.6213C1.75462 15.4056 1.91748 15.2516 2.17717 15.2472C2.52929 15.2384 2.87701 15.2472 3.23794 15.2472V12.2497C2.88141 12.2497 2.52489 12.2497 2.17277 12.2497C1.78543 12.2497 1.46412 12.1089 1.23084 11.7964C1.07678 11.5939 1.00196 11.3606 1.00196 11.1097C1.00196 9.12464 0.997555 7.13955 1.00196 5.15005C1.00196 4.49862 1.50813 3.99685 2.12875 4.00125C2.75817 4.01005 3.24234 4.50303 3.24674 5.16326C3.25114 6.69939 3.24674 8.23553 3.24674 9.76727V10.0006H4.09624C4.68605 10.0006 5.28025 9.99615 5.87006 10.005C6.37624 10.0138 6.79438 10.3219 6.93523 10.7752C7.08929 11.2374 6.93964 11.7216 6.5435 12.0209Z" fill="#2A9007"/>' +
                    "</svg>" + inv_details.tab_label + "</div>";
            } else if (inv_details.order_type == 2) {
                tab_label_html =
                    '<div class="takeaway_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                    '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                    '<path d="M16.295 9.89027C16.295 9.36498 16.2709 8.8397 16.2179 8.32405C16.0685 6.85903 15.6396 5.47594 14.965 4.16996C14.7963 3.84708 14.5264 3.68323 14.165 3.68323C11.2783 3.68323 8.39166 3.68323 5.50983 3.68323C5.13875 3.68323 4.86888 3.8519 4.69539 4.1796C3.82795 5.85666 3.35086 7.64455 3.34122 9.53847C3.32676 12.0974 3.3364 14.6612 3.3364 17.2202C3.3364 17.3165 3.34122 17.4129 3.36531 17.5045C3.49061 18.025 3.90506 18.3334 4.48335 18.3334C6.26161 18.3334 8.03987 18.3334 9.82295 18.3334C11.5771 18.3334 13.3361 18.3334 15.0903 18.3334C15.2204 18.3334 15.3553 18.3334 15.4854 18.2997C16.0011 18.1792 16.3095 17.7551 16.3095 17.1768C16.2999 14.748 16.3047 12.3191 16.295 9.89027ZM7.66398 6.96988C7.66398 6.70964 7.77 6.6229 8.04951 6.6229C8.3242 6.6229 8.42058 6.71446 8.4254 6.96506C8.43022 7.20119 8.4254 7.43251 8.4254 7.66865C8.4254 7.91442 8.4254 8.1602 8.4254 8.40598C8.4254 8.60356 8.36757 8.65657 8.16517 8.66139C7.66398 8.67103 7.66398 8.67103 7.66398 8.1602C7.66398 7.76503 7.66398 7.36986 7.66398 6.96988ZM9.46151 8.74813C9.43742 9.20113 9.22055 9.57703 8.82539 9.82762C8.66636 9.924 8.60853 10.0493 8.60853 10.2276C8.61334 11.7456 8.61334 13.2637 8.60853 14.7817C8.60853 15.119 8.41576 15.3552 8.11216 15.3889C7.77 15.4274 7.48567 15.172 7.48085 14.8106C7.47603 14.0395 7.48085 13.2685 7.48085 12.4974C7.48085 11.7312 7.48085 10.9698 7.48085 10.2035C7.48085 10.0445 7.42784 9.93364 7.28808 9.8469C6.84954 9.57221 6.6375 9.15776 6.61823 8.65175C6.59895 8.09273 6.60859 7.53371 6.61341 6.96988C6.61341 6.71928 6.72425 6.6229 6.9893 6.6229C7.25917 6.6229 7.37001 6.71928 7.37483 6.96506C7.37965 7.44697 7.37483 7.92888 7.37483 8.41079C7.37483 8.74813 7.50976 8.87825 7.8471 8.87825C7.98686 8.87825 8.12179 8.87825 8.26155 8.87825C8.56515 8.87343 8.70491 8.7385 8.70491 8.43971C8.70491 7.96744 8.70491 7.49998 8.70491 7.03252C8.70491 6.68073 8.9796 6.4976 9.29284 6.66145C9.37477 6.70482 9.45669 6.83976 9.46151 6.93132C9.47597 7.53371 9.49043 8.14092 9.46151 8.74813ZM12.3144 9.72642C12.2325 9.7987 12.1843 9.95774 12.1843 10.0734C12.1747 11.6203 12.1795 13.1673 12.1795 14.719C12.1795 14.801 12.1843 14.8877 12.165 14.9696C12.1072 15.2154 11.8711 15.3937 11.6253 15.3889C11.3747 15.3889 11.1482 15.2058 11.0904 14.96C11.0711 14.8781 11.0711 14.7913 11.0711 14.7094C11.0711 13.9383 11.0711 13.1673 11.0711 12.3962C11.0711 11.6203 11.0663 10.8396 11.0759 10.0638C11.0759 9.89027 11.0181 9.77461 10.8832 9.66377C10.2181 9.12403 10.0398 7.99153 10.4928 7.25902C10.7868 6.78193 11.3072 6.55061 11.8711 6.63735C12.3964 6.71928 12.8445 7.14818 12.9602 7.7313C13.1096 8.512 12.9457 9.19149 12.3144 9.72642Z" fill="#E5A80A"/>' +
                    '<path d="M14.7046 2.81572C14.6949 3.10004 14.5311 3.27353 14.2468 3.29763C14.1986 3.30245 14.1504 3.29763 14.1022 3.29763C11.2541 3.29763 8.40118 3.29763 5.55309 3.29763C5.49526 3.29763 5.43261 3.29763 5.37478 3.28799C5.12419 3.25425 4.96516 3.08077 4.95552 2.82535C4.9507 2.60849 4.9507 2.39163 4.95552 2.17477C4.96034 1.85189 5.13383 1.67359 5.45671 1.66877C5.9338 1.66395 6.40607 1.66877 6.88316 1.66877H9.8421C11.2637 1.66877 12.6806 1.66877 14.0974 1.66877C14.5648 1.66877 14.7094 1.81334 14.7094 2.28561C14.7094 2.46874 14.7094 2.64223 14.7046 2.81572Z" fill="#E5A80A"/>' +
                    "</svg>" + inv_details.tab_label + "</div>";
            } else if (inv_details.order_type == 3) {
                tab_label_html =
                    '<div class="rooms_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                    '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                    '<g clip-path="url(#clip0_160_9307)">' +
                    '<g clip-path="url(#clip1_160_9307)">' +
                    '<path d="M19 11.9212C19 13.3726 19 14.8241 19 16.2755C19.0005 16.5683 18.8755 16.7858 18.612 16.906C18.3619 17.0202 18.1081 16.9855 17.9299 16.781C17.8205 16.6413 17.7491 16.4753 17.7227 16.2993C17.6878 16.104 17.7147 15.8972 17.7147 15.6808H2.28811C2.28811 15.8972 2.29187 16.0991 2.28758 16.3004C2.27953 16.6792 2.001 16.9634 1.64357 16.9623C1.5579 16.962 1.47315 16.9444 1.39433 16.9105C1.3155 16.8767 1.2442 16.8272 1.18463 16.7651C1.12506 16.703 1.07842 16.6296 1.04746 16.549C1.01651 16.4684 1.00187 16.3824 1.0044 16.2961C1.00172 14.7775 0.994741 13.2584 1.00708 11.7394C1.01567 10.6743 1.87595 9.83765 2.95198 9.83494C4.994 9.82953 7.03549 9.83332 9.07752 9.83332C11.6949 9.83332 14.3124 9.83332 16.9301 9.83332C18.1918 9.83332 18.9995 10.6483 19 11.9212Z" fill="#F48620"/>' +
                    '<path d="M17.0717 4.7609V8.52858H15.1435C15.1435 8.33159 15.1445 8.13839 15.1429 7.94519C15.1386 7.14749 14.5934 6.59549 13.8045 6.59279C13.1954 6.59062 12.5864 6.59062 11.9777 6.59279C11.2 6.59603 10.6499 7.14912 10.6446 7.93004C10.643 8.12486 10.644 8.31914 10.644 8.52533H9.35871V7.99498C9.3571 7.12963 8.82633 6.59333 7.96927 6.59279C7.38001 6.59224 6.79128 6.59116 6.20202 6.59279C5.41204 6.59549 4.8641 7.14641 4.85981 7.94086C4.85874 8.12973 4.85927 8.31806 4.85927 8.52154H2.94068C2.93746 8.45877 2.93155 8.39383 2.93155 8.32888C2.93102 7.13396 2.93102 5.93922 2.93155 4.74466C2.93155 4.2484 3.17878 4.00018 3.67323 4H16.3241C16.8259 4 17.0712 4.25002 17.0717 4.7609Z" fill="#F48620"/>' +
                    "</g>" +
                    "</g>" +
                    "<defs>" +
                    '<clipPath id="clip0_160_9307">' +
                    '<rect width="20" height="20" fill="white"/>' +
                    "</clipPath>" +
                    '<clipPath id="clip1_160_9307">' +
                    '<rect width="18" height="12.9706" fill="white" transform="translate(1 4)"/>' +
                    "</clipPath>" +
                    "</defs>" +
                    "</svg>" + inv_details.tab_label + "</div>";
            } else if (inv_details.order_type == 4) {
                tab_label_html =
                    '<div class="delivery_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                    '<svg width="20" class="mr-1" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                    '<path d="M4.25938 10.2357C4.05736 10.2357 3.85534 10.2357 3.65332 10.2441H4.25938C4.57083 10.2357 4.88228 10.2357 5.18531 10.2357H4.25938Z" fill="#0A98FE"/>' +
                    '<path d="M18.2406 15.5218C18.1705 15.0442 17.9456 14.6027 17.6005 14.2651C17.2553 13.9276 16.809 13.7126 16.3299 13.6531C16.1952 13.6363 16.0689 13.6195 15.9258 13.6026C15.9998 13.2494 15.9655 12.8821 15.8273 12.5487C15.6891 12.2153 15.4536 11.9313 15.1514 11.734C14.8352 11.4317 14.5834 11.0685 14.4112 10.6664C14.2391 10.2642 14.1501 9.83135 14.1497 9.39389C14.3433 9.39389 14.4864 9.39389 14.6379 9.38547C14.7527 9.39042 14.8673 9.37132 14.9743 9.32939C15.0812 9.28746 15.1783 9.22363 15.2591 9.14198C15.34 9.06034 15.4028 8.9627 15.4437 8.85532C15.4846 8.74795 15.5026 8.63321 15.4965 8.51847C15.5049 8.36145 15.5049 8.2041 15.4965 8.04709C15.4991 7.93479 15.4785 7.82316 15.4359 7.71921C15.3933 7.61526 15.3298 7.52122 15.2492 7.44299C15.1686 7.36475 15.0727 7.30401 14.9675 7.26456C14.8623 7.22512 14.7501 7.20782 14.6379 7.21375C14.2086 7.20534 13.7709 7.21375 13.3332 7.21375C12.333 7.19294 11.3774 6.79625 10.6565 6.10264C10.5394 5.98776 10.4651 5.83627 10.446 5.67335C10.4234 5.43911 10.3205 5.21987 10.1549 5.0527C9.98924 4.88552 9.77096 4.78067 9.53693 4.75584C9.30016 4.72974 9.06207 4.79168 8.86802 4.92984C8.67398 5.068 8.53755 5.27272 8.48475 5.505C8.20697 6.75079 7.94602 8.005 7.70192 9.25921C7.66824 9.37545 7.66172 9.49788 7.68284 9.61705C7.70395 9.73622 7.75216 9.84894 7.82373 9.94654C7.8953 10.0441 7.98832 10.124 8.09563 10.1799C8.20294 10.2359 8.32167 10.2665 8.44266 10.2693C8.82986 10.3282 9.21707 10.3619 9.60427 10.3956C9.88205 10.4208 10.0083 10.5387 9.98302 10.8417C9.93251 11.4646 9.91568 12.0959 9.88201 12.7188C9.84834 13.2154 9.81467 13.7121 9.77258 14.2929C9.56176 14.0947 9.4112 13.8411 9.33822 13.5611C9.26525 13.2811 9.27285 12.9862 9.36012 12.7104C7.98807 12.7104 6.66652 12.702 5.34497 12.7104C5.29764 12.7157 5.25204 12.7312 5.21133 12.7559C5.17062 12.7806 5.1358 12.8139 5.10928 12.8535C4.80395 13.4879 4.53692 14.14 4.30962 14.8063C4.2118 15.0486 4.19417 15.3158 4.25931 15.5688C4.32445 15.8217 4.46893 16.0472 4.67157 16.2121C4.90813 16.3538 5.15931 16.4695 5.42073 16.5572C5.4691 16.9647 5.65915 17.3422 5.95766 17.6238C6.25617 17.9054 6.64414 18.0731 7.05377 18.0976C7.52391 18.1256 7.9866 17.9702 8.34452 17.6641C8.70245 17.358 8.92772 16.925 8.97296 16.4562H13.8719C14.1076 17.0454 14.1666 17.0707 14.6043 16.8097C14.7013 17.2616 14.9716 17.6574 15.3572 17.9124C15.7427 18.1673 16.2128 18.261 16.6666 18.1733C17.1097 18.0909 17.5034 17.8392 17.7642 17.4716C18.025 17.1039 18.1325 16.6492 18.0639 16.2037C18.0743 16.1076 18.0999 16.0139 18.1396 15.9259C18.1968 15.7982 18.231 15.6614 18.2406 15.5218ZM7.15478 17.5589C6.86345 17.5552 6.58375 17.444 6.36937 17.2467C6.15498 17.0494 6.02101 16.7799 5.99316 16.4898H8.34165C8.315 16.7848 8.17792 17.0589 7.95784 17.2571C7.73777 17.4553 7.45094 17.5631 7.15478 17.5589ZM12.4915 14.537H11.4225C11.5487 13.3922 11.6666 12.2558 11.7844 11.1279C11.8181 10.7912 11.8602 10.4629 11.8854 10.1346C11.9141 9.94073 11.8721 9.74303 11.767 9.57765C11.6619 9.41226 11.5007 9.29026 11.313 9.23396C10.9174 9.08239 10.5218 8.93934 10.1262 8.79624C10.075 8.78813 10.0264 8.76829 9.98423 8.73828C9.94203 8.70826 9.90734 8.66889 9.88288 8.62324C9.85843 8.57759 9.84487 8.5269 9.84326 8.47514C9.84166 8.42337 9.85205 8.37194 9.87363 8.32487C9.94939 8.08917 9.98306 7.85348 10.0504 7.56729C10.7176 8.07771 11.5017 8.41335 12.3315 8.54372C12.3989 8.55214 12.4831 8.73732 12.4831 8.84675C12.4915 10.1515 12.4915 11.4478 12.4915 12.7525V14.537ZM16.3467 17.643C16.0413 17.6517 15.7443 17.5417 15.5183 17.3361C15.2923 17.1305 15.1547 16.8453 15.1346 16.5404C15.1359 16.4613 15.1555 16.3836 15.1921 16.3135C15.2286 16.2433 15.281 16.1827 15.345 16.1363C15.8164 15.9511 16.3046 15.808 16.7844 15.6481C16.7928 15.6818 16.8012 15.707 16.8097 15.7407C17.3988 15.7407 17.5588 15.9175 17.5336 16.4983C17.5195 16.8046 17.3887 17.0939 17.1679 17.3068C16.9472 17.5197 16.6533 17.64 16.3467 17.643Z" fill="#0A98FE"/>' +
                    '<path d="M7.0202 6.47303V9.35182C7.02871 9.47226 7.01081 9.59311 6.96777 9.70592C6.92473 9.81873 6.85758 9.92079 6.771 10.005C6.68443 10.0891 6.58053 10.1534 6.46655 10.1932C6.35257 10.2331 6.23127 10.2476 6.11111 10.2357H5.18518C4.88211 10.2357 4.57071 10.2357 4.25926 10.244H3.6532C3.24916 10.244 2.84512 10.244 2.44949 10.2357C2.32644 10.2492 2.20193 10.235 2.08506 10.1942C1.96818 10.1534 1.86189 10.087 1.77396 9.9999C1.68602 9.91277 1.61866 9.8071 1.5768 9.69061C1.53494 9.57411 1.51962 9.44974 1.53199 9.32657V6.48145C1.52049 6.36104 1.5356 6.23957 1.57625 6.12565C1.61691 6.01173 1.6821 5.90813 1.76723 5.8222C1.85236 5.73627 1.95534 5.6701 2.06887 5.62838C2.18241 5.58666 2.30373 5.57041 2.42424 5.58078C3.6532 5.57236 4.89057 5.57236 6.11953 5.58078C6.23994 5.56927 6.36141 5.58438 6.47533 5.62503C6.58926 5.66569 6.69285 5.73088 6.77878 5.81601C6.86472 5.90114 6.93088 6.00412 6.9726 6.11766C7.01432 6.2312 7.03057 6.35252 7.0202 6.47303Z" fill="#0A98FE"/>' +
                    '<path d="M9.47824 11.2289V12.1633C8.00517 12.1633 6.5742 12.1633 5.15164 12.1549C5.10402 12.1498 5.05788 12.1353 5.01596 12.1122C4.97403 12.0891 4.93716 12.0578 4.90753 12.0202C4.80729 11.8948 4.72512 11.7559 4.66342 11.6077C4.39411 10.9175 4.51191 10.7407 5.24423 10.7407H8.97319C9.4109 10.7407 9.47824 10.8081 9.47824 11.2289Z" fill="#0A98FE"/>' +
                    '<path d="M11.6752 3.12284C11.6727 3.39337 11.59 3.65709 11.4377 3.88065C11.2853 4.1042 11.07 4.27755 10.8191 4.37877C10.5682 4.47999 10.293 4.50454 10.0281 4.44931C9.76327 4.39409 9.52075 4.26156 9.33122 4.0685C9.14169 3.87544 9.01366 3.63051 8.96333 3.36468C8.913 3.09886 8.94263 2.82408 9.04846 2.5751C9.1543 2.32611 9.33159 2.1141 9.55792 1.96588C9.78425 1.81765 10.0495 1.73987 10.32 1.74237C10.4997 1.74368 10.6774 1.78046 10.8429 1.85061C11.0084 1.92076 11.1584 2.0229 11.2843 2.15116C11.4102 2.27942 11.5095 2.43127 11.5766 2.59802C11.6437 2.76477 11.6772 2.94312 11.6752 3.12284Z" fill="#0A98FE"/>' +
                    "</svg>" +
                    inv_details.tab_label +
                    "</div>";
            }
            $("#tab_label").html(tab_label_html);

            let day_close_flag = 1;
            var ed_oms_date_html = `
                <div class="badge badge-red d-flex align-items-center justify-content-center" style="height: inherit;">
                    <svg class="pr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">
                        <path d="M5.83333 9.16602H7.5V10.8327H5.83333V9.16602ZM17.5 4.99935V16.666C17.5 17.5827 16.75 18.3327 15.8333 18.3327H4.16667C3.24167 18.3327 2.5 17.5827 2.5 16.666L2.50833 4.99935C2.50833 4.08268 3.24167 3.33268 4.16667 3.33268H5V1.66602H6.66667V3.33268H13.3333V1.66602H15V3.33268H15.8333C16.75 3.33268 17.5 4.08268 17.5 4.99935ZM4.16667 6.66602H15.8333V4.99935H4.16667V6.66602ZM15.8333 16.666V8.33268H4.16667V16.666H15.8333ZM12.5 10.8327H14.1667V9.16602H12.5V10.8327ZM9.16667 10.8327H10.8333V9.16602H9.16667V10.8327Z" fill="#ab2421"></path>
                    </svg>
                    ${date_formate_invoice( day_close_flag == 0 ? inv_details.inv_date : inv_details.oms_date)}
                </div>
                `;
            $("#ed_oms_date").html(ed_oms_date_html);
            
            
            $("#invDetailsBar").html("Invoice Date: "+ date_formate_invoice(inv_details.inv_date) + " " + get_current_time(inv_details.inv_date));

            $("#take_sgst").html(inv_details.sgst_rate);
            $("#take_cgst").html(inv_details.cgst_rate);
            const sgst_per = inv_details.sgst_rate;
            const cgst_per = inv_details.cgst_rate;

            if (inv_details.rcpt_details) {
                const rcptChannelsMap = {}; 
                if (localStorage.getItem('receiptChannels')) {
                    const rcpt_channels = JSON.parse(localStorage.getItem('receiptChannels'));
                    if (Array.isArray(rcpt_channels)) {
                        for (let k = 0; k < rcpt_channels.length; k++) {
                            rcptChannelsMap[rcpt_channels[k].id] = rcpt_channels[k].rcpt_ch;
                        }
                    }
                }
                const rcpt_data = JSON.parse(inv_details.rcpt_details);
                for (let j = 0; j < rcpt_data.length; j++) {
                    if (rcpt_data.length == 1) {
                        $("#rcpt_channel_id" + rcpt_data[j].acc_id).prop("checked", true);
                    }
                    //const name = $(".rcpt_id" + rcpt_data[j].acc_id).text();
                    const name = rcptChannelsMap[rcpt_data[j].acc_id];
                    updateRcptChanels(rcpt_data[j].acc_id, name, rcpt_data[j].amt);
                }
            }

            //$('#running_order_id').val(inv_details.order_id);
            items = items.reverse();

            var countRowcnt = 0; //$('#new_kot_wise_details tr').length;
            var html_data = "";
            for (let i = 0; i < items.length; i++) {
                var kot_id = items[i].id;
                var qty_val = items[i].qty;
                var total = parseInt(items[i].qty) * parseInt(items[i].price);

                countRowcnt++;

                if (items[i].sp_inst) {
                    var sp_int = JSON.parse(items[i].sp_inst);
                } else {
                    var sp_int = "";
                }

                var item_id = items[i].item_id;

                var delivery_time = 0;
                var price = items[i].price;
                var item_name = items[i].item_name;
                var kot_ncv = items[i].kot_ncv;
                var item_tax_data = items[i].item_tax;
                var item_rate = price;
                if (price == 0) {
                    const result = all_menu_item_array.find((o) => {
                        return o.id === item_id;
                    });

                    if (kot_ncv == 0) {
                        price = result.item_price;
                    }
                }
                if (kot_ncv != 0) {
                    item_rate = 0;
                    total = 0;
                }
                html_data +=
                    '<tr class="itm' +
                    countRowcnt +
                    " " +
                    (countRowcnt == 1 ? "active" : "") +
                    '">' +
                    '<td class="item_line_tb" scope="row" width="60%">';
                html_data +=
                    '<input type="hidden" value="' +
                    item_id +
                    '" class="items_names" name="item_id[]">';
                html_data +=
                    '<input type="hidden" value="' +
                    item_name +
                    '" class="items_names_value" name="items_names_value[]">';
                html_data +=
                    '<input type="hidden" value="' +
                    price +
                    '" class="item_price" name="price[]">';
                html_data +=
                    '<input type="hidden" value="' +
                    delivery_time +
                    '" class="delivery_time" name="delivery_time[]">';
                html_data +=
                    '<input type="hidden" class="item_instruction" name="item_instruction[]" id="item_instruction' +
                    countRowcnt +
                    '" value="'+sp_int+'">';
                html_data +=
                    '<input type="hidden" class="kot_id" name="kot_id[]" id="kot_id' +
                    countRowcnt +
                    '" value="' +
                    kot_id +
                    '" >';
                html_data +=
                    '<input type="hidden" class="itm_rncv" name="rncv_arr[]" id="rncv_v' +
                    countRowcnt +
                    '" value="' +
                    kot_ncv +
                    '" >';
                html_data +=
                    '<input type="hidden" class="itm_tax" name="item_tax_arr[]" id="item_tax' +
                    countRowcnt +
                    "\" value='" +
                    item_tax_data +
                    "' >";

                html_data +=
                    '<div class="d-flex flex-column">' +
                    '<div class="d-flex align-items-center justify-content-start">' +
                    '<span class="material-icons-outlined primary_500 cp" onclick="delEditKotItem(\'' +
                    countRowcnt +
                    "'," +
                    item_id +
                    ',0)">delete </span>' +
                     '<span class="cp material-icons-outlined sp_int' +
                    countRowcnt +
                    '" onclick="add_sp_inst(\'' +
                    item_name +
                    "','" +
                    countRowcnt +
                    "'," +
                    item_id +
                    ",'" +
                    sp_int +
                    "')\" > edit_note </span></span>" +
                    '<span role="button" style="cursor: pointer;" class="d-flex align-items-center justify-content-start"><span class="body_2 pl-1 text_30_char neutral_600 item_name' +
                    countRowcnt +
                    '" data-toggle="tooltip" data-placement="bottom" title="' + item_name + '" >' +
                    item_name +
                    "</span>" +
                   
                    "</div>" +
                    '<p class="captain_lg primary_500 mt-0 pl-5 spitm' +
                    countRowcnt +
                    '">' +
                    sp_int +
                    "</p>" +
                    "</div>" +
                    "</td>" +
                    '<td class="item_line_tb body_2 neutral_600  text-center align-middle" width="25%" >' +
                    '<div class="d-flex align-items-center justify-content-center">' +
                    '<button id="minus" onclick="minus_qty(' +
                    countRowcnt +
                    ')"><span class="material-icons-round icon_font_16 neutral_500" >remove </span></button>' +
                    '<input type="text"  size="3" class=" item_' +
                    item_id +
                    " input-value line_height_22 items_qtys qty" +
                    countRowcnt +
                    ' text-center" value="' +
                    parseInt(qty_val) +
                    '" readonly  name="qty_add_item[]" onchange="change_qty(\'' + countRowcnt + '\');">' +
                    '<button id="plus" onclick="plus_qty(' +
                    countRowcnt +
                    ')"><span class="material-icons-round icon_font_16 neutral_500">add </span></button></div>' +
                    '<span class="hide" id="price_amount' +
                    countRowcnt +
                    '">' +
                    price +
                    "</span>" +
                    "</td>" +
                    '<td class="item_line_tb" style="text-align: right;" width="15%" ><p class="Subtitle_2 captain_lg neutral_500 mb-0 unitprice' +
                    countRowcnt +
                    '" id="totalamount' +
                    countRowcnt +
                    '" data-row="' +
                    countRowcnt +
                    '">' +
                    parseFloat(item_rate).toFixed(2) +
                    '</p> <p class="total_price neutral_700 mb-0 subtotalprice' +
                    countRowcnt +
                    '" id="totalamount' +
                    countRowcnt +
                    '" data-row="' +
                    countRowcnt +
                    '">' +
                    parseFloat(total).toFixed(2) +
                    "</p></td>" +
                    "</tr>";
            }

            $("#new_kot_wise_details").append(html_data);

            $("#edit_inv_id").val(inv_id);
            var final_total = 0;

            $(".pos-order-container .total_price").each(function () {
                var val = $(this).text();
                final_total += parseFloat(val);
            });
            calculation_total(final_total, true);
            $(".pos-order-container .create_inv_btn").attr("disabled", false);
        },
        error: function () {
            editInvoiceFlag = false;
            Toast.err("error", "Server Error! Please contact eresto support team.");
        },
    });
}
window.renderOnlineEditInvoiceModal = renderOnlineEditInvoiceModal;

function renderEditInvoiceModal(invId) {
    reset_new_kot_details();
    console.log(" Run renderEditInvoiceModal")
    editInvId = invId;

    $(".inv_print_btn").attr("data-id", editInvId); 

    $(".after_order").addClass("hide");
    $(".before_order").removeClass("hide");
    display_all_rcpt_channel();
    $("#rcpt_ch_body").html("");
    $(".table_select").addClass("hide");
    $("#new_kot_wise_details").html("");

    GetInvoiceByInvId(parseInt(invId))
        .then(res => {
            console.log("Fetch Invoice Details ====> res: ", res)
            if (res.success) {
                const resData = res.data;
    
                var inv_details = resData.invoice_details;

                $("#invoiceDetailsModal").modal("hide");
                //open Edit invoice modal
                //$("#posOrderModal").modal("show");
                /* $(".left-pos-container").hide();
                $(".sales-inv-container").hide();
                $(".pos-order-container").show(); */
                ShowPOSOrderScreen();
                var cust_name = inv_details.cust_name;
                if (cust_name == null) {
                    cust_name = "";
                }
                var cust_mobile = inv_details.cust_mobile;

                if (
                    cust_mobile == null ||
                    cust_mobile == "xxxxxxxxxx" ||
                    cust_mobile == "xxxxx-xxxxx" ||
                    cust_mobile == "-"
                ) {
                    cust_mobile = "";
                }

                let ptId = 0;
                const currentPtid = $("#price_template_id").val();
                if(currentPtid != ptId || !$("#all_category_items").hasClass('loaded')){
                    get_df_menu(ptId, true);
                }
                
                $("#customer_name").val(cust_name);
                $("#customer_mobile").val(cust_mobile);
                //console.log("ORDER TYPE:" + inv_details.order_type);
                if (parseInt(inv_details.order_type) == 4) {
                    $("#customer_address").val(inv_details.cust_add);
                    $("#cust_add_fields").show();
                } else {
                    $("#customer_address").val("");
                    $("#cust_add_fields").hide();
                }
                $("#total_person").val(inv_details.no_of_ppl);
                $("#customer_gst").val(inv_details.cust_gst_no);

                if (inv_details.inv_disc_type == 2) {
                    $("#total_inv_pct").val(inv_details.discount_percentage);
                } else {
                    $("#total_inv_pct").val(0);
                }
                $("#total_inv_disc").html(inv_details.inv_disc);

                $("#promo_amt_val").val(inv_details.discount_percentage);

                console.log("inv_details.disc_code_id: ", inv_details.inv_disc_code_id, inv_details.inv_disc_type)
                if (inv_details.inv_disc_code_id == 0) {
                    if (inv_details.inv_disc_type == 1) {
                        $("#cust_disc_id").prop("checked", true);
                        $("#cust_disc_1").prop("checked", true);
                    }
                    if (inv_details.inv_disc_type == 2) {
                        $("#cust_disc_id").prop("checked", true);
                        $("#cust_disc_2").prop("checked", true);
                    }
                } else {
                    $("#cust_disc_id").prop("checked", false);
                    $("#cust_disc_1").prop("checked", false);
                    $("#cust_disc_2").prop("checked", false);
                }
                DiscType = inv_details.inv_disc_type;
                DiscCodeId = inv_details.inv_disc_code_id;
                //$('#tip').val(inv_details.tip);

                $(".new-inv").addClass("hide");
                $(".edit-inv").removeClass("hide");
                $("#cust_invoice_no").html(inv_details.inv_no);
                $("#date_val").html(date_formate_invoice(inv_details.inv_date));
                $("#time_val").html(get_current_time(inv_details.inv_date));
                $("#rcpt_cust_name").text(inv_details.cust_name);
                $("#receipt_total_amt").html(inv_details.inv_amt);
                $("#inv_tmpl_id").val(inv_details.inv_tmpl_id);
                $("#inv_ncv").val(inv_details.inv_ncv);
                $(".edit_inv_title").removeClass("hide");
                $("#edit_inv_no").html("#"+inv_details.inv_no);
                let tab_label_html = inv_details.tab_label;
                if (inv_details.order_type == 1) {
                    tab_label_html =
                        '<div class="dine_in_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                        '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                        '<path d="M18.9996 4.93426V11.2989C18.8984 11.6466 18.7399 11.9591 18.3878 12.1088C18.2029 12.188 17.9961 12.2276 17.798 12.2408C17.4547 12.2628 17.1113 12.2452 16.7592 12.2452V15.2427C17.1113 15.2427 17.4547 15.2383 17.798 15.2427C18.0489 15.2471 18.1941 15.3527 18.2293 15.542C18.2734 15.7488 18.1589 15.9293 17.9476 15.9733C17.8728 15.9865 17.798 15.9953 17.7232 15.9953C16.8208 15.9953 15.9185 15.9953 15.0162 15.9953C14.6817 15.9953 14.5056 15.8677 14.5012 15.6256C14.4968 15.3791 14.6817 15.2427 15.025 15.2427C15.3419 15.2427 15.6544 15.2427 15.989 15.2427V12.2452H15.8041C15.2495 12.2452 14.6905 12.254 14.1359 12.2452C13.238 12.2276 12.7142 11.2989 13.172 10.5374C13.3964 10.1677 13.7442 9.99603 14.1755 9.99603C14.959 9.99603 15.7469 9.99603 16.5303 9.99603H16.7504V9.78915C16.7504 8.26182 16.7504 6.73008 16.7504 5.20275C16.7504 4.65696 17.0233 4.23881 17.4811 4.07155C18.0929 3.84707 18.7443 4.16839 18.9424 4.789C18.96 4.84182 18.982 4.88584 18.9996 4.93426Z" fill="#2A9007"/>' +
                        '<path d="M15.2454 8.80316C15.241 9.08926 15.1266 9.23892 14.8405 9.24772C14.4355 9.25652 14.0966 9.41938 13.7621 9.61745C12.8774 10.1412 11.9927 10.1368 11.1036 9.61745C10.8835 9.4898 10.6502 9.38417 10.3949 9.25212V15.2382C10.4521 15.2426 10.5138 15.247 10.5754 15.247C10.9935 15.247 11.4073 15.2426 11.821 15.2514C12.1511 15.2558 12.3404 15.5287 12.2084 15.7884C12.1203 15.9645 11.9575 16.0041 11.7814 16.0041H10.5666C9.80071 16.0041 9.03044 16.0041 8.26458 16.0041C7.93446 16.0041 7.754 15.8676 7.754 15.6256C7.754 15.3835 7.93446 15.247 8.26458 15.247C8.70913 15.247 9.15369 15.247 9.61145 15.247V9.26532C9.44859 9.33575 9.30334 9.39737 9.16249 9.45899C8.80597 9.61745 8.46705 9.83312 8.09732 9.92996C7.4855 10.0884 6.87369 10.0004 6.3235 9.66587C5.95377 9.44139 5.58404 9.24772 5.13508 9.23892C4.87539 9.23451 4.76095 9.08486 4.75655 8.82517C4.75215 8.46865 4.74774 8.11212 4.75655 7.75119C4.78736 6.85768 5.40798 6.24587 6.31469 6.24147C8.77075 6.23266 11.2224 6.23266 13.6785 6.24147C14.616 6.24587 15.2366 6.87969 15.2454 7.81282C15.2498 8.14733 15.2498 8.47305 15.2454 8.80316Z" fill="#2A9007"/>' +
                        '<path d="M6.5435 12.0209C6.32342 12.1881 6.07253 12.2497 5.79964 12.2453C5.20983 12.2453 4.61562 12.2453 4.01261 12.2453V15.234C4.06983 15.2384 4.13145 15.2428 4.19307 15.2428C4.48798 15.2428 4.77848 15.2384 5.07338 15.2472C5.32867 15.2516 5.49593 15.41 5.49593 15.6213C5.49593 15.837 5.32867 15.9954 5.07338 15.9954C4.10504 15.9999 3.14111 15.9999 2.17277 15.9954C1.91308 15.9954 1.75022 15.837 1.75462 15.6213C1.75462 15.4056 1.91748 15.2516 2.17717 15.2472C2.52929 15.2384 2.87701 15.2472 3.23794 15.2472V12.2497C2.88141 12.2497 2.52489 12.2497 2.17277 12.2497C1.78543 12.2497 1.46412 12.1089 1.23084 11.7964C1.07678 11.5939 1.00196 11.3606 1.00196 11.1097C1.00196 9.12464 0.997555 7.13955 1.00196 5.15005C1.00196 4.49862 1.50813 3.99685 2.12875 4.00125C2.75817 4.01005 3.24234 4.50303 3.24674 5.16326C3.25114 6.69939 3.24674 8.23553 3.24674 9.76727V10.0006H4.09624C4.68605 10.0006 5.28025 9.99615 5.87006 10.005C6.37624 10.0138 6.79438 10.3219 6.93523 10.7752C7.08929 11.2374 6.93964 11.7216 6.5435 12.0209Z" fill="#2A9007"/>' +
                        "</svg>" + inv_details.tab_label + "</div>";
                } else if (inv_details.order_type == 2) {
                    tab_label_html =
                        '<div class="takeaway_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                        '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                        '<path d="M16.295 9.89027C16.295 9.36498 16.2709 8.8397 16.2179 8.32405C16.0685 6.85903 15.6396 5.47594 14.965 4.16996C14.7963 3.84708 14.5264 3.68323 14.165 3.68323C11.2783 3.68323 8.39166 3.68323 5.50983 3.68323C5.13875 3.68323 4.86888 3.8519 4.69539 4.1796C3.82795 5.85666 3.35086 7.64455 3.34122 9.53847C3.32676 12.0974 3.3364 14.6612 3.3364 17.2202C3.3364 17.3165 3.34122 17.4129 3.36531 17.5045C3.49061 18.025 3.90506 18.3334 4.48335 18.3334C6.26161 18.3334 8.03987 18.3334 9.82295 18.3334C11.5771 18.3334 13.3361 18.3334 15.0903 18.3334C15.2204 18.3334 15.3553 18.3334 15.4854 18.2997C16.0011 18.1792 16.3095 17.7551 16.3095 17.1768C16.2999 14.748 16.3047 12.3191 16.295 9.89027ZM7.66398 6.96988C7.66398 6.70964 7.77 6.6229 8.04951 6.6229C8.3242 6.6229 8.42058 6.71446 8.4254 6.96506C8.43022 7.20119 8.4254 7.43251 8.4254 7.66865C8.4254 7.91442 8.4254 8.1602 8.4254 8.40598C8.4254 8.60356 8.36757 8.65657 8.16517 8.66139C7.66398 8.67103 7.66398 8.67103 7.66398 8.1602C7.66398 7.76503 7.66398 7.36986 7.66398 6.96988ZM9.46151 8.74813C9.43742 9.20113 9.22055 9.57703 8.82539 9.82762C8.66636 9.924 8.60853 10.0493 8.60853 10.2276C8.61334 11.7456 8.61334 13.2637 8.60853 14.7817C8.60853 15.119 8.41576 15.3552 8.11216 15.3889C7.77 15.4274 7.48567 15.172 7.48085 14.8106C7.47603 14.0395 7.48085 13.2685 7.48085 12.4974C7.48085 11.7312 7.48085 10.9698 7.48085 10.2035C7.48085 10.0445 7.42784 9.93364 7.28808 9.8469C6.84954 9.57221 6.6375 9.15776 6.61823 8.65175C6.59895 8.09273 6.60859 7.53371 6.61341 6.96988C6.61341 6.71928 6.72425 6.6229 6.9893 6.6229C7.25917 6.6229 7.37001 6.71928 7.37483 6.96506C7.37965 7.44697 7.37483 7.92888 7.37483 8.41079C7.37483 8.74813 7.50976 8.87825 7.8471 8.87825C7.98686 8.87825 8.12179 8.87825 8.26155 8.87825C8.56515 8.87343 8.70491 8.7385 8.70491 8.43971C8.70491 7.96744 8.70491 7.49998 8.70491 7.03252C8.70491 6.68073 8.9796 6.4976 9.29284 6.66145C9.37477 6.70482 9.45669 6.83976 9.46151 6.93132C9.47597 7.53371 9.49043 8.14092 9.46151 8.74813ZM12.3144 9.72642C12.2325 9.7987 12.1843 9.95774 12.1843 10.0734C12.1747 11.6203 12.1795 13.1673 12.1795 14.719C12.1795 14.801 12.1843 14.8877 12.165 14.9696C12.1072 15.2154 11.8711 15.3937 11.6253 15.3889C11.3747 15.3889 11.1482 15.2058 11.0904 14.96C11.0711 14.8781 11.0711 14.7913 11.0711 14.7094C11.0711 13.9383 11.0711 13.1673 11.0711 12.3962C11.0711 11.6203 11.0663 10.8396 11.0759 10.0638C11.0759 9.89027 11.0181 9.77461 10.8832 9.66377C10.2181 9.12403 10.0398 7.99153 10.4928 7.25902C10.7868 6.78193 11.3072 6.55061 11.8711 6.63735C12.3964 6.71928 12.8445 7.14818 12.9602 7.7313C13.1096 8.512 12.9457 9.19149 12.3144 9.72642Z" fill="#E5A80A"/>' +
                        '<path d="M14.7046 2.81572C14.6949 3.10004 14.5311 3.27353 14.2468 3.29763C14.1986 3.30245 14.1504 3.29763 14.1022 3.29763C11.2541 3.29763 8.40118 3.29763 5.55309 3.29763C5.49526 3.29763 5.43261 3.29763 5.37478 3.28799C5.12419 3.25425 4.96516 3.08077 4.95552 2.82535C4.9507 2.60849 4.9507 2.39163 4.95552 2.17477C4.96034 1.85189 5.13383 1.67359 5.45671 1.66877C5.9338 1.66395 6.40607 1.66877 6.88316 1.66877H9.8421C11.2637 1.66877 12.6806 1.66877 14.0974 1.66877C14.5648 1.66877 14.7094 1.81334 14.7094 2.28561C14.7094 2.46874 14.7094 2.64223 14.7046 2.81572Z" fill="#E5A80A"/>' +
                        "</svg>" + inv_details.tab_label + "</div>";
                } else if (inv_details.order_type == 3) {
                    tab_label_html =
                        '<div class="rooms_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                        '<svg class="mr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                        '<g clip-path="url(#clip0_160_9307)">' +
                        '<g clip-path="url(#clip1_160_9307)">' +
                        '<path d="M19 11.9212C19 13.3726 19 14.8241 19 16.2755C19.0005 16.5683 18.8755 16.7858 18.612 16.906C18.3619 17.0202 18.1081 16.9855 17.9299 16.781C17.8205 16.6413 17.7491 16.4753 17.7227 16.2993C17.6878 16.104 17.7147 15.8972 17.7147 15.6808H2.28811C2.28811 15.8972 2.29187 16.0991 2.28758 16.3004C2.27953 16.6792 2.001 16.9634 1.64357 16.9623C1.5579 16.962 1.47315 16.9444 1.39433 16.9105C1.3155 16.8767 1.2442 16.8272 1.18463 16.7651C1.12506 16.703 1.07842 16.6296 1.04746 16.549C1.01651 16.4684 1.00187 16.3824 1.0044 16.2961C1.00172 14.7775 0.994741 13.2584 1.00708 11.7394C1.01567 10.6743 1.87595 9.83765 2.95198 9.83494C4.994 9.82953 7.03549 9.83332 9.07752 9.83332C11.6949 9.83332 14.3124 9.83332 16.9301 9.83332C18.1918 9.83332 18.9995 10.6483 19 11.9212Z" fill="#F48620"/>' +
                        '<path d="M17.0717 4.7609V8.52858H15.1435C15.1435 8.33159 15.1445 8.13839 15.1429 7.94519C15.1386 7.14749 14.5934 6.59549 13.8045 6.59279C13.1954 6.59062 12.5864 6.59062 11.9777 6.59279C11.2 6.59603 10.6499 7.14912 10.6446 7.93004C10.643 8.12486 10.644 8.31914 10.644 8.52533H9.35871V7.99498C9.3571 7.12963 8.82633 6.59333 7.96927 6.59279C7.38001 6.59224 6.79128 6.59116 6.20202 6.59279C5.41204 6.59549 4.8641 7.14641 4.85981 7.94086C4.85874 8.12973 4.85927 8.31806 4.85927 8.52154H2.94068C2.93746 8.45877 2.93155 8.39383 2.93155 8.32888C2.93102 7.13396 2.93102 5.93922 2.93155 4.74466C2.93155 4.2484 3.17878 4.00018 3.67323 4H16.3241C16.8259 4 17.0712 4.25002 17.0717 4.7609Z" fill="#F48620"/>' +
                        "</g>" +
                        "</g>" +
                        "<defs>" +
                        '<clipPath id="clip0_160_9307">' +
                        '<rect width="20" height="20" fill="white"/>' +
                        "</clipPath>" +
                        '<clipPath id="clip1_160_9307">' +
                        '<rect width="18" height="12.9706" fill="white" transform="translate(1 4)"/>' +
                        "</clipPath>" +
                        "</defs>" +
                        "</svg>" + inv_details.tab_label + "</div>";
                } else if (inv_details.order_type == 4) {
                    tab_label_html =
                        '<div class="delivery_status d-flex align-items-center justify-content-center" style="height: inherit;">' +
                        '<svg width="20" class="mr-1" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">' +
                        '<path d="M4.25938 10.2357C4.05736 10.2357 3.85534 10.2357 3.65332 10.2441H4.25938C4.57083 10.2357 4.88228 10.2357 5.18531 10.2357H4.25938Z" fill="#0A98FE"/>' +
                        '<path d="M18.2406 15.5218C18.1705 15.0442 17.9456 14.6027 17.6005 14.2651C17.2553 13.9276 16.809 13.7126 16.3299 13.6531C16.1952 13.6363 16.0689 13.6195 15.9258 13.6026C15.9998 13.2494 15.9655 12.8821 15.8273 12.5487C15.6891 12.2153 15.4536 11.9313 15.1514 11.734C14.8352 11.4317 14.5834 11.0685 14.4112 10.6664C14.2391 10.2642 14.1501 9.83135 14.1497 9.39389C14.3433 9.39389 14.4864 9.39389 14.6379 9.38547C14.7527 9.39042 14.8673 9.37132 14.9743 9.32939C15.0812 9.28746 15.1783 9.22363 15.2591 9.14198C15.34 9.06034 15.4028 8.9627 15.4437 8.85532C15.4846 8.74795 15.5026 8.63321 15.4965 8.51847C15.5049 8.36145 15.5049 8.2041 15.4965 8.04709C15.4991 7.93479 15.4785 7.82316 15.4359 7.71921C15.3933 7.61526 15.3298 7.52122 15.2492 7.44299C15.1686 7.36475 15.0727 7.30401 14.9675 7.26456C14.8623 7.22512 14.7501 7.20782 14.6379 7.21375C14.2086 7.20534 13.7709 7.21375 13.3332 7.21375C12.333 7.19294 11.3774 6.79625 10.6565 6.10264C10.5394 5.98776 10.4651 5.83627 10.446 5.67335C10.4234 5.43911 10.3205 5.21987 10.1549 5.0527C9.98924 4.88552 9.77096 4.78067 9.53693 4.75584C9.30016 4.72974 9.06207 4.79168 8.86802 4.92984C8.67398 5.068 8.53755 5.27272 8.48475 5.505C8.20697 6.75079 7.94602 8.005 7.70192 9.25921C7.66824 9.37545 7.66172 9.49788 7.68284 9.61705C7.70395 9.73622 7.75216 9.84894 7.82373 9.94654C7.8953 10.0441 7.98832 10.124 8.09563 10.1799C8.20294 10.2359 8.32167 10.2665 8.44266 10.2693C8.82986 10.3282 9.21707 10.3619 9.60427 10.3956C9.88205 10.4208 10.0083 10.5387 9.98302 10.8417C9.93251 11.4646 9.91568 12.0959 9.88201 12.7188C9.84834 13.2154 9.81467 13.7121 9.77258 14.2929C9.56176 14.0947 9.4112 13.8411 9.33822 13.5611C9.26525 13.2811 9.27285 12.9862 9.36012 12.7104C7.98807 12.7104 6.66652 12.702 5.34497 12.7104C5.29764 12.7157 5.25204 12.7312 5.21133 12.7559C5.17062 12.7806 5.1358 12.8139 5.10928 12.8535C4.80395 13.4879 4.53692 14.14 4.30962 14.8063C4.2118 15.0486 4.19417 15.3158 4.25931 15.5688C4.32445 15.8217 4.46893 16.0472 4.67157 16.2121C4.90813 16.3538 5.15931 16.4695 5.42073 16.5572C5.4691 16.9647 5.65915 17.3422 5.95766 17.6238C6.25617 17.9054 6.64414 18.0731 7.05377 18.0976C7.52391 18.1256 7.9866 17.9702 8.34452 17.6641C8.70245 17.358 8.92772 16.925 8.97296 16.4562H13.8719C14.1076 17.0454 14.1666 17.0707 14.6043 16.8097C14.7013 17.2616 14.9716 17.6574 15.3572 17.9124C15.7427 18.1673 16.2128 18.261 16.6666 18.1733C17.1097 18.0909 17.5034 17.8392 17.7642 17.4716C18.025 17.1039 18.1325 16.6492 18.0639 16.2037C18.0743 16.1076 18.0999 16.0139 18.1396 15.9259C18.1968 15.7982 18.231 15.6614 18.2406 15.5218ZM7.15478 17.5589C6.86345 17.5552 6.58375 17.444 6.36937 17.2467C6.15498 17.0494 6.02101 16.7799 5.99316 16.4898H8.34165C8.315 16.7848 8.17792 17.0589 7.95784 17.2571C7.73777 17.4553 7.45094 17.5631 7.15478 17.5589ZM12.4915 14.537H11.4225C11.5487 13.3922 11.6666 12.2558 11.7844 11.1279C11.8181 10.7912 11.8602 10.4629 11.8854 10.1346C11.9141 9.94073 11.8721 9.74303 11.767 9.57765C11.6619 9.41226 11.5007 9.29026 11.313 9.23396C10.9174 9.08239 10.5218 8.93934 10.1262 8.79624C10.075 8.78813 10.0264 8.76829 9.98423 8.73828C9.94203 8.70826 9.90734 8.66889 9.88288 8.62324C9.85843 8.57759 9.84487 8.5269 9.84326 8.47514C9.84166 8.42337 9.85205 8.37194 9.87363 8.32487C9.94939 8.08917 9.98306 7.85348 10.0504 7.56729C10.7176 8.07771 11.5017 8.41335 12.3315 8.54372C12.3989 8.55214 12.4831 8.73732 12.4831 8.84675C12.4915 10.1515 12.4915 11.4478 12.4915 12.7525V14.537ZM16.3467 17.643C16.0413 17.6517 15.7443 17.5417 15.5183 17.3361C15.2923 17.1305 15.1547 16.8453 15.1346 16.5404C15.1359 16.4613 15.1555 16.3836 15.1921 16.3135C15.2286 16.2433 15.281 16.1827 15.345 16.1363C15.8164 15.9511 16.3046 15.808 16.7844 15.6481C16.7928 15.6818 16.8012 15.707 16.8097 15.7407C17.3988 15.7407 17.5588 15.9175 17.5336 16.4983C17.5195 16.8046 17.3887 17.0939 17.1679 17.3068C16.9472 17.5197 16.6533 17.64 16.3467 17.643Z" fill="#0A98FE"/>' +
                        '<path d="M7.0202 6.47303V9.35182C7.02871 9.47226 7.01081 9.59311 6.96777 9.70592C6.92473 9.81873 6.85758 9.92079 6.771 10.005C6.68443 10.0891 6.58053 10.1534 6.46655 10.1932C6.35257 10.2331 6.23127 10.2476 6.11111 10.2357H5.18518C4.88211 10.2357 4.57071 10.2357 4.25926 10.244H3.6532C3.24916 10.244 2.84512 10.244 2.44949 10.2357C2.32644 10.2492 2.20193 10.235 2.08506 10.1942C1.96818 10.1534 1.86189 10.087 1.77396 9.9999C1.68602 9.91277 1.61866 9.8071 1.5768 9.69061C1.53494 9.57411 1.51962 9.44974 1.53199 9.32657V6.48145C1.52049 6.36104 1.5356 6.23957 1.57625 6.12565C1.61691 6.01173 1.6821 5.90813 1.76723 5.8222C1.85236 5.73627 1.95534 5.6701 2.06887 5.62838C2.18241 5.58666 2.30373 5.57041 2.42424 5.58078C3.6532 5.57236 4.89057 5.57236 6.11953 5.58078C6.23994 5.56927 6.36141 5.58438 6.47533 5.62503C6.58926 5.66569 6.69285 5.73088 6.77878 5.81601C6.86472 5.90114 6.93088 6.00412 6.9726 6.11766C7.01432 6.2312 7.03057 6.35252 7.0202 6.47303Z" fill="#0A98FE"/>' +
                        '<path d="M9.47824 11.2289V12.1633C8.00517 12.1633 6.5742 12.1633 5.15164 12.1549C5.10402 12.1498 5.05788 12.1353 5.01596 12.1122C4.97403 12.0891 4.93716 12.0578 4.90753 12.0202C4.80729 11.8948 4.72512 11.7559 4.66342 11.6077C4.39411 10.9175 4.51191 10.7407 5.24423 10.7407H8.97319C9.4109 10.7407 9.47824 10.8081 9.47824 11.2289Z" fill="#0A98FE"/>' +
                        '<path d="M11.6752 3.12284C11.6727 3.39337 11.59 3.65709 11.4377 3.88065C11.2853 4.1042 11.07 4.27755 10.8191 4.37877C10.5682 4.47999 10.293 4.50454 10.0281 4.44931C9.76327 4.39409 9.52075 4.26156 9.33122 4.0685C9.14169 3.87544 9.01366 3.63051 8.96333 3.36468C8.913 3.09886 8.94263 2.82408 9.04846 2.5751C9.1543 2.32611 9.33159 2.1141 9.55792 1.96588C9.78425 1.81765 10.0495 1.73987 10.32 1.74237C10.4997 1.74368 10.6774 1.78046 10.8429 1.85061C11.0084 1.92076 11.1584 2.0229 11.2843 2.15116C11.4102 2.27942 11.5095 2.43127 11.5766 2.59802C11.6437 2.76477 11.6772 2.94312 11.6752 3.12284Z" fill="#0A98FE"/>' +
                        "</svg>" +
                        inv_details.tab_label +
                        "</div>";
                }
                $("#tab_label").html(tab_label_html);

                let day_close_flag = 1;
                var ed_oms_date_html = `
                    <div class="badge badge-red d-flex align-items-center justify-content-center" style="height: inherit;">
                        <svg class="pr-1" width="20" height="20" viewBox="0 0 20 20" fill="none" xmlns="http://www.w3.org/2000/svg">
                            <path d="M5.83333 9.16602H7.5V10.8327H5.83333V9.16602ZM17.5 4.99935V16.666C17.5 17.5827 16.75 18.3327 15.8333 18.3327H4.16667C3.24167 18.3327 2.5 17.5827 2.5 16.666L2.50833 4.99935C2.50833 4.08268 3.24167 3.33268 4.16667 3.33268H5V1.66602H6.66667V3.33268H13.3333V1.66602H15V3.33268H15.8333C16.75 3.33268 17.5 4.08268 17.5 4.99935ZM4.16667 6.66602H15.8333V4.99935H4.16667V6.66602ZM15.8333 16.666V8.33268H4.16667V16.666H15.8333ZM12.5 10.8327H14.1667V9.16602H12.5V10.8327ZM9.16667 10.8327H10.8333V9.16602H9.16667V10.8327Z" fill="#ab2421"></path>
                        </svg>
                        ${date_formate_invoice( day_close_flag == 0 ? inv_details.inv_date : inv_details.oms_date)}
                    </div>
                    `;
                $("#ed_oms_date").html(ed_oms_date_html);
                
                
                $("#invDetailsBar").html("Invoice Date: "+ date_formate_invoice(inv_details.inv_date) + " " + get_current_time(inv_details.inv_date));

                if (inv_details.receipt) {
                    const rcptChannelsMap = {}; 
                    if (localStorage.getItem('receiptChannels')) {
                        const rcpt_channels = JSON.parse(localStorage.getItem('receiptChannels'));
                        if (Array.isArray(rcpt_channels)) {
                            for (let k = 0; k < rcpt_channels.length; k++) {
                                rcptChannelsMap[rcpt_channels[k].id] = rcpt_channels[k].rcpt_ch;
                            }
                        }
                    }
                    const rcpt_data = JSON.parse(inv_details.receipt);
                    for (let j = 0; j < rcpt_data.length; j++) {
                        if (rcpt_data.length == 1) {
                            $("#rcpt_channel_id" + rcpt_data[j].acc_id).prop("checked", true);
                        }
                        //const name = $(".rcpt_id" + rcpt_data[j].acc_id).text();
                        const name = rcptChannelsMap[rcpt_data[j].acc_id];
                        updateRcptChanels(rcpt_data[j].acc_id, name, rcpt_data[j].amt);
                    }
                }

                
                var kots = resData.kot_instance;

                // Use flatMap to get a single, flat array of all items from all KOTs
                var items = kots.flatMap(kot => kot.item);

                items = items.reverse(); 

                var countRowcnt = 0; //$('#new_kot_wise_details tr').length;
                var html_data = "";
                for (let i = 0; i < items.length; i++) {
                    const itemDeleted = items[i].soft_delete || 0;
                    if (itemDeleted == 0) {
                        var kot_id = items[i].id;
                        var qty_val = items[i].item_qty;
                        var total = parseInt(items[i].item_qty) * parseInt(items[i].item_price);

                        countRowcnt++;

                        if (items[i].sp_inst) {
                            var sp_int = JSON.parse(items[i].sp_inst);
                        } else {
                            var sp_int = "";
                        }

                        console.log("items[i]=====>", items[i])
                        var item_id = items[i].item_id;

                        var delivery_time = 0;
                        var price = items[i].item_price;
                        var item_name = items[i].item_name;
                        var kot_ncv = items[i].kot_ncv;
                        var item_rate = price;
                        
                        const result = all_menu_item_array.find((o) => {
                            return o.id === item_id;
                        });

                        if (price == 0) {
                            if (kot_ncv == 0) {
                                price = result.item_price;
                            }
                        }
                        var item_tax_data = result.item_tax;
                        if (kot_ncv != 0) {
                            item_rate = 0;
                            total = 0;
                        }
                        html_data +=
                            '<tr class="itm' +
                            countRowcnt +
                            " " +
                            (countRowcnt == 1 ? "active" : "") +
                            '">' +
                            '<td class="item_line_tb" scope="row" width="60%">';
                        html_data +=
                            '<input type="hidden" value="' +
                            item_id +
                            '" class="items_names" name="item_id[]">';
                        html_data +=
                            '<input type="hidden" value="' +
                            item_name +
                            '" class="items_names_value" name="items_names_value[]">';
                        html_data +=
                            '<input type="hidden" value="' +
                            price +
                            '" class="item_price" name="price[]">';
                        html_data +=
                            '<input type="hidden" value="' +
                            delivery_time +
                            '" class="delivery_time" name="delivery_time[]">';
                        html_data +=
                            '<input type="hidden" class="item_instruction" name="item_instruction[]" id="item_instruction' +
                            countRowcnt +
                            '" value="'+sp_int+'">';
                        html_data +=
                            '<input type="hidden" class="kot_id" name="kot_id[]" id="kot_id' +
                            countRowcnt +
                            '" value="' +
                            kot_id +
                            '" >';
                        html_data +=
                            '<input type="hidden" class="itm_rncv" name="rncv_arr[]" id="rncv_v' +
                            countRowcnt +
                            '" value="' +
                            kot_ncv +
                            '" >';
                        html_data +=
                            '<input type="hidden" class="itm_tax" name="item_tax_arr[]" id="item_tax' +
                            countRowcnt +
                            "\" value='" +
                            item_tax_data +
                            "' >";

                        html_data +=
                            '<div class="d-flex flex-column">' +
                            '<div class="d-flex align-items-center justify-content-start">' +
                            '<span class="material-icons-outlined primary_500 cp" onclick="delEditKotItem(\'' +
                            countRowcnt +
                            "'," +
                            item_id +
                            ',0)">delete </span>' +
                            '<span class="cp material-icons-outlined sp_int' +
                            countRowcnt +
                            '" onclick="add_sp_inst(\'' +
                            item_name +
                            "','" +
                            countRowcnt +
                            "'," +
                            item_id +
                            ",'" +
                            sp_int +
                            "')\" > edit_note </span></span>" +
                            '<span role="button" style="cursor: pointer;" class="d-flex align-items-center justify-content-start"><span class="body_2 pl-1 text_30_char neutral_600 item_name' +
                            countRowcnt +
                            '" data-toggle="tooltip" data-placement="bottom" title="' + item_name + '" >' +
                            item_name +
                            "</span>" +
                        
                            "</div>" +
                            '<p class="captain_lg primary_500 mt-0 pl-5 spitm' +
                            countRowcnt +
                            '">' +
                            sp_int +
                            "</p>" +
                            "</div>" +
                            "</td>" +
                            '<td class="item_line_tb body_2 neutral_600  text-center align-middle" width="25%" >' +
                            '<div class="d-flex align-items-center justify-content-center">' +
                            '<button id="minus" onclick="minus_qty(' +
                            countRowcnt +
                            ')"><span class="material-icons-round icon_font_16 neutral_500" >remove </span></button>' +
                            '<input type="text"  size="3" class=" item_' +
                            item_id +
                            " input-value line_height_22 items_qtys qty" +
                            countRowcnt +
                            ' text-center" value="' +
                            parseInt(qty_val) +
                            '" readonly  name="qty_add_item[]" onchange="change_qty(\'' + countRowcnt + '\');">' +
                            '<button id="plus" onclick="plus_qty(' +
                            countRowcnt +
                            ')"><span class="material-icons-round icon_font_16 neutral_500">add </span></button></div>' +
                            '<span class="hide" id="price_amount' +
                            countRowcnt +
                            '">' +
                            price +
                            "</span>" +
                            "</td>" +
                            '<td class="item_line_tb" style="text-align: right;" width="15%" ><p class="Subtitle_2 captain_lg neutral_500 mb-0 unitprice' +
                            countRowcnt +
                            '" id="totalamount' +
                            countRowcnt +
                            '" data-row="' +
                            countRowcnt +
                            '">' +
                            parseFloat(item_rate).toFixed(2) +
                            '</p> <p class="total_price neutral_700 mb-0 subtotalprice' +
                            countRowcnt +
                            '" id="totalamount' +
                            countRowcnt +
                            '" data-row="' +
                            countRowcnt +
                            '">' +
                            parseFloat(total).toFixed(2) +
                            "</p></td>" +
                            "</tr>";
                    }
                }

                $("#new_kot_wise_details").append(html_data);

                $("#edit_inv_id").val(invId);
                var final_total = 0;

                $(".pos-order-container .total_price").each(function () {
                    var val = $(this).text();
                    final_total += parseFloat(val);
                });
                calculation_total(final_total, true);
                $(".pos-order-container .create_inv_btn").attr("disabled", false);
            } else {
                clear_all_table();
                console.error("get Invoice time go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
    })
    .catch(err => {
        console.error("get Catch GetInvoiceByTableId time go error",  err)
        Toast.fire({
            icon: "error",
            title: "Server Error! refresh after try"
        });
    })
    .finally(() => {
        window.hideLoading();
    });
}
window.renderEditInvoiceModal = renderEditInvoiceModal;

/* Delete Saved KOT ITEM */
function delEditKotItem(count, item_id, old_kot_id) {

    var check_cls = $('.item_name' + count).hasClass("line_t");

    if (check_cls) {
        $('.item_name' + count).removeClass('kot_tr_none').removeClass('line_t');
        $('.sp_int' + count).removeClass('kot_tr_none');
        $('.minus' + count).removeClass('kot_tr_none');
        $('.plus' + count).removeClass('kot_tr_none');
        $('.qty' + count).val(1);
        let main_price = $('.subtotalprice' + count).html();
        $('#price_amount' + count).html(main_price);
        $('.edit_item_price' + count).val(main_price);
        //cal_item();
    } else {
        $('.item_name' + count).addClass('kot_tr_none').addClass('line_t');
        $('.sp_int' + count).addClass('kot_tr_none');
        $('.minus' + count).addClass('kot_tr_none');
        $('.plus' + count).addClass('kot_tr_none');
        $('.qty' + count).val(0);
        let main_price = $('#price_amount' + count).html();
        $('#price_amount' + count).html('00');
        $('.subtotalprice' + count).html(0);
        $('.edit_item_price' + count).val(0);
        //cal_item();
        $('.subtotalprice' + count).html(main_price);
    }
    let isEditInv = false;
    if(editInvId != 0){
        isEditInv = false; // true
    }
    cal_item(isEditInv);
}
window.delEditKotItem = delEditKotItem;

function updateInvoice(print_value) {

    if(editInvId == 0) return console.err("Invalid Edit Invoice ID!");

    $("#update_inv_btn").attr("disabled", true);
    var cust_name = $("#customer_name").val();
    var cust_mobile = $("#customer_mobile").val();
    var no_of_persons = $("#total_person").val();
    var discountVal = $("#promo_amt_val").val();
    var cust_gst_no = $("#customer_gst").val();
    var inv_tmpl_id = $("#inv_tmpl_id").val();
    var inv_ncv = $("#inv_ncv").val();

    var cust_address = $("#customer_address").val();

    if (!cust_name) {
        cust_name = "-";
    }
    if (!no_of_persons) {
        no_of_persons = 1;
    }
    if (!cust_mobile) {
        cust_mobile = "-";
    }
    if (!discountVal) {
        discountVal = 0;
    }
    if (!cust_address) {
        cust_address = null;
    }

    var qty = $("#new_kot_wise_details .items_qtys");
    var items_names = $("#new_kot_wise_details .items_names");
    var items_names_value = $("#new_kot_wise_details .items_names_value");
    var items_price_value = $("#new_kot_wise_details .item_price");
    var sp_inst = $("#new_kot_wise_details .item_instruction");
    var rncv = $("#new_kot_wise_details .itm_rncv");
    var old_kot_id = $("#new_kot_wise_details .kot_id");

    // receipt data
    var reciept = new Array();
    var resto_acc_id = document.getElementsByName("resto_acc_id[]");
    var rcpt_price = document.getElementsByName("dr_amount[]");
    var receipt_account_row = "";
    var total_receipt_amount = 0;
    for (let index = 0; index < rcpt_price.length; index++) {
        if (rcpt_price[index].value) {
            receipt_account_row = {
                acc_id: parseInt(resto_acc_id[index].value),
                amt: parseFloat(rcpt_price[index].value),
            };
            reciept.push(receipt_account_row);
            total_receipt_amount += parseFloat(rcpt_price[index].value);
        }
    }

    if(config.appModeStatus == 0) {
        
        var old_kot_data = new Array();

        $.each(items_names, function (key, value) {
            value = {
                kot_id: $(old_kot_id[key]).val(),
                item_id: $(items_names[key]).val(),
                item_name: $(items_names_value[key]).val(),
                item_price: $(items_price_value[key]).val(),
                item_qty: $(qty[key]).val(),
                item_disc_type: 0,
                item_disc: 0,
                sp_inst: $(sp_inst[key]).val(),
                kot_ncv: $(rncv[key]).val(),
            };
            old_kot_data.push(value);
        });
        
        var kot_data = old_kot_data; //$.merge(new_kot_data, old_kot_data);
        kot_data = kot_data.reverse();
        
        var url = ApiBasePath + "edit_invoice";
        $.ajax({
            url: url,
            type: "POST",
            data: {
                kot: JSON.stringify(kot_data),
                inv_id: editInvId,
                cust_name: cust_name,
                cust_mobile: cust_mobile,
                cust_add: cust_address,
                no_of_persons: no_of_persons,
                discount: discountVal,
                cust_gst_no: cust_gst_no,
                inv_tmpl_id: inv_tmpl_id,
                inv_ncv: inv_ncv,
                rcpt_data: JSON.stringify(reciept),
                disc_type: DiscType,
                disc_code_id: DiscCodeId,
            },
            dataType: "json",
            success: function (resp) {
                $("#update_inv_btn").attr("disabled", false);
                if (resp.status == 1) {
                    Toast.fire({
                        icon: "success",
                        title: resp.message,
                    });

                    const printerSettingsString = localStorage.getItem('restoPrinterSettings');
                    const printerSettings = printerSettingsString ? JSON.parse(printerSettingsString) : {};

                    if(printerSettings.saved_settings && printerSettings.print_invoice_enabled){
                        PrintInvoice(parseInt(editInvId), true)
                        .then(res => {
                            console.log("Print Successfully PrintInvoice ====> res: ", res)
                            if (res.success) {
                            } else {
                                console.error("PrintInvoice go error",  res.message)
                                Toast.fire({
                                    icon: "error",
                                    title: res.message
                                });
                            }
                        })
                        .catch(err => {
                            console.warn("Error saving KOT: " + err );
                        })
                        .finally(() => {
                            window.hideLoading();
                        });
                    }                    
                    clearPOSModal();
                    $(".sales-inv-container").show();
                    $(".left-pos-container").hide();
                    reset_invoice();
                    callbackfetchSales(); 
                }
            },
            error: function () {},
        });
    } else {
        var kot_order_item = new Array();
        $.each(items_names, function (key, value) {
            if ($(qty[key]).val() > 0) {
                let specialInst = $(sp_inst[key]).val();
                value = {
                    id: parseInt($(old_kot_id[key]).val()),
                    item_id: parseInt($(items_names[key]).val()),
                    item_name: $(items_names_value[key]).val(),
                    item_price: parseFloat($(items_price_value[key]).val()),
                    item_qty: parseInt($(qty[key]).val()),
                    sp_inst: JSON.stringify(specialInst.split(',')),
                    kot_ncv: inv_ncv == 0 ? parseInt($(rncv[key]).val()) : inv_ncv,
                };
                kot_order_item.push(value);
            }
        });
      
        kot_order_item = kot_order_item.reverse();
        const postData = {
            order_details: {
                order_id:      parseInt(editInvId),
                table_id:      0,
                disc_val:      parseFloat(discountVal),
                disc_type:     DiscType,
                disc_type_id:  DiscCodeId,
                inv_ncv:       parseInt(inv_ncv),
                total_rcpt_amount: total_receipt_amount,
                tab_type:      0,
                inv_tmpl_id: inv_tmpl_id,
            },
            cust_details: {
                cust_name:      cust_name,
                cust_mobile:    cust_mobile,
                cust_address:   cust_address,
                no_of_persons:  parseInt(no_of_persons, 10),
                cust_gst_no:    cust_gst_no,
            },
            kot: kot_order_item, // ← direct array
            rcpt_data: reciept, // ← direct array
        };
        console.log("Update Invoice postData:",  postData)
        window.showLoading();
        UpdateInvoice(postData, parseInt(0))
        .then(res => {
            console.log("Save Successfully Updatee Invoice ====> res: ", res)
            $(".create_inv_btn").attr("disabled", false);
            $(".event").removeClass("event_ptr");
            var billingDetails = "";
            if (res.success) {
                Toast.fire({
                    icon: "success",
                    title: res.message,
                });

                clearPOSModal();
                $(".sales-inv-container").show();
                $(".left-pos-container").hide();
                reset_invoice();
                callbackfetchSales(); 
            } else {
                console.error("Update Invoice time go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error Updatig Invoice: " + err );
        })
        .finally(() => {
            window.hideLoading();
        });
    }
}
window.updateInvoice = updateInvoice;

function updateRcptChanels(id, acc_name, amt) {
    var html_data = "";
    if (amt > 0) {
        amt = amt;
    } else {
        amt = "";
    }

    if ($("#amount" + id).length == 0) {
        //$(".rcpt_id" + id).addClass("active");

        html_data +='<div class="row m-0 receipt_row" id="rcpt_ch_row_id_'+id+'">'+
            '<div class="col-auto px-0"> <span class="material-icons-outlined primary_500 line_height_36 cp" onclick="delete_rcpt_ch_row('+id+',\'receipt_total_amt\',\'rcpt_rmg_amt\',0)">   delete</span></div>'+
            '<div class="col pr-0 pl-2"> <p class="subtitle_2 neutral_700 line_height_36">'+acc_name+'</p></div>'+
            '<div class="col pr-0 pl-2">'+
                '<input type="hidden"  name="resto_acc_id[]"  class=""  value="'+id+'" autocomplete="off">'+
                '<input type="text" class="form-control input_box_custom text-right rcpt_ch_amt_sum decimal-validation" data-id="'+id+'" name="dr_amount[]" value="'+amt+'" placeholder="Amount" onfocus="remove_rch_amt('+id+',0,this)" id="amount'+id+'">'+
            '</div>'+
        '</div>';
        $("#rcpt_ch_body").append(html_data);
        $(".rcpt_id"+id).addClass("active");
        $("#rcpt_channel_id" + id).parent("label").find('.amount-rc').html("₹"+amt);
        $("#rcpt_channel_id" + id).prop("checked", true);
        var total_price = document.getElementsByName("dr_amount[]");

        var sum = 0;
        for (let index = 0; index < total_price.length; index++) {
            sum += parseInt(total_price[index].value);
        }

        var main_amount = $("#receipt_total_amt").html();

        if (sum <= main_amount) {
            amt = parseInt(main_amount) - sum;
        }

        $("#rcpt_rmg_amt").html(parseFloat(amt).toFixed(2));
    } else {
        Toast.fire({
            icon: "error",
            title: "this record already exists.",
        });
    }
}
window.updateRcptChanels = updateRcptChanels;

function display_all_rcpt_channel() {
    if (localStorage.getItem("receiptChannels")) {
        var rcpt_html = "";
        const rcpt_channel_json_string = localStorage.getItem("receiptChannels");

        try {
            const rcpt_channels = JSON.parse(rcpt_channel_json_string);

            if (Array.isArray(rcpt_channels)) {
                for (let index = 0; index < rcpt_channels.length; index++) {
                    if (rcpt_channels[index].is_show == 1) {
                        const rcptId = rcpt_channels[index].id;
                        const rcptName = rcpt_channels[index].rcpt_ch;
                        rcpt_html += `<label class="radio-container" for="rcpt_channel_id${rcptId}">
                                    <input type="radio" class="rcpt_rdo" name="rcpt_rdo${rcptId}" data-rcpt_check="0" onclick="add_single_channel(${rcptId},'${rcptName}')" id="rcpt_channel_id${rcptId}">
                                    <span class="custom-radio">${rcptName}<p class="amount-rc"></p></span>
                                </label>`;
                    }
                }
                $("#q_payment_rcpt").html(rcpt_html);
            } else {
                console.error("Data retrieved from localStorage is not an array:", rcpt_channels);
            }
        } catch (e) {
            console.error("Failed to parse receiptChannels from localStorage:", e);
        }
    } else {
        console.log("Receipt Channel not found in localStorage.");
    }
}


function display_all_rcpt_channel_modal(){
    
    if(localStorage.getItem('receiptChannels')){
            
        var rcpt =  JSON.parse(localStorage.getItem('receiptChannels'));        
        var html_rcpt='';
        for (let i = 0; i < rcpt.length; i++) {     
            if(rcpt[i].is_show == 1){
                html_rcpt +='<div class="w-100 cp receipt_box p-2 rcpt_id'+rcpt[i].id+'" onclick="add_rcpt_ch('+rcpt[i].id+',\''+rcpt[i].rcpt_ch+'\')">'+ 
                    '<p class="subtitle_2 neutral_700 text_1_line_overflow">'+rcpt[i].rcpt_ch+'</p>'+
                '</div>';
            }
        }
        $('#rcpt_ch_sl_box').html(html_rcpt);
    }else{
        console.log('Receipt Channel not load');
    }   
    
}


function cal_receipt_total() {
    var total_amt = $('#grand_total').val();
    $('#receipt_total_amt').html(parseFloat(total_amt).toFixed(2));
    $('#rcpt_rmg_amt').html(parseFloat(total_amt).toFixed(2));
    var cust_name = $('#customer_name').val();
    if (cust_name != '') {
        $('#rcpt_cust_name').text(cust_name);
    }
    var name = $("#tab_type_sel_id").val();
    var table_room = $('#room_dine_select').val();
    $('#tab_type_val').html(name);
    $('#tab_type_no').html(table_room);
    const today_date = new Date();
    $('#date_val').html(date_formate_invoice(today_date))
    $('#time_val').html(get_current_time(today_date));
}

function open_modal_rcpt_modal() {

    $('#multipayment_model').modal({
        backdrop: 'static',
    });

    display_all_rcpt_channel_modal();
    cal_receipt_total();
}
window.open_modal_rcpt_modal = open_modal_rcpt_modal;

function add_single_channel(id, name, isFull = null) {
    const radioButton = $("#rcpt_channel_id" + id);
    const dataRcptCheck = radioButton.attr("data-rcpt_check");

    if (radioButton.is(":checked") && dataRcptCheck === "1") {
        radioButton.prop("checked", false).attr("data-rcpt_check", "0");
        $("#rcpt_ch_body").empty();
        radioButton.closest('.radio-container').find('.amount-rc').html("₹" + 0);
    } else {
        $(".rcpt_rdo").prop("checked", false).attr("data-rcpt_check", "0");
        radioButton.prop("checked", true).attr("data-rcpt_check", "1");
        $(".receipt_box").removeClass("active");
        $("#rcpt_ch_body").empty();
        const amt = $("#grand_total").val();
        add_rcpt_ch(id, name, amt);
    }
}
window.add_single_channel = add_single_channel;

// Function to add receipt channel with initial amount

function add_rcpt_ch(id, acc_name, amt) {

    var html_data = '';
    if (amt > 0) {
        amt = amt
    } else {
        amt = ""
    }

    if ($("#amount" + id).length == 0) {

        $(".rcpt_id" + id).addClass('active');
        var total_price = document.getElementsByName("dr_amount[]");
        var sum = 0;
        for (let index = 0; index < total_price.length; index++) {
            sum += parseInt(total_price[index].value);
        }

        //console.log("sum", sum);
        var main_amount = $('#receipt_total_amt').html();

        if (sum <= main_amount) {
            amt = parseInt(main_amount) - sum;
        }
        $('#rcpt_rmg_amt').html('0.00');

        html_data +='<div class="row m-0 receipt_row" id="rcpt_ch_row_id_'+id+'">'+
                '<div class="col-auto px-0"> <span class="material-icons-outlined primary_500 line_height_36 cp" onclick="delete_rcpt_ch_row('+id+',\'receipt_total_amt\',\'rcpt_rmg_amt\',0)">   delete</span></div>'+
                '<div class="col pr-0 pl-2"> <p class="subtitle_2 neutral_700 line_height_36">'+acc_name+'</p></div>'+
                '<div class="col pr-0 pl-2">'+
                    '<input type="hidden"  name="resto_acc_id[]"  class=""  value="'+id+'" autocomplete="off">'+
                    '<input type="text" class="form-control input_box_custom text-right rcpt_ch_amt_sum decimal-validation" data-id="'+id+'" name="dr_amount[]" value="'+amt+'" placeholder="Amount" onfocus="remove_rch_amt('+id+',0,this)" id="amount'+id+'">'+
                '</div>'+
            '</div>';
         $('#rcpt_ch_body').append(html_data);

        $("#rcpt_channel_id" + id).parent("label").find('.amount-rc').html("₹"+amt);
        $("#rcpt_channel_id" + id).prop("checked", true);
        var val = $("#amount" + id).val();
        $("#amount" + id).removeAttr('value').attr('value', val).focus();

    } else {

        Toast.fire({
            icon: 'error',
            title: 'this record already exists.'
        });
    }

}
window.add_rcpt_ch = add_rcpt_ch;


function delete_rcpt_ch_row(id, amount_name, re_amount, flag) {
    var main_amount = $('#' + amount_name).html();
    if (flag == 0) {
        $('#rcpt_ch_row_id_' + id).remove();
        $('.rcpt_id' + id).removeClass('active');
        $("#rcpt_channel_id" + id).parent("label").find('.amount-rc').html("₹"+0);
        $("#rcpt_channel_id" + id).prop("checked", false);
    }
    const tot = get_amount_sum(flag);
    var remaining_amt_val = main_amount - tot;
    $('#' + re_amount).html(parseFloat(remaining_amt_val).toFixed(2));
}
window.delete_rcpt_ch_row = delete_rcpt_ch_row;

function remove_rch_amt(val,status,obj){

    var len = obj.value.length;
    // Mostly for Web Browsers
    if (obj.setSelectionRange) {
        obj.focus();
        obj.setSelectionRange(len, len);
    } else if (obj.createTextRange) {
        var t = obj.createTextRange();
        t.collapse(true);
        t.moveEnd('character', len);
        t.moveStart('character', len);
        t.select();
    }
    if(status == 0){
        $('#rcpt_rmg_amt'+val).val('');
    }else{
        $('#p_amount'+val).val('');
    }
}
window.remove_rch_amt = remove_rch_amt;

$(document).on("keyup", ".rcpt_ch_amt_sum", function (e) {
    var keyCode = e.which ? e.which : e.keyCode
    
    if (!( (keyCode >= 48 && keyCode <= 57) || (keyCode >= 96 && keyCode <= 105) || keyCode == 8 )  ) {
        return false;
    }else {   
        
        var val = $(this).val();
        var tot = get_amount_sum(0);
       
        var main_amount = $('#receipt_total_amt').html();
        //console.log('tot',tot);
        
        if(tot <= parseFloat(main_amount)){

            var remaining_amt_val= main_amount - tot    
            $('#rcpt_rmg_amt').html(parseFloat(remaining_amt_val).toFixed(2));
        
        }else{
            
            Toast.fire({
                icon: 'error',
                title: 'Receipt amount is more than Invoice amount.'
            });
            
            var remaining_amt_val= 0;
            $('#rcpt_rmg_amt').html(parseFloat(remaining_amt_val).toFixed(2));
                   
        }
        const rcptID = $(this).data('id');
        $("#rcpt_channel_id" + rcptID).parent("label").find('.amount-rc').html("₹"+val);
        
        //var val = $(this).val();
        
    }
});

function reset_new_kot_details() {
    //console.log("reset_new_kot_details");
    $("#new_kot_wise_details").html("");
    $("#total_inv_amount").html("0.00");
    $("#total_inv_disc").html("0.00");
    $("#total_inv_pct").val("0.00");
    $("#total_b_tax").html("0.00");
    $("#take_sgst_val").html("0.00");
    $("#take_cgst_val").html("0.00");
    $(".grand_total").html("0.00");
    $("#grand_total").val("0.00");
    $("input[name='dr_amount[]']").val(0.00);
    $('#receipt_total_amt').html("0.00");
    $("#main_table_header").addClass("hide");
    $(".selectUnselectItem div").removeClass("select_item");
    $("#kot_wise_table").html("");
    $("#customer_name").val("");
    $("#customer_mobile").val("");
    $("#customer_address").val("");
    $("#total_person").val("1");
    $("#customer_gst").val("");
    $(".new-inv").removeClass("hide");
    $(".edit-inv").addClass("hide");
    editInvId = 0;
    localStorage.getItem("restoPrinterSettings")
}

function add_kot_header() {
    console.log("add kot header");
    let html_data = "";
    html_data +=
        "<tr>" +
        '<th scope="row" colspan="2" class="Kot_header">' +
        '<svg class="checkbox-symbol">' +
        '<symbol id="check" viewbox="0 0 12 10">' +
        '<polyline points="1.5 6 4.5 9 10.5 1" stroke-linecap="round" stroke-linejoin="round" stroke-width="2"></polyline>' +
        "</symbol>" +
        "</svg>" +
        '<input class="checkbox-input" id="apples" type="checkbox" />' +
        '<label class="checkbox subtitle_2 neutral_700" for="apples">' +
        "<span>" +
        '<svg width="12px" height="10px">' +
        '<use xlink:href="#check"></use>' +
        "</svg>" +
        "</span>" +
        "<span>New KOT (SRS)</span>" +
        "</label>" +
        "</th>" +
        '<th class="Kot_header text-right"></th>' +
        "</tr>";

    //$('#new_kot_wise_details').html(html_data);
}

function get_df_menu(ptId, defaultAll) {
    var category_item = null;
    var menuFromLocalStorage = localStorage.getItem("menus");
    if(menuFromLocalStorage){
        category_item = JSON.parse(menuFromLocalStorage);
        renderMenu(category_item, ptId, defaultAll); 
    }
}

function renderMenu(category_item, ptId, defaultAll) {
    let allCategoryHtml = '';
    let allItemHtml = '';
    all_menu_item_array = [];

    allCategoryHtml += `
        <div class="w-100 cat_box active p-2 cp all" value="0" onclick="filterSelection('all')">
            <p class="subtitle_2 text_1_line_overflow">All</p>
        </div>
    `;

    for (const category of category_item) {
        const items = category.items;

        if (items.length > 0) {
            const categoryClass = `classItem${category.item_cat_id}`;

            allCategoryHtml += `
                <div class="w-100 cat_box p-2 cp ${categoryClass}" value="${category.item_cat_id}" 
                     onclick="filterSelection('${categoryClass}')">
                    <p class="subtitle_2 text_1_line_overflow">${category.category_name}</p>
                    ${category.item_cat_id === -1 ? '<span class="material-icons-outlined ml-1 line_height_24" style="font-size:20px;">star</span>' : ''}
                </div>
            `;

            for (const item of items) {
                let itemPrice = item.pt_prices[0];
                if (ptId !== undefined && item.pt_prices[ptId] !== undefined) {
                    itemPrice = item.pt_prices[ptId];
                } else if (Object.keys(item.pt_prices).length > 0) {

                    itemPrice = item.pt_prices[0];
                } else {
                    console.error("Not found item price using price template.",item.id, ptId);
                    itemPrice = 0;
                }
                
                item.item_price = itemPrice;
                all_menu_item_array.push(item);

                const vegNonVegIcon = item.is_nonveg === 0 ?
                    `<svg class="mr-1" width="14" height="14" viewBox="0 0 13 13" fill="none" xmlns="http://www.w3.org/2000/svg" style="min-width: 14px;">
                        <rect x="0.472497" y="0.472497" width="11.3399" height="11.3399" fill="white" stroke="#2A9007" stroke-width="0.944995"/>
                        <circle cx="6.14244" cy="6.14244" r="3.30748" fill="#2A9007"/>
                    </svg>` :
                    `<svg class="mr-1" width="14" height="14" viewBox="0 0 13 13" fill="none" xmlns="http://www.w3.org/2000/svg" style="min-width: 14px;">
                        <rect x="0.472497" y="0.472497" width="11.3399" height="11.3399" fill="white" stroke="#BF1E2E" stroke-width="0.944995"/>
                        <path d="M6.5 3L10 9H3L6.5 3Z" fill="#BF1E2E"/>
                    </svg>`;

                allItemHtml += `
                    <div onclick="addKotItem(${item.id})" class="${category.item_cat_id != -1 ? `card_view` : ''} ${item.is_na == 1 ? `item_na` : ''} col-12 pl-1 pr-1 cp filterCatDiv ${categoryClass} item_id${item.id}">
                        <div class="item_box">
                            <p class="subtitle_2 neutral_600 text_1_line_overflow name" data-toggle="tooltip" data-placement="left" title="${item.item_name}">
                                ${vegNonVegIcon}${item.item_name} <span class="hide">${item.item_short_name}</span>
                            </p>
                            <p class="subtitle_2 neutral_600">₹${itemPrice}</p>
                        </div>
                    </div>
                `;
            }
        }
    }

    $('#all_category').html(allCategoryHtml);
    $('#all_category_items').html(allItemHtml);
    $('#all_category_items').addClass("loaded");

    if (defaultAll) {
        filterSelection('all');
    }
}

//filer category wise item and serch item name or short code
function filterSelection(className) {


    $('.cat_box').removeClass('active');
    $('.cat_box.' + className).addClass('active');

    if (className == "all") {
        $('.filterCatDiv').addClass('show');
        $('.filterCatDiv.classItem-1').removeClass('show');
    } else {
        $('.filterCatDiv').removeClass('show');
        $('.filterCatDiv.' + className).addClass('show');
    }
}

window.filterSelection = filterSelection;
window.addKotItem     = addKotItem;

$(document).on('focus','.search_items', function() {
    filterSelection('all')
});

$(document).on('click','.close_btn', function() {
    $('.search_items').val('');

    var $cards = $('.card_view');
    $cards.each(function(i, card) {
        var $card = $(card);
        $card.show();
    });
    $('.close_btn').addClass('hide');
});

//$('.search_items').on('input', function() {
$(document).on('input', '.search_items',  function() {

    var thisval = $(this).val();
    if (thisval.length == 0) {
        $('.close_btn').addClass('hide');
        var $cards = $('.card_view');
        $cards.each(function(i, card) {
            var $card = $(card);
            $card.show();
        });
        return false
    } else {
        $('.close_btn').removeClass('hide');
    }
    var $this = $(this);

    var $cards = $('.card_view');

    $cards.each(function(i, card) {
        var $card = $(card);
        var name = $card.find('.name').first();
        name = name.text().toLowerCase();

        if (name.indexOf($this.val().toLowerCase()) !== -1) {
            $card.show();
        } else {
            $card.hide();
        }
    });
});

function submitKot(printVal = 0) {
    console.log("Submit KOT ===>", printVal);

    if(printVal == 1) {
        const printerSettingsString = localStorage.getItem('restoPrinterSettings');
        const printerSettings = printerSettingsString ? JSON.parse(printerSettingsString) : {};

        if(!printerSettings.saved_settings){
            $("#printer_box_dialog").modal("show");
            after_save_call_function = "submitKot|" + printVal;
            return false;
        }
    }

    var qty = $(".items_qtys");
    var items_names = $(".items_names");
    var items_names_value = $(".items_names_value");
    var items_price_value = $(".item_price");
    var sp_inst = $(".item_instruction");
    var rncv = $(".itm_rncv");
    var kot_order_item = new Array();

    var cust_name = $("#customer_name").val();
    var cust_mobile = $("#customer_mobile").val();
    var cust_address = $("#customer_address").val() || "";
    var no_of_persons = $("#total_person").val() || 1;
    var cust_gst_no = $("#customer_gst").val();
    //var discount = $("#total_inv_disc").html();
    var discount = $("#promo_amt_val").val();

    if (items_names.length > 0) {
        let preOrderId = "";
        if (preOrderIds.length > 0) {
            preOrderId = JSON.stringify(preOrderIds);
        }

        if (!cust_name) {
            cust_name = "";
        }
        if (!no_of_persons) {
            no_of_persons = 1;
        }
        if (!cust_mobile) {
            cust_mobile = "-";
        }
        if (!discount) {
            discount = 0;
        }
        $("#submit_kot_btn").attr("disabled", true);
        $("#submit_kot_btn2").attr("disabled", true);

        var i = 0;

        
        $.each(items_names, function (key, value) {
            let specialInst = $(sp_inst[key]).val();
            value = {
                item_id: parseInt($(items_names[key]).val()),
                item_name: $(items_names_value[key]).val(),
                item_price: parseFloat($(items_price_value[key]).val()),
                item_qty: parseInt($(qty[key]).val()),
                sp_inst: JSON.stringify(specialInst.split(',')),
                kot_ncv: parseInt($(rncv[key]).val()),
            };
            kot_order_item.push(value);
            i++;
        });

      
        kot_order_item = kot_order_item.reverse();
        const postData = {
            order_details: {
                order_id:    GlobalRunningOrderId,
                table_id:    selectedTableId,
                tab_type:    GlobalTabType,
                pre_order_id:  preOrderId
            },
            cust_details: {
                cust_name:      cust_name,
                cust_mobile:    cust_mobile,
                cust_address:   cust_address,
                no_of_persons:  parseInt(no_of_persons, 10),
                cust_gst_no:    cust_gst_no,
            },
            kot: kot_order_item, // ← direct array
        };
        
        console.log("Submit Kot postData:",  postData)
        SubmitKot(postData, printVal)
        .then(res => {
            console.log("Save Successfully SUmit Kot ====> res: ", res)
            $(".create_inv_btn").attr("disabled", false);
            $(".event").removeClass("event_ptr");
            var billingDetails = "";
            if (res.success) {
                //clear all kot item
                clear_all_kot();

                Toast.fire({
                    icon: "success",
                    title: res.message,
                });

                var kot_inst = res.data.kot_instance_id;

                if(preOrderIds.length > 0){
                    IgnorePreOrderIds = IgnorePreOrderIds.concat(preOrderIds);
                    localStorage.setItem("IgnorePreOrderIds", IgnorePreOrderIds);
                }
                //back to home screen when kot submit
                hidePOSOrderScreen();
            } else {
                console.error("Submit kot time go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error saving KOT: " + err );
        })
        .finally(() => {
            $("#submit_kot_btn, #submit_kot_btn2").prop("disabled", false);
        });

    } else {
        Toast.fire({
            icon: "error",
            title: "Please select atleast one item.",
        });
    }
}

window.submitKot = submitKot;


function clear_all_kot() {
    $("#new_kot_wise_details").html("");
    $("#main_table_header").addClass("hide");
    $(".selectUnselectItem div").removeClass("select_item");
    $("#o_d_amt").val(0);
    $("#rncv_id").val(0);
    $("#rncv_2").removeClass();
    $("#rncv_3").removeClass();    
    //preOrderIds = [];
}

function clear_all_table() {
    clear_all_kot();
    reset_new_kot_details();
    back_home_screen();
}

function hidePOSOrderScreen(){   
    ClearAllUIStates();
    back_home_screen();
}
window.hidePOSOrderScreen = hidePOSOrderScreen;

function back_home_screen() {
    console.log("back_home_screen");
    $("#table_details").removeClass("hide");
    fetchTables();
    preOrderIds = [];
    item_count_on_box = 0;
    editKotId = editKotIndex = editKotInstanceId = 0;
    if(GlobalTabType == 1 && GlobalOrderType == 1){
        $(".dine-in-btn").removeClass("hide");
    } else {
        $(".dine-in-btn").addClass("hide");
    }
    //$("#posOrderModal").modal('hide');
    clearPOSModal();
    $(".sales-inv-container").hide();
    $(".left-pos-container").show();
    $(".open_invoice_detail_box").addClass('hide');
    $(".up_box_show").removeClass('hide');
}
window.back_home_screen = back_home_screen

function getKotDetails(tableId) {
    if (GlobalOrderType != 1 && GlobalOrderType != 3 ) {
        console.error("Tabe OrderType is not Multi Kot Thats not fetch");
    }
    console.log("Posdata : ", tableId)
    GetInvoiceByTableId(tableId)
    .then(res => {
        console.log("Fetch Invoice Details ====> res: ", res)
        if (res.success) {
            renderKotDetails(res.data);
            //$("#posOrderModal").modal("show");
            /* $(".left-pos-container").hide();
            $(".sales-inv-container").hide();
            $(".pos-order-container").show(); */
            ShowPOSOrderScreen();
            $(".kot_box_content").scrollTop(0);
        } else {
            clear_all_table();
            console.error("get Invoice time go error",  res.message)
            Toast.fire({
                icon: "error",
                title: res.message
            });
        }
    })
    .catch(err => {
        console.warn("Error GetInvoiceByTableId: " + err );
    })
    .finally(() => {
        $("#submit_kot_btn, #submit_kot_btn2").prop("disabled", false);
    });

}

function clearPOSModal(){
    //$("#posOrderModal").modal("hide");
    $(".pos-order-container").hide();
    $("#rcpt_ch_body").html(""); 
    resetPromoCode();     
}
window.clearPOSModal = clearPOSModal;

function resetPromoCode(){
    $("#cust_disc_id").prop("checked", true);
    $("#cust_disc_1").prop("checked", true);
    $("#promo_amt_val").val(0);    
    $("#total_inv_pct").val(0);
    $("#total_inv_disc").html(0);
    change_coupon_code_custom();  
}
window.resetPromoCode = resetPromoCode;

function renderKotDetails(orderData) {
    var html_kot_data = "";

    const invData = orderData.invoice_details;
    const kotData = orderData.kot_instance;

    //set running order
    GlobalRunningOrderId = invData.id;
    var cust_name = invData.cust_name;
    if (cust_name == null) {
        cust_name = "";
    }

    var cust_mobile = invData.cust_mobile;
    if (
        cust_mobile == null ||
        cust_mobile == "xxxxxxxxxx" ||
        cust_mobile == "xxxxx-xxxxx" ||
        cust_mobile == "-"
    ) {
        cust_mobile = "";
    }

    var no_of_persons = invData.no_of_ppl;
    if (no_of_persons == null) {
        no_of_persons = "1";
    }

    var disc_percentage = invData.disc_percentage;
    if (disc_percentage == null) {
        disc_percentage = "";
    }

    var cust_gst_no = invData.cust_gst_no;
    if (cust_gst_no == null) {
        cust_gst_no = "";
    }

    var cust_add = invData.cust_add;
    if (cust_add == null) {
        cust_add = "";
    }

    
    $("#customer_name").val(cust_name);
    $("#customer_mobile").val(cust_mobile);
    $("#total_person").val(no_of_persons);
    $("#customer_gst").val(cust_gst_no);
    $("#customer_address").val(cust_add);

    const kotids = [];
    var estimated_amount = 0;
    var count = 1;
    var j = kotData.length;
    var all_delete_instance = new Array();
    var mnt = 0;

    var item_index = 0;
    let g_date = new Date();
    //kotData = kotData.reverse();
    //console.log("kotData", kotData.length, kotData);
    for (let i = kotData.length - 1; i >= 0; i--) {
        let single_kot_instance = kotData[i];
        console.log("single_kot_instance", single_kot_instance);

        var f = 1;
        var kot_instance_id = single_kot_instance.kot_instance_id;
        var order_table_index = invData.id + "_" + invData.table_id + "_" + j;
        var temp_kot_instance_hide = 0;

        if (i == 0) {
            mnt = mnt_diff(g_date, single_kot_instance.created_at);
        }

        const kot_mnt = mnt_diff(g_date, single_kot_instance.created_at);
        const kot_time = get_current_time(single_kot_instance.created_at);

        html_kot_data +=
            '<table class="table mb-0 table_hide' +
            i +
            '" id="kot_table_id' +
            i +
            '">';
        
        let dropdownHtml = `<div class="btn-group ml-2 float-right" id="right_drp_menu${i}">
            <button class="btn kot-action-btn mr-2" data-toggle="tooltip" data-placement="top" title="Delete KOT" onclick="open_delete_kot(${ invData.table_id},${invData.id},'${single_kot_instance.id}',${j})">
                <span class="material-icons">delete_outline</span>
            </button>
            <button class="btn kot-action-btn mr-2" data-toggle="tooltip" data-placement="top" title="Move KOT" onclick="openMoveKotModal(${invData.table_id},${invData.id},'${kot_instance_id}')">
                <span class="material-icons">move_up</span>
            </button>
            <button class="btn kot-action-btn mr-2" data-toggle="tooltip" data-placement="top" title="Print KOT" data-kid="${single_kot_instance.id}" data-ki="${kot_instance_id}"  data-gsn="${single_kot_instance.short_name}" data-koi=\'${JSON.stringify(single_kot_instance.item)}\'  onclick="clk_kot_print(this)">
                <span class="material-icons">print</span>
            </button>
            <button class="btn kot-action-btn" data-toggle="tooltip" data-placement="top" title="Edit KOT" onclick="edit_kot(${single_kot_instance.id},${i},'${kot_instance_id}')">
                <span class="material-icons-outlined">edit</span>
            </button>
        </div>`;

        html_kot_data +=
            "<thead><tr>" +
            '<th scope="row" colspan="3" class="Kot_header" id="Kot_header' +
            i +
            '">' +
            '<label class="kot_lable' +
            i +
            ' subtitle_2 line_height_32 float-left fw600 mr-2" >' +
            "<span>KOT " +
            j +
            " (" +
            single_kot_instance.short_name +
            ")</span>" +
            "</label>" +
            '<div class="d-inline">' +
            '<div class="btn-group float-right ml-2 d-inline-block">' +
            '<button class="white_outline_btn d-inline  btn btn-sm hide mr-2 clk-kot-cancel" onclick="cancel_edit_kot(' +
            i +
            "," +
            invData.table_id +
            ')">Cancel</button>' +
            '<button type="button" id="" data-print_value="1" class="btn btn-danger d-inline primary_btn primary_btn_small border_none btn btn-sm hide update_kot clk-kot-save">Save & Print</button>' +
            '<button type="button" class="btn btn-danger d-inline primary_btn primary_btn_small border_none btn btn-sm dropdown-toggle dropdown-toggle-split hide " data-toggle="dropdown" aria-haspopup="true" aria-expanded="false">' +
            '<span class="sr-only">Toggle Dropdown</span>' +
            "</button>" +
            '<div class="dropdown-menu ">' +
            '<a class="dropdown-item clk-kot-save-prn" href="javascript:void(0);" onclick="updateKot(1)">Save & Print</a>' +
            '<a class="dropdown-item" href="javascript:void(0)" onclick="updateKot(2)">Save </a>' +
            "</div>" +
            "</div>" +
            dropdownHtml +
            '<div class="d-inline float-left kot_time kot_time' +
            i +
            '"><span class="material-icons-outlined icon_font_16 mr-1 line_height_32 align-middle">schedule</span><span class="captain_lg line_height_32">' +
            kot_time +
            '</span> <span class="captain_lg line_height_32">(' +
            kot_mnt +
            " min)</span></div>" +
            "</div>" +
            "</th>" +
            "</tr></thead>";

        html_kot_data += '<tbody id="kot_table_body' + i + '">';
        const items = single_kot_instance.item; //JSON.parse(single_kot_instance.item);
        items.item = items.reverse();
        for (let k = 0; k < items.length; k++) {
            item_index++;
            var increment = item_index;

            const itemDeleted = items[k].soft_delete || 0;
            if (itemDeleted == 0) {
                temp_kot_instance_hide = 1;
                let total_amount =
                    parseFloat(items[k].qty) *
                    parseFloat(items[k].price);
                estimated_amount =
                    parseFloat(estimated_amount) + parseFloat(total_amount);
                let sp_inst = "";

                if (items[k].sp_inst != "") {
                    sp_inst = JSON.parse(items[k].sp_inst);
                }
                var kot_id = items[k].id;
                var item_id = items[k].item_id;
                var item_name = items[k].item_name;
                var price = items[k].item_price;
                var delivery_time = items[k].delivery_time;
                var qty = parseInt(items[k].item_qty);
                var total = price * qty;
                var kot_ncv = items[k].kot_ncv;
                const result = all_menu_item_array.find((o) => {
                    return o.id === item_id;
                });
                if (price == 0) {
                    if (kot_ncv == 0) {
                        price = result.item_price;
                    }
                }
                var item_tax_data = result.item_tax;
                var item_rate = price;
                if (kot_ncv != 0) {
                    item_rate = 0;
                    total = 0;
                }

                html_kot_data +=
                    '<tr class="border_b itm' +
                    increment +
                    '">' +
                    '<td class="item_line_tb align-middle" scope="row" width="60%">' +
                    '<div class="d-flex flex-column">' +
                    '<div class="d-flex align-items-center justify-content-start">' +
                    '<span class="material-icons-outlined primary_500 cp hide" onclick="delSavedKotItem(\'' +
                    increment +
                    "'," +
                    item_id +
                    ',0)">delete </span>' +
                      '<span class="material-icons-outlined  kot_select hide cp sp_int' +
                    increment +
                    '" onclick="add_sp_inst(\'' +
                    item_name +
                    "','" +
                    increment +
                    "'," +
                    item_id +
                    ",'" +
                    sp_inst +
                    "')\" > edit_note </span>" +
                    '<span role="button" style="cursor: pointer;" class="d-flex align-items-center justify-content-start">' +
                    '<span class="body_2 neutral_600 text_30_char item_name' +
                    increment +
                    '" data-toggle="tooltip" data-placement="bottom" title="' + items[k].item_name + '">' +
                    items[k].item_name +
                    "</span></span>" +
                    `${ items[k].isd != 0 ? `<span class="material-icons-outlined material-icons-sm primary_500 chk-isd ml-1">check_circle</span>` : ``}`+
                    "</div>" +
                    '<p class="captain_lg primary_500 mt-1 spitmtxt spitm' +
                    increment +
                    '">' +
                    sp_inst +
                    "</p>" +
                    "</div>";
                html_kot_data +=
                    '<input type="hidden" value="' +
                    kot_id +
                    '" class="edit_kot_id" name="edit_kot_id[]">';
                html_kot_data +=
                    '<input type="hidden" value="' +
                    item_id +
                    '" class="edit_items_names" name="edit_item_id[]">';
                html_kot_data +=
                    '<input type="hidden" value="' +
                    item_name +
                    '" class="edit_items_names_value" name="edit_items_names_value[]">';
                html_kot_data +=
                    '<input type="hidden" value="' +
                    price +
                    '" class="edit_item_price edit_item_price' +
                    increment +
                    '" name="price[]">';
                html_kot_data +=
                    '<input type="hidden" value="' +
                    delivery_time +
                    '" class="edit_delivery_time" name="edit_delivery_time[]">';
                html_kot_data +=
                    '<input type="hidden" class="edit_item_instruction" name="edit_item_instruction[]" id="item_instruction' +
                    increment +
                    '" value="' +
                    sp_inst +
                    '">';
                html_kot_data +=
                    '<input type="hidden" class="edit_itm_rncv" name="rncv_arr[]" id="rncv_v' +
                    increment +
                    '" value="' +
                    kot_ncv +
                    '" >';
                html_kot_data +=
                    '<input type="hidden" class="edit_itm_tax" name="item_tax_arr[]" id="item_tax' +
                    increment +
                    "\" value='" +
                    item_tax_data +
                    "' >";

                html_kot_data +=
                    "</td>" +
                    '<td class="item_line_tb body_2 neutral_600 text-center align-middle" width="25%" style="vertical-align: middle;">' +
                    '<div class="d-flex align-items-center justify-content-center">' +

                    '<button id="minus" class="kot_select hide minus' +
                    increment +
                    '" onclick="minus_qty(\'' +
                    increment +
                    '\')"><span class="material-icons-round icon_font_16 neutral_500 " >remove </span></button>' +
                    '<input type="text" size="3" class="hide item_' +
                    item_id +
                    " input-value  line_height_22 edit_items_qtys qty" +
                    increment +
                    ' text-center" value="' +
                    qty +
                    '" name="qty_add_item[]" onchange="change_qty(\'' +
                    increment +
                    "');\">" +
                    '<button id="plus" class="kot_select hide plus' +
                    increment +
                    '" onclick="plus_qty(\'' +
                    increment +
                    '\')"><span class="material-icons-round icon_font_16 neutral_500 ">add </span></button></div>' +
                    '<span class="nprice"  id="dqty_' +
                    increment +
                    '">' +
                    qty +
                    "</span>" +
                    '<span class="nprice px-2">x</span>' +
                    '<span class="nprice"  id="price_amount' +
                    increment +
                    '">' +
                    price +
                    "</span>" +
                    "</td>" +
                    '<td class="item_line_tb align-middle" style="text-align: right;" width="15%" > <p name="totalamount[]" class="hide captain_lg neutral_500 mb-0 unitprice' +
                    increment +
                    '" id="totalamount' +
                    increment +
                    '" data-row="' +
                    increment +
                    '">' +
                    parseFloat(item_rate).toFixed(2) +
                    '</p><p name="totalamount[]" class="total_price  Subtitle_2 neutral_700 mb-0 subtotalprice' +
                    increment +
                    '" id="totalamount' +
                    increment +
                    '" data-row="' +
                    increment +
                    '">' +
                    parseFloat(total).toFixed(2) +
                    "</p></td>" +
                    "</tr>";

                f++;
                kotids[count] = items[k].id;
                count++;
            }
        }
        item_count_on_box = item_index;
        html_kot_data += "</tbody> </table>";

        if (temp_kot_instance_hide == 0) {
            all_delete_instance.push(i);
        }
        j--;

        $("#order_timer_id").html(mnt);
    }
    $("#kot_wise_table").html(html_kot_data);
    if (all_delete_instance.length >= 1) {
        for (let j = 0; j < all_delete_instance.length; j++) {
            $(".table_hide" + all_delete_instance[j]).addClass("hide");
        }
    }
    cal_item();
}


function edit_kot(edit_kot_id, last_index, instance_id) {
    $("#rncv_3").removeClass("hide");
    //reset clear_main_kot
    clear_all_kot();

    editKotId = edit_kot_id;
    editKotIndex = last_index;
    editKotInstanceId = instance_id;

    $("#kot_table_id" + last_index)
        .find("*")
        .removeClass("hide");
    $("#kot_table_id" + last_index)
        .find("*")
        .removeClass("kot_select");

    $(".nprice").addClass("hide");
    $("#right_drp_menu" + last_index).addClass("hide");

    //right_drp_menu
    $("#kot_table_id" + last_index).addClass("kot_header_border");
    $("#Kot_header" + last_index).addClass("Kot_header_active");
    $(".kot_lable" + last_index).addClass("white_color");
    $(".kot_time" + last_index).addClass("white_color float-right");
    $("#kot_table_body" + last_index).addClass("kot_body_active");
    $("#kot_table_body" + last_index + " tr:first").addClass("active");

    
    $("#kot_table_id" + last_index).find(".chk-isd").addClass("hide");
    ShowEditKotScreen();
}
window.edit_kot = edit_kot;

function cancel_edit_kot(index_val, table_id) {
    getKotDetails(table_id);
    editKotId = editKotIndex = editKotInstanceId = 0;
    CurrentUIStateClear(UI_CONTEXT.EDIT_KOT_SCREEN);
}
window.cancel_edit_kot = cancel_edit_kot;

function add_sp_inst(name, count, item_id, kot_ins) {
    if (kot_ins == "") {
        console.log("SPinnnnnn: ", $(".spitm" + count).html())
        let kot_ins_trim = $(".spitm" + count).html();
        kot_ins = kot_ins_trim ? kot_ins_trim.trim() : "";
    }

    $("#itemnametop").html(name);
    $("#spinstModal").modal("show");
    kot_ins = $("#item_instruction" + count).val() || '';
    $("#spinst_array_list_copy").val(kot_ins);
    $("#spinst_array_list").val(kot_ins);

    const result = all_menu_item_array.find((o) => {
        return o.id === item_id;
    });

    const check_value = $("#rncv_v" + count).val();

    var updated_price = $(".unitprice" + count).html();
    if (updated_price != result.item_price) {
        var main_price = $(".unitprice" + count).html();
    } else {
        var main_price = result.item_price;
    }

    if (check_value != 0 && main_price == 0) {
        var main_price = result.item_price;
    }

    if (check_value == 0) {
        $("#d_amt").val(main_price);
        $("#rncv_3").removeClass("btn_clr");
        $("#rncv_2").removeClass("btn_clr");
    } else {
        $("#d_amt").val(0);
        if (check_value == 2) {
            $("#rncv_3").removeClass("btn_clr");
            $("#rncv_2").addClass("btn_clr");
        }

        if (check_value == 3) {
            $("#rncv_2").removeClass("btn_clr");
            $("#rncv_3").addClass("btn_clr");
        }
    }
    $("#o_d_amt").val(main_price);
    $("#d_amt").attr("item_id", item_id);
    $("#rncv_id").val(check_value);

    var active_instructions = kot_ins.split(',').map(item => item.trim()).filter(item => item !== "");


    var sp_inst_array = JSON.parse(result.sp_inst);

    const listOfNameCopy = document.querySelector("#sp_inst_data");
    listOfNameCopy.innerHTML = "";

    if (sp_inst_array != null) {
        if (sp_inst_array.length != 0) {
            for (let index = 0; index < sp_inst_array.length; index++) {
                let current_instruction = sp_inst_array[index];

                if (current_instruction != "null") {
                    if (current_instruction != "") {
                        let isActive = active_instructions.includes(current_instruction);
                        let buttonClasses = "btn btn-sm mb-2 mr-2 posSpecialInst spinstbtn";
                        if (isActive) {
                            buttonClasses += " active"; // Add your active class here
                        }
                        var createAnHTMLList = `<span class=""><input type="button" data-itemname="${current_instruction}" class="${buttonClasses}" name="array_instruction${count}[]" value="${current_instruction}"></span>`;
                    } else {
                        if (index == 0) {
                            var createAnHTMLList = '<span class=""></span>';
                        }
                    }
                    listOfNameCopy.innerHTML += createAnHTMLList;
                }
            }
        }
    }
    $("#spinst_array_list_id").val(count);
}
window.add_sp_inst = add_sp_inst;

function udtItemNCVChip(selectedValue) {
    const currentValue = $("#rncv_id").val();
    const originalDiscount = $("#o_d_amt").val();
    const $button2 = $("#rncv_2");
    const $button3 = $("#rncv_3");
    const $discountField = $("#d_amt");

    // Reset both buttons and price when clicking an active button
    if (currentValue == selectedValue) {
        $button2.removeClass("btn_clr");
        $button3.removeClass("btn_clr");
        $discountField.val(originalDiscount);
        $("#rncv_id").val(0);
        return;
    }

    // Handle new selection
    if (selectedValue == 2) {
        $button2.addClass("btn_clr");
        $button3.removeClass("btn_clr");
        $discountField.val("0");
    } else if (selectedValue == 3) {
        $button2.removeClass("btn_clr");
        $button3.addClass("btn_clr");
        $discountField.val("0");
    }

    // Update the selected value
    $("#rncv_id").val(selectedValue);
}
window.udtItemNCVChip = udtItemNCVChip;

function save_inst_list() {
    let id = $("#spinst_array_list_id").val();
    var listOfName = $("#spinst_array_list").val();
    $("#item_instruction" + id).val(listOfName);

    const myDiv = $(".spitm" + id).html(listOfName);

    $("#spinst_array_list_id").val("");
    $("#spinst_array_list").val("");
    $("#spinst_array_list_copy").val("");
    var c_rncv = $("#rncv_id").val();
    var d_amt = $("#d_amt").val();
    var d_qty = $(".qty" + id).val();
    var finalAmt = parseFloat(d_amt) * parseFloat(d_qty);

    $("#price_amount" + id).html(d_amt);
    $("#rncv_v" + id).val(c_rncv);

    $(".subtotalprice" + id).html(parseFloat(finalAmt).toFixed(2));
    $(".unitprice" + id).html(parseFloat(d_amt).toFixed(2));
    if (c_rncv == 0) {
        $(".itm" + id + " .item_price").val(parseFloat(d_amt).toFixed(2));
        $(".itm" + id + " .edit_item_price").val(parseFloat(d_amt).toFixed(2));
    }
    cal_item();
}
window.save_inst_list = save_inst_list;


function cancel_main_kot() {
    console.log("Start function cancel_main_kot");
    $("#new_kot_wise_details").html("");
    $("#main_table_header").addClass("hide");
    $(".selectUnselectItem div").removeClass("select_item");

    if (GlobalTabType == 1 || GlobalTabType == 3) {
        var check_length = $("#kot_wise_table table").length;
        if (check_length > 0) {
            $(".create_inv_btn").attr("disabled", false);
            $("#q_payment_rcpt").find('label').css("pointer-events", "unset");
            $(".event").removeClass("event_ptr");

            let final_total = 0;
            $(".total_price").each(function () {
                var val = $(this).text();
                final_total += parseFloat(val);
            });
            calculation_total(final_total);
        } else {
            $(".create_inv_btn").attr("disabled", true);
            $("#q_payment_rcpt").find('label').css("pointer-events", "none");
            $(".event").addClass("event_ptr");
        }
    }
    if (GlobalTabType == 2 || GlobalTabType == 4) {
        $(".create_inv_btn").attr("disabled", true);
        $(".event").addClass("event_ptr");
        reset_new_kot_details();
    }
    preOrderIds = [];
    CurrentUIStateClear(UI_CONTEXT.ADD_KOT_SCREEN);
}
window.cancel_main_kot = cancel_main_kot;

function open_cust_modal() {
    if (GlobalTabType == 4) {
        $("#cust_add_fields").show();
    } else {
        $("#cust_add_fields").hide();
    }
    $("#customer_details").modal({
        backdrop: "static",
    });
}
window.open_cust_modal = open_cust_modal;

function open_delete_kot(table_id, order_id, instance_id, instance_index) {
    $("#delete_kot").modal({
        backdrop: "static",
    });
    $("#del_table_id").val(table_id);
    $("#del_order_instance_id").val(instance_id);
    $("#del_inst_index").val(instance_index);
    $("#order_id").val(order_id);
}
window.open_delete_kot = open_delete_kot

function delete_kot(callBackFun = null) {
    let tableId = parseInt($("#del_table_id").val());
    var kot_order_instance_id = $("#del_order_instance_id").val();
    var del_inst_index = $("#del_inst_index").val();
    var order_id = parseInt($("#order_id").val());
    $("#delete_kot").modal("hide");
    var edit_kot_items_cls = "kot_table_body" + (del_inst_index - 1);
    var kot_id = $("#" + edit_kot_items_cls + " .edit_kot_id");
    var items_names = $("#" + edit_kot_items_cls + " .edit_items_names");
    var show_items = "0";
    $.each(items_names, function (key, value) {
        show_items += "_" + $(kot_id[key]).val();
    });

    DeleteKot(order_id, parseInt(kot_order_instance_id))
    .then(res => {
        console.log("Successfully Delete Kot ====> res: ", res)
        if (res.success) {
            Toast.fire({
                icon: "success",
                title: res.message
            });
            editKotId = editKotIndex = editKotInstanceId = 0;
            $(".create_inv_btn").attr("disabled", false);
            $("#q_payment_rcpt").find('label').css("pointer-events", "unset");
            $(".event").removeClass("event_ptr");
            if(res.data.count_kots > 0){
                getKotDetails(tableId);
                fetchPendingKitchenKots();
            } else {
                hidePOSOrderScreen();
            }            
        } else {
            clear_all_table();
            console.error("Delete Kot time go error",  res.message)
            Toast.fire({
                icon: "error",
                title: res.message
            });
        }
    })
    .catch(err => {
        console.warn("Error GetInvoiceByTableId: " + err );
    })
    .finally(() => {
    });
}
window.delete_kot = delete_kot


function openMoveTableModal(SRCtableId) {
    GlobalRunningOrderId = 0;
    $("#src_table_id").val(SRCtableId);
    renderAllMoveTablesModal(SRCtableId, true);
}
window.openMoveTableModal = openMoveTableModal

function renderAllMoveTablesModal(selectedTableId, showModal = false) {
    const movableTablesHtml = [];

    GlobTables.forEach(table => {
        const { id: tableId, tab_label, tab_type, tab_status, order_type } = table;
        
        if (tab_type != 1 || order_type != 1 || tab_status == 0 || tableId == selectedTableId) {
            return; // Skip non-dining tables, closed tables, or currently selected table
        }

        let { buttonClass, clickEvent, tooltip } = getTableStatusAttributes(tab_status);
        
        if(clickEvent == "move-kot-tbl") {
            clickEvent = "move-tbl"
        }
        movableTablesHtml.push(`
            <div class="col-2 p-0">
                <div class="tbl-col p-1 tbl-move-col">
                    <button ${tooltip} data-table-id="${tableId}" class="btn tbl-card ${clickEvent} ${buttonClass}">
                        ${tab_label}
                        <span class=""></span>
                    </button>
                </div>
            </div>
        `);
    });

    $("#move_all_tbl").html(movableTablesHtml.join(''));
    if(showModal){
        $("#moveTBLModal").modal({
            backdrop: "static",
        });
    }   
}

$(document).off("click", ".move-tbl").on("click", ".move-tbl", function () {
    var dsrTableId = $(this).data("table-id");
    $("#des_table_id").val(dsrTableId);
    $("#moveTBLModal").modal("hide");
    moveTable();
});


function openMoveKotModal(m_table_id, m_order_id, m_instance) {
    console.log("m_instance:::", m_instance)
    $("#move_s_table_id").val(m_table_id);
    $("#move_order_id").val(m_order_id);
    $("#move_instance").val(m_instance);
    //get_all_move_tables();
    renderAllMovableTables(true);
}
window.openMoveKotModal = openMoveKotModal

function moveKot() {
    const moveFromTableId = parseInt($("#move_s_table_id").val());
    const moveToTableId = parseInt($("#move_d_table_id").val());
    const invId = parseInt($("#move_order_id").val());
    const kotInstanceId = $("#move_instance").val();
    $("#move_kot_confirm_modal").modal("hide");

    console.log("invId, kotInstanceId, moveFromTableId, moveToTableId0, :", invId, kotInstanceId, moveFromTableId, moveToTableId);

    MoveKot(invId, kotInstanceId, moveFromTableId, moveToTableId)
    .then(res => {
        console.log("Response Move Kot ====> res: ", res)
        if (res.success) {
            Toast.fire({
                icon: "success",
                title: res.message
            });
            fetchTables();
            selectedTableId = moveToTableId;
            getKotDetails(moveToTableId)
            //$("#posOrderModal").modal("show");
            /* $(".left-pos-container").hide();
            $(".sales-inv-container").hide();
            $(".pos-order-container").show(); */
            ShowPOSOrderScreen();
            $("#room_dine_select").val(moveToTableId);
            //getOMSData();
        } else {
            console.error("Move Kot time go error",  res.message)
            Toast.fire({
                icon: "error",
                title: res.message
            });
        }
    })
    .catch(err => {
        console.warn("Error MoveKot JS: " + err );
    })
    .finally(() => {
        $("#submit_kot_btn, #submit_kot_btn2").prop("disabled", false);
    });
}
window.moveKot = moveKot;

$(document).off("click", ".move-kot-tbl").on("click", ".move-kot-tbl", function () {
    var dsrTableId = $(this).data("table-id");
    $("#move_d_table_id").val(dsrTableId);
    $("#move_table_modal").modal("hide");
    $("#move_kot_confirm_modal").modal({
        backdrop: "static",
    });
});

function renderAllMovableTables(showModal = false) {
    const movableTablesHtml = [];
    const selectedTableId = $("#move_s_table_id").val();

    GlobTables.forEach(table => {
        const { id: tableId, tab_label, tab_type, tab_status, order_type } = table;
        
        if (tab_type != 1 || order_type != 1 || tab_status == 0 || tableId == selectedTableId) {
            return; // Skip non-dining tables, closed tables, or currently selected table
        }

        const { buttonClass, clickEvent, tooltip } = getTableStatusAttributes(tab_status);
        
        movableTablesHtml.push(`
            <div class="col-2 p-0">
                <div class="tbl-col p-1 tbl-move-col">
                    <button ${tooltip} data-table-id="${tableId}" class="btn tbl-card ${clickEvent} ${buttonClass}">
                        ${tab_label}
                        <span class=""></span>
                    </button>
                </div>
            </div>
        `);
    });

    $("#move_all_table").html(movableTablesHtml.join(''));
    if(showModal){
        $("#move_table_modal").modal({
            backdrop: "static",
        });
    }   
}

function getTableStatusAttributes(status) {
    const attributes = {
        buttonClass: '',
        clickEvent: 'move-kot-tbl',
        tooltip: ''
    };

    switch (status.toString()) {
        case '1': // Free
            attributes.buttonClass = 'free-tbl';
            break;
        case '2': // Running
            attributes.buttonClass = 'running-tbl';
            break;
        case '3': // Closed
            attributes.buttonClass = 'close-tbl';
            attributes.clickEvent = '';
            break;
        case '4': // Reserved
            attributes.buttonClass = 'reserve-tbl';
            attributes.clickEvent = '';
            attributes.tooltip = 'data-toggle="tooltip" data-placement="left" title="Double Click to unreserve"';
            break;
        case '5': // Pending
            attributes.buttonClass = 'pending-rc-tbl';
            attributes.clickEvent = '';
            break;
        default:
            attributes.buttonClass = 'free-tbl';
    }

    return attributes;
}

$(document).off("click", ".update_kot").on("click", ".update_kot", function (e) {
    const printVal = $(this).data("print_value");
    updateKot(printVal);
});

function updateKot(printVal = 0) {
    if(printVal == 1) {
        const printerSettingsString = localStorage.getItem('restoPrinterSettings');
        const printerSettings = printerSettingsString ? JSON.parse(printerSettingsString) : {};

        console.log("printerSettings.saved_settings: ", printerSettings.saved_settings, printerSettings)
        if(!printerSettings.saved_settings){
            $("#printer_box_dialog").modal("show");
            after_save_call_function = "updateKot|" + printVal;
            return false;
        }
    }

    var close_inst = 0;
    var edit_kot_items_cls = "kot_table_body" + editKotIndex;

    var kot_id = $("#" + edit_kot_items_cls + " .edit_kot_id");
    var qty = $("#" + edit_kot_items_cls + " .edit_items_qtys");
    var items_names = $("#" + edit_kot_items_cls + " .edit_items_names");
    var items_names_value = $(
        "#" + edit_kot_items_cls + " .edit_items_names_value"
    );
    var items_price_value = $("#" + edit_kot_items_cls + " .edit_item_price");
    var sp_inst = $("#" + edit_kot_items_cls + " .edit_item_instruction");
    var rncv = $("#" + edit_kot_items_cls + " .edit_itm_rncv");

    var kot_order_item = new Array();
    var show_items = "0";
    if (items_names.length > 0) {
        $.each(items_names, function (key, value) {
            if (
                $(items_price_value[key]).val() > 0 ||
                ($(rncv[key]).val() > 0 && $(qty[key]).val() > 0)
            ) {
                let specialInst = $(sp_inst[key]).val();
                value = {
                    id: parseInt($(kot_id[key]).val() || 0),
                    item_id: parseInt($(items_names[key]).val()),
                    item_name: $(items_names_value[key]).val(),
                    item_price: parseFloat($(items_price_value[key]).val()),
                    item_qty: parseInt($(qty[key]).val()),
                    sp_inst: JSON.stringify(specialInst.split(',')),
                    kot_ncv: parseInt($(rncv[key]).val()),
                };
                kot_order_item.push(value);
            }
            show_items += "_" + $(kot_id[key]).val();
        });
        kot_order_item = kot_order_item.reverse();
        if(kot_order_item.length == 0){
            //console.log("No items to update");  
            let [order_id, table_id, instance_index] = editKotInstanceId.split("_");
            //open_delete_kot(table_id, order_id, editKotInstanceId, instance_index)
            $("#del_table_id").val(table_id);
            $("#del_order_instance_id").val(editKotId);
            $("#del_inst_index").val(instance_index);
            $("#order_id").val(order_id);
            delete_kot(function () { editKotId = editKotIndex = editKotInstanceId = 0;
                $(".create_inv_btn").attr("disabled", false);
                $("#q_payment_rcpt").find('label').css("pointer-events", "unset");
                $(".event").removeClass("event_ptr"); });
            return;
        }

        kot_order_item = kot_order_item.reverse();
        
        console.log("Edit Kot editKotId, kot_order_item:", editKotId, kot_order_item)

        EditKot(editKotId, kot_order_item, printVal)
        .then(res => {
            console.log("Successfully Edit Kot ====> res: ", res)
            if (res.success) {
                Toast.fire({
                    icon: "success",
                    title: res.message
                });
                getKotDetails(selectedTableId);
                editKotId = editKotIndex = editKotInstanceId = 0;
                $(".create_inv_btn").attr("disabled", false);
                $("#q_payment_rcpt").find('label').css("pointer-events", "unset");
                $(".event").removeClass("event_ptr");

                //$("#posOrderModal").modal("show");
                /* $(".left-pos-container").hide();
                $(".sales-inv-container").hide();
                $(".pos-order-container").show(); */
                CurrentUIStateClear(UI_CONTEXT.EDIT_KOT_SCREEN);
                ShowPOSOrderScreen();
                fetchPendingKitchenKots();                
            } else {
                console.error("Delete Kot time go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error GetInvoiceByTableId: " + err );
        })
        .finally(() => {
        });
    } else {
        Toast.fire({
            icon: "error",
            title: "Please select atleast one item.",
        });
    }
}
window.updateKot = updateKot;

function createInvoice(printVal = 0) {
    if(printVal == 1) {
        const printerSettingsString = localStorage.getItem('restoPrinterSettings');
        const printerSettings = printerSettingsString ? JSON.parse(printerSettingsString) : {};

        if(!printerSettings.saved_settings){
            $("#printer_box_dialog").modal("show");
            after_save_call_function = "createInvoice|" + print_value;
            return false;
        }
    }

    $(".create_inv_btn").attr("disabled", true);
    $(".event").addClass("event_ptr");
    var cust_name = $("#customer_name").val();
    var cust_mobile = $("#customer_mobile").val();
    var cust_address = $("#customer_address").val();
    var no_of_persons = $("#total_person").val() || 1;
    var cust_gst_no = $("#customer_gst").val();
    var discountVal = $("#promo_amt_val").val() || 0;
    var inv_ncv = $("#inv_ncv").val();

    // receipt data
    var reciept = new Array();
    var resto_acc_id = document.getElementsByName("resto_acc_id[]");
    var rcpt_price = document.getElementsByName("dr_amount[]");
    var receipt_account_row = "";
    var total_receipt_amount = 0;
    for (let index = 0; index < rcpt_price.length; index++) {
        if (rcpt_price[index].value) {
            receipt_account_row = {
                acc_id: parseInt(resto_acc_id[index].value),
                amt: parseFloat(rcpt_price[index].value),
            };
            reciept.push(receipt_account_row);
            total_receipt_amount += parseFloat(rcpt_price[index].value);
        }
    }


    const postData = {
            order_details: {
                inv_id:    GlobalRunningOrderId,
                table_id:    selectedTableId,
                disc_val:      parseFloat(discountVal),
                disc_type:     DiscType,
                disc_type_id:  DiscCodeId,
                inv_ncv:       parseInt(inv_ncv),
                total_rcpt_amount: total_receipt_amount,
            },
            cust_details: {
                cust_name:      cust_name,
                cust_mobile:    cust_mobile,
                cust_address:   cust_address,
                no_of_persons:  parseInt(no_of_persons, 10),
                cust_gst_no:    cust_gst_no,
            },
            rcpt_data: reciept, // ← direct array
        };

    const sectionId = getCurrentTabSectionId();
    console.log("GenerateInvoice postData: ", postData, printVal);
    window.showLoading();
    GenerateInvoice(postData, IsDT, printVal)
    .then(resp => {
        console.log("Successfully GenerateInvoice ====> res: ", resp)
        $(".create_inv_btn").attr("disabled", false);
        $(".event").removeClass("event_ptr");
        if (!resp.success) {
            const pendingItems = resp.data?.pending_items || [];
            if (pendingItems.length > 0) {
                $("#pendingDeliveriesModal").modal('show');
                const kotItemIDs = [];
                let itemsHTML = '';
                
                itemsHTML += `<div class="row">
                        <div class="col primary_500 fs13 fw500">
                            ${pendingItems.length} Items Are Still Not Delivered.
                        </div>
                    </div>`;
                pendingItems.forEach((item, index) => {
                    kotItemIDs.push(item.kot_item_id);
                    const itemDetails = getItemDetails(item.item_id);
                    const itemName = itemDetails?.item_name || `Item ${item.item_id}`;
                    itemsHTML += `<div class="row no-gutters py-2 ${index != 0 ? 'border-top' : ''}">
                        <div class="col d-flex align-items-center">
                            <div class="fs16 fw600">${itemName}</div>
                        </div>
                        <div class="col-auto d-flex align-items-center fs18">
                            <div class="badge badge-pill badge-light pt-1">X${parseInt(item.item_qty)}</div>
                        </div>
                    </div>`;
                });
                
                // Insert the generated HTML into your modal
                // You'll need to specify where in the modal this should go
                // For example, if you have a container with ID 'pending-items-container':
                $('#pending-items-container').html(itemsHTML);
                
                // Fixed: Moved click handler outside and using proper event delegation
                $("#markedInvItemDrd").off('click').on('click', function() {
                    UpdateDeliveryItemStatus(kotItemIDs, 1)
                        .then(() => {
                            Toast.fire({
                                icon: "success",
                                title: "Items marked as delivered successfully",
                            });
                            $("#pendingDeliveriesModal").modal('hide');
                            fetchPendingKitchenKots(); // Refresh the display
                        })
                        .catch(error => {
                            Toast.fire({
                                icon: "error",
                                title: 'Failed to update delivery status: ' + error,
                            });
                        });
                });
            } else {     
                console.error("Generate Invoice time go error -> ",  resp.message)       
                Toast.fire({
                    icon: "error",
                    title: resp.message,
                });
            }
        } else {
            Toast.fire({
                icon: "success",
                title: resp.message,
            });            
            fetchTables();            
            GlobalRunningOrderId = 0;
            //$("#posOrderModal").modal("hide");
            clearPOSModal();                
            $(".sales-inv-container").hide();
            $(".left-pos-container").show();

            reset_invoice();
        }
    })
    .catch(err => {
        console.warn("Error GetInvoiceByTableId: " + err );
    })
    .finally(() => {
        window.hideLoading();
    });
}
window.createInvoice = createInvoice;


function reset_invoice() {
    var DiscType = 0;
    var DiscCodeId = 0;
    editInvId = 0;
    GlobalRunningOrderId = 0;
    $("#customer_name").val("");
    $("#promo_amt_val").val("0");
    $("#inv_ncv").val(0);

    if (localStorage.getItem("invoice_settings")) {
        var invoice_setting = JSON.parse(
            localStorage.getItem("invoice_settings")
        );
        if(invoice_setting.inv_settings.def_inv_retain && invoice_setting.inv_settings.def_inv_retain == 1) {
            var def_inv_tmpl = invoice_setting.inv_settings.def_inv_tmpl;
            $("#inv_tmpl_id").val(def_inv_tmpl);
        }
    }
    if ($("#inv_tmpl_id").val() != null) {
        localStorage.setItem(
            "def_selected_inv_tmpl_id",
            $("#inv_tmpl_id").val()
        );
    }
    if(GlobalTabType == 1 && GlobalTabType == 1){
        $(".dine-in-btn").removeClass("hide");
    } else {
        $(".dine-in-btn").addClass("hide");
    }
    $(".edit_inv_title").addClass("hide");
    $(".tab-bar").removeClass("disabled");

    $(".open_invoice_detail_box").addClass('hide');
    $(".up_box_show ").removeClass('hide');
    $(".table_select").removeClass("hide");
}

function open_promo_code_modal() {
    $("#promo_code_modal").modal({
        backdrop: "static",
    });

    renderDiscountPromoCode();
}
window.open_promo_code_modal = open_promo_code_modal;

function renderDiscountPromoCode() {
    if (localStorage.getItem("promoCodes")) {
        let promoCodesData;
        try {
            promoCodesData = JSON.parse(localStorage.getItem("promoCodes"));
        } catch (e) {
            console.error("Error parsing promoCodes from localStorage:", e);
            return;
        }

        let promoCodeHtml = "";

        if (Array.isArray(promoCodesData) && promoCodesData.length > 0) {
            for (let i = 0; i < promoCodesData.length; i++) {
                const promo = promoCodesData[i];

                promoCodeHtml += `
                    <div class="card mt-2 card_view_promo">
                        <div class="card-header white_bg border_none promo_name">
                            <input class="coupon_name_cls" type="radio" id="coupon${promo.id}" 
                                   name="coupon_name" onchange="change_coupon_code(${promo.disc_type},${promo.disc},${promo.id})">
                            <label for="coupon${promo.id}" class="subtitle_1 neutral_700">
                                ${promo.coupon_name}
                            </label>
                        </div>
                        <div class="card-body pt-0 pb-2">
                            <div class="row m-0">
                                <div class="col-6 pl-0 d-flex align-items-center">
                                    <p class="ml-4 promo_code_chip">
                                        ${promo.coupon_code}
                                    </p>
                                </div>
                                <div class="col-6 pr-0">`;

                if (promo.disc_type === 1) {
                    promoCodeHtml += `
                                    <p class="body_2 neutral_600 text-right">₹${promo.disc}</p>`;
                } else {
                    promoCodeHtml += `
                                    <p class="body_2 neutral_600 text-right">${promo.disc}%</p>`;
                }

                promoCodeHtml += `
                                </div>
                            </div>
                        </div>
                    </div>`;
            }
            $("#promo_code_list").html(promoCodeHtml);
        }

        if (typeof DiscCodeId !== 'undefined' && DiscCodeId !== 0) {
            $("#coupon" + DiscCodeId).prop("checked", true);
        } else {
            $(".coupon_name_cls").prop("checked", false);
        }
    } else {
        console.log("No promo codes found in localStorage.");
    }
}

function change_coupon_code(check_type, value, id) {
    $("#cust_disc_id").prop("checked", false);
    $("#cust_disc_1").prop("checked", false);
    $("#cust_disc_2").prop("checked", false);
    CustPromoCode = 1;
    check_perc_or_value = check_type;
    promocode_val = value;
    DiscCodeId = id;
    $("#promo_amt_val").val(value);
}
window.change_coupon_code = change_coupon_code;

function change_coupon_code_custom() {
    DiscCodeId = 0;
    $(".coupon_name_cls").prop("checked", false);
    CustPromoCode = 0;
    $("#cust_disc_id").prop("checked", true);
}
window.change_coupon_code_custom = change_coupon_code_custom;

function apply_promo_code() {

    var total = $("#total_inv_amount").text();

    if (CustPromoCode == 0) {
        var isFixed = $("#cust_disc_1").prop("checked");
        var promo_amt_val = $("#promo_amt_val").val();

        if (promo_amt_val == "") {
            promo_amt_val = 0;
            $("#promo_amt_val").val(0);
        }

        if (isFixed == 0) {
            if (promo_amt_val > 100) {
                alert("please enter value");
                return false;
            }
        }

        calculate_discount(isFixed, promo_amt_val, total);
    }
    if (CustPromoCode == 1) {
        if (check_perc_or_value >= 1) {
            if (check_perc_or_value == 1) {
                $("#promo_amt_val").val(promocode_val);
                $("#total_inv_pct").val(0);
                promo_amt_val = parseFloat(promocode_val).toFixed(2);
                $("#total_inv_disc").html(promo_amt_val);
                DiscType = 1;
            } else {
                $("#total_inv_pct").val(promocode_val);
                $("#promo_amt_val").val(promocode_val);
                total_disc = total * (promocode_val / 100);
                promo_amt_val = parseFloat(total_disc).toFixed(2);
                $("#total_inv_disc").html(promo_amt_val);
                DiscType = 2;
            }
        } else {
            alert("please select promocode");
            return false;
        }
    }
    calculation_total(total);
    $("#promo_code_modal").modal("hide");
}
window.apply_promo_code = apply_promo_code;

$("#promo_amt_val").on("keyup", function (e) {
    const val = $(this).val();
    const is_perc = $("#cust_disc_2:checked").length;
    if (is_perc && !isNaN(val) && val > 100) {
        e.preventDefault();
        $(this).css("border-color", "red");
        $(this).css("color", "red");
        $("#promo_code_modal .primary_btn").attr("disabled", true);
    } else {
        $(this).css("border-color", "#C4C3C2");
        $(this).css("color", "#353534");
        $("#promo_code_modal .primary_btn").attr("disabled", false);
    }
});

$("input[name='cust_disc']").on("change", function (e) {
    $("#promo_amt_val").trigger("keyup");
});


function get_amount_sum(val) {

    var arr = [];
    if (val == 0) {
        arr = document.getElementsByName('dr_amount[]');
    } else {
        arr = document.getElementsByName('p_dr_amount[]');
    }

    var tot = 0;
    for (var i = 0; i < arr.length; i++) {
        if (parseFloat(arr[i].value))
            tot += parseFloat(arr[i].value);
    }
    return tot;
}
window.get_amount_sum = get_amount_sum;

function change_move_table() {
    let check_length = $("#kot_wise_table table").length;
    if (check_length > 0) {
        $("#move_table").modal({
            backdrop: "static",
        });
        let des_table_id = $("#room_dine_select").val();
        $("#src_table_id").val(selectedTableId);
        $("#des_table_id").val(des_table_id);
    } else {
        selectedTableId = parseInt($("#room_dine_select").val());
        /* Toast.fire({
            icon: "error",
            title: "There is no kot exists please create kot",
        }); */
    }
}
window.change_move_table = change_move_table;

function moveTable() {
    var srcTableId = parseInt($("#src_table_id").val());
    var desTableId = parseInt($("#des_table_id").val());
    $("#move_table").modal("hide");

    if (srcTableId == desTableId) {
        Toast.fire({
            icon: "error",
            title: "Source and Destination table cannot be the same.",
        });
        return;
    }

    console.log("Move Table postData: ", srcTableId, desTableId, GlobalRunningOrderId);
    MoveTable(srcTableId, desTableId, parseInt(GlobalRunningOrderId))
    .then(resp => {
        console.log("Successfully Move Table ====> res: ", resp)
        if (resp.success) {
            Toast.fire({
                icon: "success",
                title: resp.message,
            });            
            $("#src_table_id").val(0)
            $("#des_table_id").val(0)
            //$("#posOrderModal").modal('hide');            
            clearPOSModal();
            $(".sales-inv-container").hide();
            $(".left-pos-container").show();
            fetchTables();
            /* selectedTableId = desTableId;
            getKotDetails(desTableId); */
        } else {
            console.error("Move Table time go error:",  resp.message)
            Toast.fire({
                icon: "error",
                title: resp.message,
            });
        }
    })
    .catch(err => {
        console.warn("Error Move Table: " + err );
    })
    .finally(() => {
    });
}
window.moveTable = moveTable;

function submitInvoice(printVal = 0) {
    console.log("Submit Invoice ===>", printVal);

    if(printVal == 1) {
        const printerSettingsString = localStorage.getItem('restoPrinterSettings');
        const printerSettings = printerSettingsString ? JSON.parse(printerSettingsString) : {};

        if(!printerSettings.saved_settings){
            $("#printer_box_dialog").modal("show");
            after_save_call_function = "submitInvoice|" + printVal;
            return false;
        }
    }

    var qty = $(".items_qtys");
    var items_names = $(".items_names");
    var items_names_value = $(".items_names_value");
    var items_price_value = $(".item_price");
    var sp_inst = $(".item_instruction");
    var rncv = $(".itm_rncv");
    var kot_order_item = new Array();

    $(".create_inv_btn").attr("disabled", true);
    $(".event").addClass("event_ptr");
    var cust_name = $("#customer_name").val();
    var cust_mobile = $("#customer_mobile").val();
    var cust_address = $("#customer_address").val();
    var no_of_persons = $("#total_person").val();
    var cust_gst_no = $("#customer_gst").val();
    var discountVal = $("#promo_amt_val").val() || 0;
    var inv_ncv = parseInt($("#inv_ncv").val() || 0);

    // receipt data
    var reciept = new Array();
    var resto_acc_id = document.getElementsByName("resto_acc_id[]");
    var rcpt_price = document.getElementsByName("dr_amount[]");
    var receipt_account_row = "";
    var total_receipt_amount = 0;
    for (let index = 0; index < rcpt_price.length; index++) {
        if (rcpt_price[index].value) {
            receipt_account_row = {
                acc_id: parseInt(resto_acc_id[index].value),
                amt: parseFloat(rcpt_price[index].value),
            };
            reciept.push(receipt_account_row);
            total_receipt_amount += parseFloat(rcpt_price[index].value);
        }
    }

    if (items_names.length > 0) {
        let preOrderId = "";
        if (preOrderIds.length > 0) {
            preOrderId = JSON.stringify(preOrderIds);
        }

        if (!cust_name) {
            cust_name = "";
        }
        if (!no_of_persons) {
            no_of_persons = 1;
        }
        if (!cust_mobile) {
            cust_mobile = "-";
        }
        if (!discountVal) {
            discountVal = 0;
        }
        $("#submit_kot_btn").attr("disabled", true);
        $("#submit_kot_btn2").attr("disabled", true);

        var i = 0;

        
        $.each(items_names, function (key, value) {
            let specialInst = $(sp_inst[key]).val();
            value = {
                item_id: parseInt($(items_names[key]).val()),
                item_name: $(items_names_value[key]).val(),
                item_price: parseFloat($(items_price_value[key]).val()),
                item_qty: parseInt($(qty[key]).val()),
                sp_inst: JSON.stringify(specialInst.split(',')),
                kot_ncv: inv_ncv == 0 ? parseInt($(rncv[key]).val()) : inv_ncv,
            };
            kot_order_item.push(value);
            i++;
        });

      
        kot_order_item = kot_order_item.reverse();
        const postData = {
            order_details: {
                order_id:    GlobalRunningOrderId,
                table_id:    selectedTableId,
                disc_val:      parseFloat(discountVal),
                disc_type:     DiscType,
                disc_type_id:  DiscCodeId,
                inv_ncv:       inv_ncv,
                total_rcpt_amount: total_receipt_amount,
                tab_type:    GlobalTabType,
                pre_order_id: preOrderId,
            },
            cust_details: {
                cust_name:      cust_name,
                cust_mobile:    cust_mobile,
                cust_address:   cust_address,
                no_of_persons:  parseInt(no_of_persons, 10),
                cust_gst_no:    cust_gst_no,
            },
            kot: kot_order_item, // ← direct array
            rcpt_data: reciept, // ← direct array
        };

        console.log("Submit Invoice postData:",  postData, printVal)
        window.showLoading();
        SubmitInvoice(postData, parseInt(printVal))
        .then(res => {
            console.log("Save Successfully Submit Invoice ====> res: ", res)
            $(".create_inv_btn").attr("disabled", false);
            $(".event").removeClass("event_ptr");
            var billingDetails = "";
            if (res.success) {
                //clear all kot item
                clear_all_kot();

                Toast.fire({
                    icon: "success",
                    title: res.message,
                });

                var invId = res.data.invoice_id;
                
                //back to home screen when kot submit
                hidePOSOrderScreen();
            } else {
                console.error("Submit kot time go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error saving KOT: " + err );
        })
        .finally(() => {
            window.hideLoading();
            $("#submit_kot_btn, #submit_kot_btn2").prop("disabled", false);
        });

    } else {
        Toast.fire({
            icon: "error",
            title: "Please select atleast one item.",
        });
    }
}
window.submitInvoice = submitInvoice;


$(document).off("click", ".clk-inv-save").on("click", ".clk-inv-save", function (e) {
    if (GlobalOrderType == 1) {
        createInvoice();
    } else {
        submitInvoice();
    }
});


function getReservedTable() {
    $("#reserve_table").modal({
        backdrop: "static",
    });
    renderReservedTables();
}
window.getReservedTable = getReservedTable

function renderReservedTables() {
    let tableHTML = "";
    const selectedSectionId = getCurrentTabSectionId();

    GlobTables.forEach(tableData => {
        const { id, section_id, tab_label, tab_type, tab_status } = tableData;

        if (section_id == selectedSectionId && tab_type == 1 && tab_status !== "0") {
            let tblClass = "";
            let clickEvent = "";
            let extraAttr = "";
            switch(parseInt(tab_status)){
                case 1:
                    tblClass = 'free-tbl'
                    clickEvent = "reserved_table";
                break;
                case 2:
                    tblClass = 'running-tbl'
                    
                    clickEvent = "r_cp";
                break;
                case 3:
                    tblClass = 'close-tbl'
                    clickEvent = "r_cp";
                break;
                case 4:
                    tblClass = 'reserve-tbl'
                    clickEvent = "unreserved_table";
                    extraAttr = 'data-toggle="tooltip" data-placement="left" title="Double Click to unreserve"';
                break;
                case 5:
                    tblClass = 'pending-rc-tbl'
                    clickEvent = "r_cp";
                break;
                default:
                    tblClass = "unknown-tbl"
                break;
            }

            tableHTML += `
                <div class="col-2 p-0">
                    <div class="p-1">
                        <button ${extraAttr} res_table_id="${id}" class="btn tbl-card ${clickEvent} ${tblClass}">
                            ${tab_label}
                        </button>
                    </div>
                </div>
            `;
        }
    });

    $("#reserve_all_table").html(tableHTML);
}

function doReserverdTable(tableId, status, resScreen) {
    console.log("doReserverdTable POST ====> ", tableId, status)
    ReserverdTable(parseInt(tableId), parseInt(status))
        .then(res => {
            console.log("Save Successfully ReserverdTable ====> res: ", res)
            
            if (res.success) {
                if (resScreen == 1) {
                    // Find the table element by ID
                    var $tableBtn = $('[res_table_id="' + tableId + '"]');
                    
                    // Determine button properties based on status
                    var buttonProps = { 
                        class: "btn tbl-card",
                    };

                    if (status == 4) {
                        // Reserved state
                        buttonProps.class += " reserve-tbl unreserved_table";
                        buttonProps.title = "Double Click to unreserve";
                        buttonProps["data-toggle"] = "tooltip";
                        buttonProps["data-placement"] = "left";
                        $tableBtn.attr(buttonProps);
                    } else if (status == 1) {
                        // Free state
                        buttonProps.class += " free-tbl reserved_table";
                        $tableBtn.attr(buttonProps).removeAttr('title data-toggle data-placement');
                    }
                }

                fetchTables();

                Toast.fire({
                    icon: "success",
                    title: res.message,
                });

            } else {
                console.error("Reserved Table go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error saving KOT: " + err );
        })
        .finally(() => {
            window.hideLoading();
            $("#submit_kot_btn, #submit_kot_btn2").prop("disabled", false);
        });
}
window.doReserverdTable = doReserverdTable

function renderPrintterSettings() {
    // 1. Load and populate the list of available printers
    const printerNames = JSON.parse(localStorage.getItem('printerNames') || '[]');
    let printerOptionsHtml = "";
    printerNames.forEach(printer => {
        printerOptionsHtml += `<option value="${printer}">${printer}</option>`;
    });
    $("#installedPrinterName1").html(printerOptionsHtml);
    $("#installedPrinterName2").html(printerOptionsHtml);

    // 2. Load the saved printer settings for the restaurant
    const printerSettingsString = localStorage.getItem('restoPrinterSettings');
    const printerSettings = printerSettingsString ? JSON.parse(printerSettingsString) : {};

    // 3. Apply the loaded settings to the form fields
    $('#installedPrinterName1').val(printerSettings.kot_printer);
    $('#installedPrinterName2').val(printerSettings.invoice_printer);

    // Apply KOT settings
    if (printerSettings.kot_print_type === 1) {
        $('#chk_kit_cat_print').prop('checked', true);
    } else {
        $('#chk_kit_cat_print').prop('checked', false);
    }
    $('#kot_print_option').val(printerSettings.kot_print_option);
    //$('#kot_print_size').val(printerSettings.kot_print_size);
    $('#invoice_copy1').val(printerSettings.kot_copies);
    $('#kot_status').prop('checked', printerSettings.print_kot_enabled);

    // Apply Invoice settings
    $('#printer1').val(printerSettings.invoice_print_size);
    $('#invoice_copy2').val(printerSettings.invoice_copies);
    $('#print_status').prop('checked', printerSettings.print_invoice_enabled);

    console.log("All printer settings loaded and applied.");
}

function openPrinterSettingModel() {
    //GetPrinterSettings
    $("#printer_box_dialog").modal('show');
}
window.openPrinterSettingModel = openPrinterSettingModel

function clk_kot_print(obj) {
    var kotId = $(obj).attr("data-kid");
    PrintKot(parseInt(kotId))
        .then(res => {
            console.log("Save Successfully ReserverdTable ====> res: ", res)
            
            if (res.success) {
                Toast.fire({
                    icon: "success",
                    title: res.message,
                });

            } else {
                console.error("Reserved Table go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }
        })
        .catch(err => {
            console.warn("Error saving KOT: " + err );
        })
        .finally(() => {
            window.hideLoading();
        });
}
window.clk_kot_print = clk_kot_print

function savePrinterSettings() {
    const savePrinter = {
        kot_print_type: $('#chk_kit_cat_print').is(':checked') ? 1 : 0,
        kot_printer: $('#installedPrinterName1').val(),
        kot_print_option: parseInt($('#kot_print_option').val()),
        kot_copies: parseInt($('#invoice_copy1').val()),
        print_kot_enabled: $('#kot_status').is(':checked') ? true : false,
        invoice_printer: $('#installedPrinterName2').val(),
        invoice_print_size: $('#printer1').val(),
        invoice_copies: parseInt($('#invoice_copy2').val()),
        print_invoice_enabled: $('#print_status').is(':checked') ? true : false,
    };

    SavePrinterSettings(savePrinter)
        .then(res => {
            console.log("Save Successfully ReserverdTable ====> res: ", res)
            
            if (res.success) {
                const printerSettings = res.data.printer_settings
                localStorage.setItem('restoPrinterSettings', JSON.stringify(printerSettings));
                
                if(printerSettings.print_invoice_enabled){
                    $(".create_invoice_cls").html("Generate & Print Invoice");
                    $("#update_inv_btn").html("Update & Print Invoice");
                } else {
                    $(".create_invoice_cls").html("Generate Invoice");
                    $("#update_inv_btn").html("Update Invoice");
                }

                if(printerSettings.print_kot_enabled){                    
                    $(".check_save_kot").html("Save & Print");
                } else {
                    $(".check_save_kot").html("Save");
                }


                $("#printer_box_dialog").modal("hide");
                
                Toast.fire({
                    icon: "success",
                    title: res.message,
                });
                if (after_save_call_function != "") {
                    console.log("after_save_call_function", after_save_call_function);
                    var funArr = after_save_call_function.split("|");
                    if (funArr.length == 2) {
                        console.log("run funArr[0]", funArr[0]);
                        window[funArr[0]](funArr[1]);
                    }
                    after_save_call_function = "";
                }
            } else {
                console.error("Reserved Table go error",  res.message)
                Toast.fire({
                    icon: "error",
                    title: res.message
                });
            }

        })
        .catch(err => {
            console.warn("Error saving KOT: " + err );
        })
        .finally(() => {
            window.hideLoading();
        });
}
window.savePrinterSettings = savePrinterSettings


function inv_ncv_change() {
    const inv_ncv = $("#inv_ncv").val();
    if (inv_ncv == 0) {
        if (GlobalOrderType == 1) {
            getKotDetails(selectedTableId);
        } else {
            var final_total = 0;
            $(".total_price").each(function () {
                const row = $(this).data('row');
                const unitPrice = parseFloat($(`.unitprice${row}`).text());
                const qty = parseFloat($(`.qty${row}`).val());
                const totalItemAmt = unitPrice * qty;
                final_total += totalItemAmt;
                $(this).text(totalItemAmt.toFixed(2));
            });
            $("#total_inv_amount").text(final_total.toFixed(2));
            calculation_total(final_total);
        }
    } else {
        var final_total = 0;
        $(".total_price").each(function () {
            $(this).text(0);
        });
        $("#total_inv_amount").text(final_total.toFixed(2));        
        resetPromoCode();
        calculation_total(final_total);
    }
}
window.inv_ncv_change = inv_ncv_change

function checkDayEnd() {
    if(config.appModeStatus == 1){
         $("#day_end_offline_modal").modal();
         return;
    }

    CheckDayEnd()
    .then(res => {
        //console.log("Check Day End ReserverdTable ====> res: ", res)

        if(res.data){
            const resData = res.data;
            if(resData.pending_tables > 0){ 
                $("#day_end_static_modal").modal();
                $("#pending_invs_id").html(resData.pending_invoices);
                $("#running_tables_id").html(resData.pending_tables);
                return;
            }
        }

        const userInfoString = localStorage.getItem("userInfo");
        const userInfo = userInfoString ? JSON.parse(userInfoString) : null;

        let POSID = 0;
        if (userInfo) {
            const userSpecificInfo = Array.isArray(userInfo) && userInfo.length > 0 ? userInfo[0] : userInfo;
            POSID = userSpecificInfo?.pos_id || 0;
        }
        
        var url = ApiBasePath + "day_end_check";
        $.ajax({
            url: url,
            type: "POST",
            data: {
                pos_id: POSID
            },
            dataType: "json",
            before: function() { window.showLoading(); },
            success: function(resp) {
                if (resp.status == 1) {
                    $("#day_end_details_modal").modal();
                    const records = resp.data;
                    $("#today_end_date").html(records.date);
                    const sales = records.sales_today;
                    $(".d_total_Sales").html("₹" + sales.total_sales);
                    $(".d_no_of_inv").html(sales.inv_count);
                    $(".d_no_of_itm").html(sales.item_count);

                    const collection = records.collection_today;
                    let html_data = "";
                    let collection_sum = 0;
                    for (let i = 0; i < collection.length; i++) {
                        html_data += "<tr>" + '<td class="de-text">' + collection[i].name + "</td>" + '<td class="de-price text-right" >₹' + collection[i].amount + "</td>" + "</tr>";
                        collection_sum += parseFloat(collection[i].amount);
                    }
                    $("#collection_body").html(html_data);                    
                    $(".d_tot_collection").html("₹" + collection_sum.toFixed(2)); // total sales and collection are both same always

                    // total sales and collection are both same always
                    $(".d_total_dis").html("₹" + sales.discount);
                    $(".d_total_tax").html("₹" + sales.tax);
                    $(".d_free_items").html(sales.zero_item_count);
                    $(".d_foot_fall").html(sales.foot_fall);

                    const penCollection = records.pending_collection_today || 0;
                    
                    if(penCollection > 0){
                        $("#pendingCollectionHeading").addClass("alert-warning"); 
                    } else {
                        $("#pendingCollectionHeading").removeClass("alert-warning"); 
                    }
                    $(".d_tot_pen_collection").html("₹" + penCollection.toFixed(2));

                    const userInfoString = localStorage.getItem("userInfo");
                    const userInfo = userInfoString ? JSON.parse(userInfoString) : null;

                    if (userInfo) {
                        console.log("sssssss")
                        const userSpecificInfo = Array.isArray(userInfo) && userInfo.length > 0 ? userInfo[0] : userInfo;
                        const modsString = userSpecificInfo?.mods || "";

                        const restoMods = modsString.split(',').filter(mod => mod.trim() !== '');

                        const hasModule = (moduleId) => Array.isArray(restoMods) && restoMods.includes(String(moduleId));

                        if (hasModule(5)) {
                            const purchase = records?.purchase_today;
                            if (purchase && purchase.purc_total !== undefined) {
                                $(".d_tot_purchase").html("₹" + purchase.purc_total.toFixed(2));
                                $(".d_no_of_purchase").html(purchase.purc_inv_count);
                                $(".d_tot_purchase_rtn").html(purchase.purc_rtn_total);
                                $(".d_no_of_purchase_rtn").html(purchase.purc_rtn_count);
                            }

                            const consumption = records?.consumption_today;
                            if (consumption && consumption.consumption_total !== undefined) {
                                $(".d_tot_consum").html("₹" + consumption.consumption_total.toFixed(2));
                                $(".d_no_of_issue_item").html(consumption.issue_vch_count);
                                $(".d_no_of_issue_vch").html(consumption.issue_vch_count);
                            }
                            $("#purchaseDECard").removeClass("hide");
                            $("#consumptionDECard").removeClass("hide");
                        } else {
                            $("#purchaseDECard").addClass("hide");
                            $("#consumptionDECard").addClass("hide");
                        }

                        if (hasModule(6)) {
                            const expensesToday = records?.expenses_today;
                            if (expensesToday !== undefined) {
                                $(".tot_expense").html("₹" + expensesToday.toFixed(2));
                                $("#expenseDECard").removeClass("hide");
                            } else {
                                $("#expenseDECard").addClass("hide");
                            }
                        } else {
                            $("#expenseDECard").addClass("hide");
                        }
                    }
                    
                    // Create a Date object from the minimum date string.
                    const newMinDateObj = new Date(OMSdate);

                    // Add one day to the date.
                    newMinDateObj.setDate(newMinDateObj.getDate() + 1);

                    // Format the new minimum date to 'YYYY-MM-DD' string.
                    const year = newMinDateObj.getFullYear();
                    const month = String(newMinDateObj.getMonth() + 1).padStart(2, '0');
                    const day = String(newMinDateObj.getDate()).padStart(2, '0');
                    const formattedNewMinDate = `${year}-${month}-${day}`;
                    setDateLimits("new_oms_date", formattedNewMinDate);
                } else if (resp.status == 2) {
                    $("#day_end_static_modal").modal();
                    $("#pending_invs_id").html(resp.data.pending_invs);
                    $("#running_tables_id").html(resp.data.running_tables);
                } else if (resp.status == 3) {
                    $("#day_end_pos_modal").modal();
                    var posList = resp.data.pos;
                    let html_pos = "";
                    posList.forEach(item => {
                        html_pos += `
                            <table class="table border_r_8 border mb-2">
                                <thead>
                                    <tr class="neutral_bg_50">
                                        <th class="table_h_custom_day_end neutral_500" scope="col">${item.pos_name} </th>
                                        <th class="table_td_custom float-right"><button class="btn btn-sm primary_btn" onclick="freePOS(${item.id})">Switch Off</button></th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr>
                                        <th class="table_td_custom body_1 border_none neutral_500" style="width:50%;" scope="row">Last Sync:</th>
                                        <td class="table_td_custom subtitle_1 border_none text-left neutral_700">${date_formate_invoice(item.last_sync)}<span class="primary_bg_100 ml-2 border_r_4 primary_600 p-1">${get_time(item.last_sync)}</span></td>
                                    </tr>
                                    <tr>
                                        <th class="table_td_custom body_1 border_none neutral_500" style="width:50%;" scope="row">Running Tables: </th>
                                        <td class="table_td_custom subtitle_1 border_none text-left neutral_700">${item.roc}</td>
                                    </tr>
                                </tbody>
                            </table>
                        `;
                    }
                    );
                    $("#day_end_pos_modal .pos_list").html(html_pos);
                } else {
                    Toast.fire({
                        icon: "error",
                        title: resp.message,
                    });
                }
            },
            error: function() {},
            complete: function() {
                window.hideLoading();
            }
        });
    })
    .catch(err => {
        console.warn("Error saving KOT: " + err );
    })
    .finally(() => {
        window.hideLoading();
    });
}
window.checkDayEnd = checkDayEnd

function dayEnd() {
    $(".day_end_p_btn").addClass("hide");
    $(".day_end_s_btn").removeClass("hide");
    $("#day_end_details_modal").modal();
    const new_oms_date = $("#new_oms_date").val();

    const generateDSR = $('#generateDSRCheckbox').is(':checked');
    let downloadPdf = false;
    let downloadExcel = false;

    if (generateDSR) {
        const selectedFormat = $('input[name="dsrFormat"]:checked').val();
        if (selectedFormat === 'pdf') {
            downloadPdf = true;
        } else if (selectedFormat === 'excel') {
            downloadExcel = true;
        } else if (selectedFormat === 'both') {
            downloadPdf = true;
            downloadExcel = true;
        }
    }
    
    var url = ApiBasePath + "end_the_day";
    $.ajax({
        url: url,
        type: "POST",
        data: {
            new_oms_date: new_oms_date,
            download_pdf: downloadPdf,
            download_excel: downloadExcel
        },
        dataType: "json",
        before: function(resp) {},
        success: function(resp) {
            if (resp.status == 1) {

                // --- Wails Specific Download Logic - Adjusted for nested 'reports' object ---
                if (resp.data.reports) { // Check if the 'reports' object exists
                    if (resp.data.reports.pdf_url) {
                        if (window.runtime) {
                            window.runtime.BrowserOpenURL(resp.data.reports.pdf_url);
                            console.log("Opening PDF in browser:", resp.data.reports.pdf_url);
                        } else {
                            console.warn("Wails runtime not available. Cannot open PDF:", resp.data.reports.pdf_url);
                        }
                    }
                    if (resp.data.reports.excel_url) { // Check for excel_url within 'reports'
                        if (window.runtime) {
                            window.runtime.BrowserOpenURL(resp.data.reports.excel_url);
                            console.log("Opening Excel in browser:", resp.data.reports.excel_url);
                        } else {
                            console.warn("Wails runtime not available. Cannot open Excel:", resp.data.reports.excel_url);
                        }
                    }
                }
                // --- End Wails Specific Download Logic ---

                const omsDate = resp.data.new_day;
                const omsDateId = parseInt(resp.data.oms_date_id);
                UpdateOMSDate(omsDate, omsDateId).then(() => {
                    init();
                    $("#day_end_details_modal .modal-header").addClass('hide');
                    $("#day_end_details_modal .modal-body").addClass('hide');
                    $("#day_end_details_modal .modal-footer").addClass('hide');
                    $("#day_end_details_modal .de-new-date").text(date_formate_invoice(new_oms_date, "/"));
                    $("#day_end_details_modal .day_end_success_dialog").removeClass('hide');
                }).catch(err => {
                    console.warn("Error Update OMS Date: " + err);
                    Toast.fire({
                        icon: "error",
                        title: "SuccessFully Day End. but some error. Please Logout and again Login.",
                    });
                })
                .finally(() => {
                    window.hideLoading();
                });
                
            } else if (resp.status == 2) {
                Toast.fire({
                    icon: "error",
                    title: resp.message,
                });
                window.hideLoading();
            } else if (resp.status == 0) {
                Toast.fire({
                    icon: "error",
                    title: resp.message,
                });
                window.hideLoading();
            } else {
                Toast.fire({
                    icon: "error",
                    title: "An unexpected response was received from the server.",
                });
                window.hideLoading();
            }
        },
        error: function(jqXHR, textStatus, errorThrown) {
            console.error("AJAX Error:", textStatus, errorThrown, jqXHR);
            Toast.fire({
                icon: "error",
                title: "Failed to connect to the server for Day End. Please try again.",
            });
            window.hideLoading();
        },
        complete: function() {
            // window.hideLoading(); // Already handled in success/error/finally blocks
        }
    });
}
window.dayEnd = dayEnd

function reOpenDay() {

    //re_open_day
    var url = ApiBasePath + 're_open_day';
    $.ajax({
        url: url,
        type: "POST",
        data: {},
        dataType: "json",
        success: function(resp) {
            if (resp.status == 1) {
                location.reload(true);
            } else {
                Toast.fire({
                    icon: 'error',
                    title: resp.message
                });
            }
        },
        error: function() {}
    });
}
window.reOpenDay = reOpenDay

function openDay() {
    const oms_date = $("#start_day").val();
    //open_day
    var url = ApiBasePath + 'open_day';
    $.ajax({
        url: url,
        type: "POST",
        data: {
            oms_date: oms_date
        },
        dataType: "json",
        success: function(resp) {
            if (resp.status == 1) {
                location.reload(true);
            } else {
                Toast.fire({
                    icon: 'error',
                    title: resp.message
                });
            }
        },
        error: function() {}
    });
}
window.openDay = openDay

function freePOS(posId) {
    //open_day
    var url = ApiBasePath + 'free_pos';
    $.ajax({
        url: url,
        type: "POST",
        data: {
            pos_id: posId 
        },
        dataType: "json",
        success: function(resp) {
            if (resp.status == 1) {
                $("#day_end_pos_modal").modal('hide');
                checkDayEnd();
            } else {
                Toast.fire({
                    icon: 'error',
                    title: resp.message
                });
            }
        },
        error: function() {}
    });
}
window.freePOS = freePOS

function reloadDashboard(){
    //initDashboard();
    location.reload();
}
window.reloadDashboard = reloadDashboard

function openPendingCollection(){
    $('.pos-order-container').hide();
    $('.left-pos-container').hide();
    $('.sales-inv-container').show();
    $('.sales-inv-container .title-value').html("Pending Collection");
    fetchSalesInvoice(0);
    ShowInvoiceReportScreen();
}
window.openPendingCollection = openPendingCollection

function openPendingTable(){
    console.log("Call callbackfetchSales: ", callbackfetchSales)
    if(callbackfetchSales != null){
        $('.pos-order-container').hide();
        $('.sales-inv-container').hide();
        $('.left-pos-container').show();
    }
}
window.openPendingTable = openPendingTable

function testDemo(){
    console.log("Load test dEmo");
    const new_oms_date = "2024-09-30";
    UpdateOMSDate(new_oms_date).then(() => {
        init();

    }).catch(err => {
        console.warn("Error Update OMS Date: " + err);
        Toast.fire({
            icon: "error",
            title: "SuccessFully Day End. but some error. Please Logout and again Login.",
        });
    })
    .finally(() => {
        window.hideLoading();
    });
}
window.testDemo = testDemo;

/* captain scrreen code */

$(document).on('show.bs.dropdown', function(event) {
    const dropdownTrigger = $(event.relatedTarget);

    if (dropdownTrigger.attr('id') === 'captainsMenuButton') {
        //renderCaptainList();
        /* // --- FIX START ---
        // After content is loaded and the DOM is updated, force Popper.js to recalculate position.
        const dropdownElement = dropdownTrigger[0]; // Get the native DOM element
        let bsDropdownInstance = null;

        // Try Bootstrap 5 way first, checking if getInstance is a function
        if (typeof bootstrap !== 'undefined' && bootstrap.Dropdown && typeof bootstrap.Dropdown.getInstance === 'function') {
            bsDropdownInstance = bootstrap.Dropdown.getInstance(dropdownElement);
            if (bsDropdownInstance && bsDropdownInstance._popper) {
                bsDropdownInstance._popper.update(); // Update Popper.js position
                console.log("Popper.js position updated (Bootstrap 5).");
            } else {
                console.warn("Bootstrap 5 Dropdown instance or Popper not found for repositioning.");
            }
        } 
        // If Bootstrap 5 method failed or not present, try Bootstrap 4 way
        else if ($(dropdownElement).data('bs.dropdown')) {
            bsDropdownInstance = $(dropdownElement).data('bs.dropdown');
            if (bsDropdownInstance && bsDropdownInstance._popper) {
                bsDropdownInstance._popper.update(); // Update Popper.js position
                console.log("Popper.js position updated (Bootstrap 4).");
            } else {
                    console.warn("Bootstrap 4 Dropdown instance or Popper not found for repositioning.");
            }
        } else {
            console.warn("Could not determine Bootstrap version or dropdown instance for repositioning.");
        }
        // --- FIX END --- */
    }
});

$(document).off("click", ".captain-item").on("click", ".captain-item", function (e) {
    e.preventDefault();
    $(".captain-item").removeClass("active");
    $(this).addClass("active");
    const captainId = $(this).data('captain-id');
    console.log("Click captain-item");
    getCaptainDetailsModal(captainId);
});

$(document).off("click", "#disconnectCaptainBtn").on("click", "#disconnectCaptainBtn", function (e) {
    e.preventDefault();
    const captainId = $("#disCaptainId").val();
    if(captainId <= 0) return;
    disconnectCaptain(captainId);
});

function disconnectCaptain(captainId){
    console.log("disconnectCaptain post data : ", captainId);
    window.showLoading();
    DisconnectCaptain(parseInt(captainId)).then((response) => {
        console.log("DisconnectCaptain resData : ", response);
        if (!response.success) {
            throw new Error("Failed to Disconnect Captain: " + (response.error || "Unknown error"));
        }
        $("#captainDetailsConnectedModal").modal('hide');
        renderCaptainList();
    }).catch((err) => {
        console.error("Error Disconnect Captain:", err);
    }).finally(() => {
        hideLoading();
    });
}
window.disconnectCaptain = disconnectCaptain;

function getCaptainDetailsModal(captainId){
    console.log("getCaptainDetailsModal post data : ", captainId);
    window.showLoading();
    GetCaptainDetails(captainId).then((response) => {
        console.log("GetCaptainDetails resData : ", response);
        if (!response.success) {
            throw new Error("Failed to fetch Captain Details: " + (response.error || "Unknown error"));
        }
        const data = response.data;
        const captain = data?.captain || {};
        var captainQRhtml = '';
        if(!captain.is_connected){ 
            captainQRhtml += `
                <div class="row no-gutters">
                    <div class="col-6">
                        <div class="card border-0 h-100">
                            <div class="card-body text-center d-flex flex-column align-items-center justify-content-center">
                                <h4 class="mb-0">${captain.name}</h4>
                                <p class="text-muted mb-2">${captain.role_name}</p>
                                    <img src="${captain.qr_image}" class="qr-img" alt="QR Code" class="mb-3">
                                <br/>
                                <div class="py-2 px-4 d-inline-block mb-2">
                                    <span class="text-muted">Scan from connect Captain</span>
                                </div>
                                <div class="border rounded py-2 px-4 d-inline-block mb-1">
                                    <span class="font-weight-bold">${captain.user_name}</span>
                                </div>
                            </div>
                        </div>
                    </div>
                    <div class="col-6">
                        <div class="card h-100 border-right-0 border-top-0 border-bottom-0 border-radius-0">
                            <div class="card-header white_bg border-0 pt-2">
                                <div class="font-weight-bold subtitle_1_lg pb-1">Connection Details</div>
                                <div class="text-muted">Use these details to connect from the eresto Captain app if QR scanning is not available.</div>
                            </div>
                            <div class="card-body py-0">
                                <div class="border-bottom rounded py-2 mb-2">
                                    <p class="mb-0">IP Address</p>
                                    <p class="mb-0 subtitle_1_lg">${captain.ip_address}</p>
                                </div>
                                <div class="border-bottom rounded py-2 mb-2">
                                    <p class="mb-0">Port Number</p>
                                    <p class="mb-0 subtitle_1_lg">${captain.port}</p>
                                </div>
                                <div class="border-bottom rounded py-2 mb-2">
                                    <p class="mb-0">Wi-Fi SSID</p>
                                    <p class="mb-0 subtitle_1_lg">${captain.wifi_ssid}</p>
                                </div>
                                <div class="border-bottom rounded py-2 mb-2">
                                    <p class="mb-0">Wi-Fi Password</p>
                                    <p class="mb-0 subtitle_1_lg">${captain.wifi_pwd}</p>
                                </div>
                                <div class="border-bottom rounded py-2 mb-4">
                                    <p class="mb-0">User ID</p>
                                    <p class="mb-0 subtitle_1_lg">${captain.id}</p>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>`;
            $("#captainDetailsModal .modal-body").html(captainQRhtml);
            $("#captainDetailsConnectedModal").modal('hide');
            $("#captainDetailsModal").modal('show');
        } else {
            captainQRhtml += `
                <div class="row no-gutters p-3">
                    <div class="col-12 m-auto">
                        <div class="text-center">
                            <div class="d-flex align-items-center justify-content-center">
                                <div class="cap-rnd pr-2">
                                    <img src="./assets/images/captain-avtar.svg" alt="captain">
                                </div>
                                <h4 class="mb-0 subtitle_1_lg fw700">${captain.name}</h4>
                            </div>
                            <p class="subtitle_2 fw400 text-muted mb-4">${captain.role_name}</p>
                        </div>
                        <div class="card mt-2">
                            <div class="card-body p-2">
                                <div class="row no-gutters border-bottom pb-2 mb-2">
                                    <div class="col d-flex align-items-center">
                                        <span class="material-icons text-success">check_circle</span><span class="subtitle_1 font-weight-bold ml-2">Connected</span>
                                    </div>
                                </div>
                                <div class="row no-gutters">
                                    <div class="col text-left">
                                        <small class="text-muted d-block">Login Device: <span class="text-dark">${captain.device_info}</span></small>
                                        <small class="text-muted">IMEI No: <span class="text-dark">${captain.IMEI}</span></small>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>`;
            
            $("#disCaptainId").val(captain.id);
            $("#captainDetailsConnectedModal .modal-body").html(captainQRhtml);
            $("#captainDetailsModal").modal('hide');
            $("#captainDetailsConnectedModal").modal('show');
        }

    }).catch((err) => {
        console.error("Error Fetch Captain Details:", err);
    }).finally(() => {
        hideLoading();
    });
}
window.getCaptainDetailsModal = getCaptainDetailsModal;

function renderCaptainList(){
    const activeCaptainsContainer = $(".active-captains");
    const inactiveCaptainsContainer = $(".inactive-captains");
    const activeCaptainsBadgeContainer = $("#captainBadge");

    activeCaptainsContainer.html('<div class="dropdown-item text-muted">Loading...</div>');
    inactiveCaptainsContainer.html('');

    GetCaptainList().then((response) => {
        console.log("GetCaptainList response: ", response);

        if (!response.success) {
            throw new Error("Failed to fetch Captain List: " + (response.error || "Unknown error"));
        }

        const data = response.data;
        const isAccess = data?.is_access;
        if(isAccess) {
            $("#captainCard").show();
            const captainList = data?.captain_list || [];
            
            let activeCaptainsHTML = '';
            let inactiveCaptainsHTML = '';
            let activeCaptainsBadgeHTML = '';

            let countActive = 0;
            if (captainList.length === 0) {
                    activeCaptainsHTML = '<div class="dropdown-item text-muted">No captains found.</div>';
            } else {            
                captainList.forEach((captain) => {
                    if (captain.is_visible) {
                        if (captain.is_connected) {
                            countActive++;
                            
                            activeCaptainsHTML += `
                                <div class="dropdown-item d-flex align-items-center captain-item cp" data-captain-id="${captain.id}">
                                    <img src="./assets/images/captain-avtar.svg" class="avatar rounded-circle" alt="${captain.name}">
                                    <div class="ml-3 dropdown-item-text">
                                        <div class="name">${captain.name}</div>
                                        <div class="status d-flex">
                                            <i class="material-icons mr-1">sync</i> <span class="cap-time-status" data-ls="${captain.last_sync}">${formatTimeAgo(captain.last_sync)}</span>
                                        </div>
                                    </div>
                                </div>
                                <div class="dropdown-divider"></div>`;

                            if(countActive <= 4){ 
                                activeCaptainsBadgeHTML += `
                                    <div class="col-auto pl-2 d-flex justify-start align-items-center captain-item cp" data-captain-id="${captain.id}" data-toggle="tooltip" data-placement="top" title="${captain.name}">
                                        <div class="cap-rnd">
                                            <img src="./assets/images/captain-avtar.svg" alt="captain" />
                                        </div>
                                    </div>`;
                            }
                        } else {
                            inactiveCaptainsHTML += `
                                <div class="dropdown-item d-flex align-items-center captain-item cp" data-captain-id="${captain.id}">
                                    <img src="./assets/images/captain-avtar.svg" class="avatar rounded-circle" alt="${captain.name}">
                                    <div class="ml-3 dropdown-item-text">
                                        <div class="name">${captain.name}</div>
                                        <div class="status d-flex">
                                            <i class="material-icons mr-1">person</i> ${captain.role_name}
                                        </div>
                                    </div>
                                </div>
                                <div class="dropdown-divider"></div>`;
                        }
                    }
                });
            }

            // Populate the containers with the generated HTML.
            activeCaptainsContainer.html(activeCaptainsHTML);
            inactiveCaptainsContainer.html(inactiveCaptainsHTML);
            if(countActive == 0){
                activeCaptainsBadgeHTML = '<div class="col mt-2 mr-4 body_2 text-muted">No Active Captains</div>';
            }
            activeCaptainsBadgeContainer.html(activeCaptainsBadgeHTML);
            // Remove the last divider from each list.
            //activeCaptainsContainer.children('.dropdown-divider').last().remove();
            inactiveCaptainsContainer.children('.dropdown-divider').last().remove();

            startCaptainTimers();
        } else {
            $("#captainCard").hide();
        }
    }).catch((err) => {
        console.error("Error Fetching Captain List:", err);
        activeCaptainsContainer.html(`<div class="dropdown-item text-danger">${err.message}</div>`);
        inactiveCaptainsContainer.html('');
    }).finally(() => {
        // Your existing function to hide a global loading indicator.
    });    
}
window.renderCaptainList = renderCaptainList;


let durationIntervalCaptain = null;

function startCaptainTimers() {
    if (durationIntervalCaptain) {
        clearInterval(durationIntervalCaptain);
    }

    const updateAllDurationsCaptain = () => {
        const durationElements = document.querySelectorAll('.cap-time-status');
        
        durationElements.forEach(element => {
            const lastSync = element.dataset.ls;
            if (!lastSync) return;
            element.textContent = formatTimeAgo(lastSync);
        });
    };

    updateAllDurationsCaptain();

    durationIntervalCaptain = setInterval(updateAllDurationsCaptain, 10000);
}

/*Common Function QSR*/
$(document).on("click", "#cust-odr-mdl", function (e) {
    console.log("cust-odr-mdl: ");
    pauseNotiSound();
    $("#noty-noo").hide();
    
    if(config.appModeStatus != 0){
        Toast.fire({
            icon: "error",
            title: "Customer order list not found. App is not in online mode",
        });
        return;
    }

    fetchCustmorOrder();
    $("#cust_order_modal").modal('show');
});

function fetchCustmorOrder(){

    const min = $("#order_mnt").val();

    $("#lastCustOrderMin").html(`${min} minutes`);
    const selectSection = $("#cust_section").val() || 0;

    $.ajax({
        url: ApiBasePath + "get_cust_order_list", 
        type: "POST",
        data: {
            min: min,
            status: 0,
            section: selectSection,
        },
        dataType: "json",
        success: function (data) {
            $("#customer_order_screen").empty();
            if (data.status == 1) {
                var records = data.data;
                localStorage.setItem("customer_online_data", JSON.stringify(records));
                renderCustOrderModal(0);
                $("#no-cust-order").hide();
            } else if (data.status == 0) {
                $("#no-cust-order").show();
                $("#custOrderCount").html('');
            }
        },
        error: function () {
            $("#customer_order_screen").html("");
        },
    });
}

function renderCustOrderModal(orderType) {
    try {
        // Get and validate data from localStorage
        const customerOrders = JSON.parse(localStorage.getItem("customer_online_data")) || [];
        if (!Array.isArray(customerOrders)) {
            console.error("Invalid customer orders data format");
            $("#customer_order_screen").html('<div class="col-12 text-center py-4">No orders found</div>');
            return;
        }

        const currentDate = new Date();
        let htmlContent = "";

        let countCustOrder = 0;
        customerOrders.forEach((order, index) => {
            try {
                if (!IgnorePreOrderIds.includes(parseInt(order.pre_order_id))) {
                    countCustOrder++;

                    // Calculate order total
                    const orderTotal = order.pre_order_data.reduce((total, item) => {
                        return total + (item.price * item.qty);
                    }, 0);

                    // Determine table/order type display
                    let orderLocationDisplay = "-";
                    let tableData = [];
                    if (order.table) {
                        tableData = order.table.split(",");
                    }
                    switch (order.order_type) {
                        case 1: // Dine-in
                        case 3: // Possibly combined type
                            if (tableData.length > 1) {
                                orderLocationDisplay = tableData[1];
                            }
                            break;
                        case 2: // Takeaway
                            orderLocationDisplay = "Takeaway";
                            break;
                        case 4: // Delivery
                            orderLocationDisplay = "Delivery";
                            break;
                    }

                    // Skip if not matching the filter (unless filter is 0 for all)
                    if (orderType !== 0 && order.order_type !== orderType) {
                        console.err("Invalid Order Type "+orderType)
                        return;
                    }

                    const items = order.pre_order_data || [];
                    let itemHtml = "";
                    items.forEach((item, index) => {
                        itemHtml += `<div class="row py-1 body_2 ng800 ">
                                <div class="col d-flex align-items-center">
                                    ${item.item_name}
                                </div> 
                                <div class="col-auto d-flex align-items-center justify-content-end">
                                    X${item.qty}
                                </div>
                            </div>`;
                    });
                    
                    // Generate HTML for each order card
                    htmlContent += `
                        <div class="col-12 px-2 mb-2 cust_card_view">
                            <div class="online_order_box cp">
                                <div class="row">
                                    <div class="col-auto d-flex align-items-center">
                                        ${getTableSvgColorHtml(order.order_type, orderLocationDisplay)}
                                        <p class="body_2_b ng800 ml-2">#${order.pre_order_id}</p>
                                        <div class="time d-flex align-items-center ml-2">
                                            <span class="material-icons-outlined ng500 material-medium mr-1">watch_later</span>
                                            ${calculateTimeSinceAgo(currentDate, order.order_date)}
                                        </div>
                                        
                                    </div>
                                    <div class="col captain_lg ng800 d-flex align-items-center justify-content-end">
                                        <div>
                                            <svg class="checkbox-symbol">
                                                <symbol id="check" viewbox="0 0 12 10">
                                                    <polyline points="1.5 6 4.5 9 10.5 1" stroke-linecap="round" stroke-linejoin="round" stroke-width="2"></polyline>
                                                </symbol>
                                            </svg>
                                            <input type="hidden" id="cust_order_tab_id_${index}" value="${order.pre_order_id}">
                                            <input class="checkbox-input cust_order_check cust_order_id_${order.pre_order_id}" 
                                                id="cust_order_id_${index}" 
                                                value="${order.pre_order_id}" 
                                                name="cust_order_id_${index}" 
                                                type="checkbox">
                                            <label class="checkbox subtitle_2 neutral_700" for="cust_order_id_${index}"  style="width:34px;">
                                                <span>
                                                    <svg width="12px" height="10px">
                                                        <use xlink:href="#check"></use>
                                                    </svg>
                                                </span>
                                                <span></span>
                                            </label>
                                        </div>
                                    </div>
                                </div>
                                <div class="row pt-2">
                                    <div class="col-auto body_2_b ng800 d-flex align-items-center">
                                        <span class="material-icons ng500 material-medium mr-1">person</span>
                                        <span class="name">${order.cust_name || 'N/A'}</span>
                                    </div>
                                    <div class="col d-flex align-items-center justify-content-end">
                                        <button class="outline_btn btn btn-sm ml-2" style="padding: 3px;" onclick="confirmDeleteOnlineOrder(${order.pre_order_id})">
                                            <span class="material-icons material-large ng500">delete</span>
                                        </button>
                                        ${order.order_type == 1 || order.order_type == 3 ?
                                        `<button class="btn primary_btn btn-sm ml-2 p-1" onclick="addCustOrder(${tableData[0]}, ${order.pre_order_id})">
                                            <span class="material-icons material-medium">add</span>
                                        </button>` : '' }
                                    </div>
                                </div>
                                <div class="cust-item-list">
                                    ${itemHtml}
                                </div>
                            </div>
                        </div>`;
                }

            } catch (error) {
                console.error(`Error processing order ${order.pre_order_id}:`, error);
            }
        });
        
        $("#custOrderCount").html(`(${countCustOrder})`);

        // Update the DOM or show empty state
        if (htmlContent) {
            $("#customer_order_screen").html(htmlContent);
        } else {
            $("#customer_order_screen").html('<div class="col-12 text-center py-4">No orders matching the filter</div>');
        }

    } catch (error) {
        console.error("Error in filterOrderType:", error);
        $("#customer_order_screen").html('<div class="col-12 text-center py-4">Error loading orders</div>');
    }
}

function addCustOrder(tableId, orderId) {
    console.log("run addCustOrder")
    $(`.resto-tbl-card[data-tbl-id='${tableId}']`).trigger("click"); 
    $(".cust_order_check").prop("checked", false); 
    preOrderIds = [];
    preOrderIds.push(parseInt(orderId));
    const tableBtn = $(`.common_btn[table_id='${tableId}']`);    
    const isNOC = tableBtn.data('noc') == 1 ? 1 : 0;  // or .attr('data-noc')    
    if(isNOC != 1) {
        renderCustOrderItems(orderId, isNOC);
    }
    $("#cust_order_modal").modal('hide');
}
window.addCustOrder = addCustOrder;

function renderCustOrderItems(orderId) {
    try {
        const customerData = JSON.parse(localStorage.getItem("customer_online_data") || "[]");
        
        const targetOrder = customerData.find(order => order.pre_order_id == orderId);
        
        if (!targetOrder) {
            console.warn(`Order ${orderId} not found`);
            return;
        }

        $("#customer_name").val(targetOrder.cust_name || '');
        $("#customer_mobile").val(targetOrder.cust_mobile || '');
        
        if (targetOrder.order_type == 4) {
            $("#customer_address").val(targetOrder.cust_add || '');
        }

        targetOrder.pre_order_data.forEach(item => {
            customer_add_item(
                item.item_id,
                item.item_name,
                item.item_name_loc || '',
                item.kot_sp_inst || '',
                item.price,
                item.qty,
                item.sp_inst || '',
                item.item_tax || 0
            );
        });

    } catch (error) {
        console.error("Error rendering customer order:", error);
        Toast.fire({
            icon: "error",
            title: "Failed to load order details",
        });
    }
}

function addCustOrderToTableOrder() {
    if (!preOrderIds || preOrderIds.length === 0) {
        console.log("No pre-order IDs found to process.");
        return;
    }

    console.log("preOrderIdspreOrderIdspreOrderIdspreOrderIds : ", preOrderIds)
    let customerOnlineData;
    try {
        const storedData = localStorage.getItem("customer_online_data");
        if (!storedData) {
            console.warn("localStorage 'customer_online_data' not found.");
            return;
        }
        customerOnlineData = JSON.parse(storedData);
        if (!Array.isArray(customerOnlineData)) {
            console.error("localStorage 'customer_online_data' is not an array.");
            return;
        }
    } catch (e) {
        console.error("Error parsing 'customer_online_data' from localStorage:", e);
        return;
    }

    const customerDataMap = new Map();
    customerOnlineData.forEach(customerEntry => {
        if (customerEntry.pre_order_id) {
            customerDataMap.set(customerEntry.pre_order_id, customerEntry);
        }
    });

    for (const orderId of preOrderIds) { 
        const customerEntry = customerDataMap.get(parseInt(orderId));

        if (customerEntry) {
            $("#customer_name").val(customerEntry.cust_name);
            $("#customer_mobile").val(customerEntry.cust_mobile);
            
            if (customerEntry.order_type === 4) {
                $("#customer_address").val(customerEntry.cust_add);
            }

            if (Array.isArray(customerEntry.pre_order_data)) {
                for (const orderItemData of customerEntry.pre_order_data) { // Renamed for clarity
                    customer_add_item(
                        orderItemData.item_id,
                        orderItemData.item_name,
                        orderItemData.item_name_loc, // Assuming this is present
                        orderItemData.kot_sp_inst,   // Assuming this is present
                        orderItemData.price,
                        orderItemData.qty,
                        orderItemData.sp_inst,       // Assuming this is present
                        orderItemData.item_tax       // Assuming this is present
                    );
                }
            } else {
                 console.warn(`Pre-order data for order ID ${orderId} is not an array or missing.`);
            }
        } else {
            console.warn(`Customer data for pre_order_id ${orderId} not found in localStorage.`);
        }
    }
    //preOrderIds = [];
}
window.addCustOrderToTableOrder = addCustOrderToTableOrder

function customer_add_item(
    item_id,
    item_name,
    item_name_loc,
    kot_sp_inst,
    price,
    qty,
    sp_inst,
    item_tax
) {
    $(".item_id" + item_id).addClass("select_item");

    if (GlobalOrderType == 1) {
        $(".kot_save_details").removeClass("hide");
    } else {
        $(".kot_save_details").addClass("hide");
    }

    var countRow = $("#new_kot_wise_details tr").length;
    var countRowcnt = countRow + 1;
    var emptyvalue = ""; //kot_sp_inst;
    var item_id = item_id;
    var item_name = item_name;
    var price = price;
    var delivery_time = 0;
    var total = parseInt(qty) * parseInt(price);
    var item_tax_data = item_tax;

    var html_data = "";
    html_data +=
        '<tr class="itm' +
        countRowcnt +
        "  " +
        (countRowcnt == 1 ? "active" : "") +
        '">' +
        '<td class="item_line_tb" scope="row" width="60%">';
    html_data +=
        '<input type="hidden" value="' +
        item_id +
        '" class="items_names" name="item_id[]">';
    html_data +=
        '<input type="hidden" value="' +
        item_name +
        '" class="items_names_value" name="items_names_value[]">';
    html_data +=
        '<input type="hidden" value="' +
        price +
        '" class="item_price" name="price[]">';
    html_data +=
        '<input type="hidden" value="' +
        delivery_time +
        '" class="delivery_time" name="delivery_time[]">';
    html_data +=
        '<input type="hidden" class="item_instruction" name="item_instruction[]" id="item_instruction' +
        countRowcnt +
        '" value="'+kot_sp_inst+'" >';
    html_data +=
        '<input type="hidden" class="kot_id" name="kot_id[]" id="kot_id' +
        countRowcnt +
        '" value="0" >';
    html_data +=
        '<input type="hidden" class="itm_rncv" name="rncv_arr[]" id="rncv_v' +
        countRowcnt +
        '" value="0" >';
    html_data +=
        '<input type="hidden" class="item_tax" name="item_tax_arr[]" id="item_tax' +
        countRowcnt +
        "\" value='" +
        item_tax_data +
        "' >";

    html_data +=
        '<div class="d-flex flex-column">' +
        '<div class="d-flex align-items-center justify-content-start">' +
        '<span class="material-icons-outlined cp primary_500" onclick="delete_kot_item(' +
        countRowcnt +
        "," +
        item_id +
        ',0)">delete </span>' +
        '<span class="material-icons-outlined cp" onclick="add_sp_inst(\'' +
        item_name +
        "','" +
        countRowcnt +
        "'," +
        item_id +
        ",'" +
        emptyvalue +
        "')\" > edit_note </span></span>" +
        '<span role="button" style="cursor: pointer;" class="d-flex align-items-center justify-content-start"><span class="body_2 neutral_600 text_30_char" data-toggle="tooltip" data-placement="bottom" title="' + item_name + '">' +
        item_name +
        "</span>" +
        
        "</div>" +
        '<p class="captain_lg primary_500 mt-0 pl-5 spitm' +
        countRowcnt +
        '">' +
        kot_sp_inst +
        "</p>" +
        "</div>" +
        "</td>" +
        '<td class="item_line_tb body_2 neutral_600  text-left" width="25%" >' +
        '<div class="d-flex align-items-center justify-content-center">' +
        '<button id="minus" onclick="minus_qty(' +
        countRowcnt +
        ')"><span class="material-icons-round icon_font_16 neutral_500" >remove </span></button>' +
        '<input type="text"  size="3" class=" item_' +
        item_id +
        " input-value line_height_22 items_qtys qty" +
        countRowcnt +
        ' text-center" value="' +
        qty +
        '" name="qty_add_item[]"  onchange="change_qty(\'' +
        countRowcnt +
        "');\">" +
        '<button id="plus" onclick="plus_qty(' +
        countRowcnt +
        ')"><span class="material-icons-round icon_font_16 neutral_500">add </span></button></div>' +
        '<span class="xyz hide" id="price_amount' +
        countRowcnt +
        '">' +
        price +
        "</span>" +
        "</td>" +
        '<td class="item_line_tb" style="text-align: right;" width="15%" > <p name="totalamount[]" class="captain_lg neutral_500 mb-0 unitprice' +
        countRowcnt +
        '" id="totalamount' +
        countRowcnt +
        '" data-row="' +
        countRowcnt +
        '">' +
        parseFloat(price).toFixed(2) +
        '</p><p name="totalamount[]" class="Subtitle_2 neutral_700 total_price  mb-0 subtotalprice' +
        countRowcnt +
        '" id="totalamount' +
        countRowcnt +
        '" data-row="' +
        countRowcnt +
        '">' +
        parseFloat(total).toFixed(2) +
        "</p></td>" +
        "</tr>";

    $("#new_kot_wise_details").append(html_data);
    //calculation all item
    cal_item();
    if (GlobalOrderType == 2) {
    $(".pos-order-container .create_inv_btn").attr("disabled", false);
    }
    $("#main_table_header").removeClass("hide");
}

function ignore_order() {
    preOrderIds = [];
    //check check box and get value
    $(".cust_order_check").each(function () {
        $(this).prop("checked", false);
    });
    $("#orde_cancel_id").hide();
    $("#add_order_id").hide();
}
window.ignore_order = ignore_order;

function add_to_order() {
    preOrderIds = [];
    //check check box and get value
    $(".cust_order_check").each(function () {
        if ($(this).prop("checked")) {
            preOrderIds.push(parseInt($(this).val()));
        }
    });

    
    if(preOrderIds.length == 0) {
        Toast.fire({
            icon: "error",
            title: "Please select atleast one order.",
        });
        return false;
    }
    $("#place_order_modal").modal();
    display_all_tabs();
}
window.add_to_order = add_to_order;

function choose_table(table_id, tblStatus, order_type, tab_type, section_id) {
    //console.log(table_id, tblStatus,"choose table");
    changeSection(section_id);
    $("#cust_order_modal").modal('hide');
    $("#inv_ncv").val(0);

    selectedTableId = table_id;
    selectedSectionId = section_id;

    GlobalTabType = tab_type;
    GlobalOrderType = order_type;
    let ptId = 0;
 
    if(localStorage.getItem('sections')){
        const sections = JSON.parse(localStorage.getItem('sections'));
        const section = sections.find((o) => {
            //console.log("o:", o.id, sectionId, o);
            return o.id == selectedSectionId;
        });
        ptId = section.id;
    }
    const currentPtid = $("#price_template_id").val();
    if(currentPtid != ptId || !$("#all_category_items").hasClass('loaded')){
        get_df_menu(ptId, true);
    }

    if (tblStatus == 1 || tblStatus == 2 || tblStatus == 3) {
        //console.log(tabType);
        if (GlobalTabType == 1) {
            $(".room_dine_name").html("Table No:");
            $(".vw-tt-dr .roomIcon").addClass("hide");
            $(".vw-tt-dr .dineInIcon").removeClass("hide");
        }else if (GlobalTabType == 3) {
            $(".room_dine_name").html("Room No:");
            $(".vw-tt-dr .dineInIcon").addClass("hide");
            $(".vw-tt-dr .roomIcon").removeClass("hide");
        }
        var html_data = "";

        // Loop through GlobTables and construct HTML options
        GlobTables.forEach(tableData => {
            const { id: tblId, section_id, tab_label, tab_status } = tableData;

            // Check if the table should be selected and if it matches the conditions
            const isSelected = tblId == selectedTableId ? "selected" : "";
            const isValidSection = selectedSectionId == section_id && tab_status != 4 && tab_status != 5;

            // If the table is in the selected section and status is valid, create an option
            if (isValidSection) {
                html_data += `<option value="${tblId}" ${isSelected}>${tab_label}</option>`;
            }
        });

        $("#room_dine_select").html(html_data);
        reset_new_kot_details();
    }

    $(".kot_box_content").removeClass(function() {
        return "tabType1 tabType2 tabType3 tabType4";
    });
        
    $(".grand_total").html("0.00");
    $("#grand_total").val("0.00");
    if (tblStatus == 1) {

         if (GlobalOrderType == 1) {
            $(".vw-tt-dr").removeClass("hide");
            $(".vw-tt-sk").addClass("hide");
        } else {
            $(".vw-tt-dr").addClass("hide");
            $(".vw-tt-sk").removeClass("hide");
        }

        //add_kot_header();
        GlobalRunningOrderId = 0;
        $(".create_inv_btn").attr("disabled", true);
        $(".event").addClass("event_ptr");

        $("#order_timer_id").html("0");
        //$("#posOrderModal").modal("show");
        /* $(".left-pos-container").hide();
        $(".sales-inv-container").hide();
        $(".pos-order-container").show(); */
        ShowPOSOrderScreen();
        $(".kot_box_content").addClass("tabType"+GlobalTabType);
        addCustOrderToTableOrder();
    } else if (tblStatus == 2 || tblStatus == 3) {

        // show hide dine in and takeaway
        $(".vw-tt-dr").removeClass("hide");
        $(".vw-tt-sk").addClass("hide");
        $(".create_inv_btn").attr("disabled", false);
        $(".event").removeClass("event_ptr");

        getKotDetails(selectedTableId);
        addCustOrderToTableOrder();
    }

    //receipt button hide show
    $(".after_order").addClass("hide");
    $(".before_order").removeClass("hide");
    $(".dine-in-btn").addClass("hide");

    $(".edit_inv_title").addClass("hide");
    /* $(".edit_inv_title .edit_inv_id").html(""); */
    $(".tab-bar").removeClass("disabled");
    display_all_rcpt_channel();

    $("#place_order_modal").modal("hide");  
}
window.choose_table = choose_table;

function display_all_tabs() {

    //console.log("====display_all_tabs");
    $(".onl-secction").html("");

    // Loop through GlobTables and construct HTML options
    GlobTables.forEach(tableData => {
        const { id: tableId, section_id, tab_label, tab_type, order_type, tab_status, tat } = tableData;

        // Check if the table should be selected and if it matches the conditions
        var tblClass = "";
        switch(tab_status){
            case 1:
                tblClass = 'free-tbl'
            break;
            case 2:
                tblClass = 'running-tbl'
            break;
            case 3:
                tblClass = 'close-tbl'
            break;
            case 4:
                tblClass = 'reserve-tbl'
            break;
            case 5:
                tblClass = 'pending-rc-tbl'
            break;
            default:
                tblClass = "unknown-tbl"
            break;
        }

        if (tab_status == 1 || tab_status == 2) {
            const html_tbl =
                    '<div class="onl-tbl-col col-2 p-0" onclick="choose_table(' +
                    tableId +
                    "," +
                    tab_status +
                    "," +
                    order_type  +
                    "," +
                    tab_type  +
                    "," +
                    section_id  +
                    ')">' +
                    '<div class="p-1">' +
                    '<button class="btn tbl-card  ' +
                    tblClass +
                    '">' +
                    tab_label +
                    '<span class=""></span></button>' +
                    "</div>" +
                    "</div>";
            $("#section"+section_id+"_body").append(html_tbl);
        }
    });
}

/* function open_noc_order(table_id){
    var min = $("#order_mnt").val() ?? 30;

    $.ajax({
        url: ApiBasePath + "get_cust_order_list",
        type: "POST",
        data: {
            min: min,
            status: 0,
            tab_ids: table_id,
        },
        dataType: "json",
        success: function (resp) {
            html_data = "";
            if (resp.status == 1) {
                var customer_data = resp.data;
                for (j = 0; j < customer_data.length; j++) {
                    preorder_id_array.push(customer_data[j].pre_order_id)
                    $("#customer_name").val(customer_data[j].cust_name);
                    $("#customer_mobile").val(customer_data[j].cust_mobile);
                    if (customer_data[j].order_type == 4) {
                        $("#customer_address").val(customer_data[j].cust_add);
                    }
                    for ( var k = 0; k < customer_data[j].pre_order_data.length; k++ ) {
                        order_data = customer_data[j].pre_order_data[k];
                        //console.log(order_data);
                        customer_add_item(
                            order_data.item_id,
                            order_data.item_name,
                            order_data.item_name_loc,
                            order_data.kot_sp_inst,
                            order_data.price,
                            order_data.qty,
                            order_data.sp_inst,
                            order_data.item_tax
                        );
                    }
                }
            } else {
                alert("Not found Customer Order");
            }
        },
        error: function () {
            $("#customer_order_screen").html("");
        },
    });
} */

function confirmDeleteOnlineOrder(preOrderID) {
    $("#pre_onl_order_no").val(`#${preOrderID}`);
    $("#del_pre_onl_id").val(preOrderID);
    $("#cnfm_del_onl_order_modal").modal();
}
window.confirmDeleteOnlineOrder = confirmDeleteOnlineOrder;

function del_onl_order(){
    const preOrderID = $("#del_pre_onl_id").val();
    if(preOrderID && preOrderID != 0){
        var url = ApiBasePath + "update_cust_order_done";
        $.ajax({
            url: url,
            type: "POST",
            data: {
                pre_order_ids: preOrderID,
                status: 9
            },
            dataType: "json",
            beforeSend: function () {},
            success: function (data) {
                if (data.status == 1) {
                    Toast.fire({
                        icon: "success",
                        title: "Successfully Deleted Order.",
                    });
                    fetchCustmorOrder();
                }else {
                    Toast.fire({
                        icon: "error",
                        title: data.message,
                    });
                }
            },
            error: function () {},
        });
    }
}
window.del_onl_order = del_onl_order;
