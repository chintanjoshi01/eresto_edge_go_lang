
import { GetCaptainList, GetCaptainDetails, DisconnectCaptain } from "../../wailsjs/go/main/App.js";

window.SelectedCaptain = 0
export function init() {
    $(document).ready(function () {

        $(document).off("click", ".captain-tr").on("click", ".captain-tr", function (e) {
            e.preventDefault();
            $(".captain-tr").removeClass("active");
            $(this).addClass("active");
            const captainId = $(this).data('captain-id');
            SelectedCaptain = captainId;
            console.log("Network is offline");
            getCaptainDetails(captainId);
        });

        $(document).off("input", "#searchCaptain").on("input", "#searchCaptain", function (e) {
            const searchQuery = $(this).val().toLowerCase();
            $("#captainList .captain-tr").each(function() {
                const captainName = $(this).find('.name').text().toLowerCase();
                if (captainName.includes(searchQuery)) {
                    $(this).show();
                } else {
                    $(this).hide();
                }
            });
        });
    });

    function getCaptainDetails(captainId){
        window.showLoading();
        GetCaptainDetails(captainId).then((response) => {
            console.log("GetCaptainList resData : ", response);
            if (!response.success) {
                throw new Error("Failed to fetch Captain List: " + (response.error || "Unknown error"));
            }
            const data = response.data;
            const captain = data?.captain || {};
            var captainQRhtml = '';
            if(!captain.is_connected){ 
                captainQRhtml += `
                    <div class="row">
                        <div class="col-6 pr-1">
                            <div class="card card-box-shdw captain-details-card">
                                <div class="card-body text-center d-flex flex-column align-items-center justify-content-center">
                                    <h4 class="mb-0">${captain.name}</h4>
                                    <p class="text-muted mb-4">${captain.role_name}</p>
                                    <img src="${captain.qr_image}" class="qr-img" alt="QR Code" class="mb-3">
                                    <br/>
                                    <div class="py-2 px-4 d-inline-block mb-4">
                                        <span class="text-muted">Scan from connect Captain</span>
                                    </div>
                                    <div class="border rounded py-2 px-4 d-inline-block mb-4">
                                        <span class="font-weight-bold">${captain.user_name}</span>
                                    </div>
                                </div>
                            </div>
                        </div>
                        <div class="col-6 pl-1">
                            <div class="card card-box-shdw captain-details-card">
                                <div class="card-header white_bg border-0 pt-4">
                                    <div class="font-weight-bold subtitle_1_lg pb-1">Connection Details</div>
                                    <div class="text-muted">Use these details to connect from the eresto Captain app if QR scanning is not available.</div>
                                </div>
                                <div class="card-body">
                                    <div class="border-bottom rounded py-2 mb-4">
                                        <p class="mb-0">IP Address</p>
                                        <p class="mb-0 subtitle_1_lg">${captain.ip_address}</p>
                                    </div>
                                    <div class="border-bottom rounded py-2 mb-4">
                                        <p class="mb-0">Port Number</p>
                                        <p class="mb-0 subtitle_1_lg">${captain.port}</p>
                                    </div>
                                    <div class="border-bottom rounded py-2 mb-4">
                                        <p class="mb-0">Wi-Fi SSID</p>
                                        <p class="mb-0 subtitle_1_lg">${captain.wifi_ssid}</p>
                                    </div>
                                    <div class="border-bottom rounded py-2 mb-4">
                                        <p class="mb-0">User ID</p>
                                        <p class="mb-0 subtitle_1_lg">${captain.id}</p>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>`;
            } else {
                captainQRhtml += `
                    <div class="card card-box-shdw captain-details-card">
                        <div class="card-body text-center d-flex flex-column align-items-center justify-content-center">
                            <h4 class="mb-0">${captain.name}</h4>
                            <p class="text-muted mb-4">${captain.role_name}</p>
                            <div class="card border">
                                <div class="card-body">
                                    <div class="row">
                                        <div class="col-auto border-right d-flex align-items-center">
                                            <span class="font-weight-bold mr-2">Connected</span>
                                            <span class="badge badge-success">Active</span>
                                        </div>

                                        <div class="col border-right text-left">
                                            <small class="text-muted d-block">Login Device: <span class="text-dark">${captain.device_info}</span></small>
                                            <small class="text-muted">IMEI No: <span class="text-dark">${captain.IMEI}</span></small>
                                        </div>

                                        <div class="col-auto d-flex align-items-center">
                                            <button class="btn primary_btn btn-sm" onClick="disconnectCaptain(${captain.id});">Disconnect</button>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </div>`;
            }

            $("#captainDetails").html(captainQRhtml);
        }).catch((err) => {
            console.error("Error Fetch Captain Details:", err);
        }).finally(() => {
            hideLoading();
        });
    }

    function initCaptain(){
        window.showLoading(3);
        GetCaptainList().then((response) => {
            console.log("GetCaptainList resData : ", response);
            if (!response.success) {
                throw new Error("Failed to fetch Captain List: " + (response.error || "Unknown error"));
            }
            const data = response.data;
            const captainList = data?.captain_list || [];
            var html = "";
            captainList.forEach((captain, index) => {
                console.log("captain : ", captain);
                let addClass = "";
                if(SelectedCaptain != 0){
                    if(SelectedCaptain == captain.id){
                        addClass = "active";
                    }
                } else if(SelectedCaptain == 0 && index == 0) {
                    SelectedCaptain = captain.id
                    addClass = "active";
                }
                if(captain.is_visible){
                    html += `<div class="captain-tr ${addClass}" data-captain-id="${captain.id}">
                        <div class="row no-gutters">
                            <div class="col-auto d-flex">
                                <img src="./assets/images/captain-avtar.svg" alt="captain" />
                            </div>
                            <div class="col pl-3">
                                <h4 class="name">${captain.name}</h4>
                                <p class="role">${captain.role_name}</p>
                            </div>
                            ${captain.is_connected ?
                            `<div class="col-auto pl-1 d-flex align-items-center">
                                <span class="text-connected">CONNECTED</span>
                            </div>` : ''}
                        </div>
                    </div>`;
                }
            });
            $("#captainList").html(html);
            if(SelectedCaptain != 0){
                getCaptainDetails(SelectedCaptain);
            }
        }).catch((err) => {
            console.error("Error Fetch Captain List:", err);
        }).finally(() => {
            hideLoading(3);
        });
    }
    window.initCaptain = initCaptain;

    initCaptain();

    function disconnectCaptain(captainId){
        window.showLoading();
        DisconnectCaptain(captainId).then((response) => {
            console.log("DisconnectCaptain resData : ", response);
            if (!response.success) {
                throw new Error("Failed to Disconnect Captain: " + (response.error || "Unknown error"));
            }
            initCaptain();
        }).catch((err) => {
            console.error("Error Disconnect Captain:", err);
        }).finally(() => {
            hideLoading();
        });
    }
    window.disconnectCaptain = disconnectCaptain;
}
