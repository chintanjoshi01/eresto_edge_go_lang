
import { ErestoLogin } from "../../wailsjs/go/main/App.js";
import { LastSyncDecline, LastSyncRestore } from "../../wailsjs/go/main/App.js";

$(document).ready(function () {
  $(document).on('click',"#decline-last-sync", function(){
      LastSyncDecline().then(result => {
        if (result?.error) {
          Toast.fire({
            icon: "error",
            title: "Last Sync Decline Failed: " + result.message
          });
          return;
        }
        if (result?.success) {
          $("#pendingInvoicesAlertModal").modal("hide");
          window.location.hash = "#dashboard";
      }
    }).catch(err => {
      alert("Network or internal error: " + (err.message || "Unknown error"));
      console.error(err);
    });
});

$(document).on('click',"#restore-last-sync", function(){
    LastSyncRestore().then(result => {
      if (result?.error) {
        Toast.fire({
          icon: "error",
          title: "Last Sync RestoreFailed: " + result.message
        });
        return;
      }
      if (result?.success) {
        $("#pendingInvoicesAlertModal").modal("hide");
        window.location.hash = "#dashboard";
      }
    }).catch(err => {
      alert("Network or internal error: " + (err.message || "Unknown error"));
      console.error(err);
    });
});
});
export function init() {
    console.log("Login page script initialized.");
    const loginForm = document.getElementById("loginForm");
    const errorMessageElement = document.getElementById("login-error-message");

    if (loginForm) {
        loginForm.addEventListener("submit", async (e) => {
            e.preventDefault();
            errorMessageElement.style.display = "none"; // Hide previous errors

            const username = $("#username").val(); 
            const password = $("#password").val(); 

            if (!username || !password) {
              errorMessageElement.textContent = "Please enter both username and password.";
              errorMessageElement.style.display = "block";
              return;
            }

            submitLoginForm(username, password, errorMessageElement);

        });
    }
}