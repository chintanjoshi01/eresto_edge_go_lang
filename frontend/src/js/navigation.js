// This array will act as our navigation stack.
// Each entry represents an active UI state or modal, with associated cleanup/action functions.
window.uiStateStack = []; 

// Constants for identifying different UI states/contexts
const UI_CONTEXT = {
    REPORT_SCREEN: 'report-screen',
    POS_ORDER_SCREEN: 'pos-order-screen',
    BOOTSTRAP_MODAL: 'bootstrap-modal',
    ADD_KOT_SCREEN: 'add-kot-screen',
    EDIT_KOT_SCREEN: 'edit-kot-screen',
};
window.UI_CONTEXT = UI_CONTEXT;

/**
 * Pushes a new UI context onto the stack.
 * @param {string} contextId A unique ID from UI_CONTEXT.
 * @param {Object} handlers An object containing key handlers and lifecycle actions.
 *                          e.g., {
 *                                 onEsc: function() {},
 *                                 onEnter: function() {},
 *                                 keyHandlers: {
 *                                     'F1': function() { console.log('F1 pressed in this context'); },
 *                                     'Ctrl+S': function() { console.log('Ctrl+S pressed'); }
 *                                 },
 *                                 onShow: function() { $('#someInput').focus(); }
 *                              }
 */
function pushUIState(contextId, handlers) {
    // Merge default handlers with provided ones
    const defaultHandlers = {
        onEsc: null,
        onEnter: null,
        keyHandlers: {}, // Empty map by default
        onShow: null,
        onHide: null // Optional: action when this state is popped/hidden
    };
    const state = {
        id: contextId,
        ...defaultHandlers, // Apply defaults first
        ...handlers         // Override with provided handlers
    };

    uiStateStack.push(state);
    console.log(`UI State Pushed: ${contextId}. Stack size: ${uiStateStack.length}`);
    if (state.onShow) {
        state.onShow(); // Execute onShowAction immediately when pushed
    }
}
window.pushUIState = pushUIState;

/**
 * Pops the current UI context from the stack and executes its Esc action/onHide action.
 */
function popUIState() {
    if (uiStateStack.length > 0) {
        console.log("Current UI State before pop:", getCurrentUIStateId(), uiStateStack);

        const currentState = uiStateStack.pop();
        console.log(`UI State Popped: ${currentState.id}. Stack size: ${uiStateStack.length}`);
        
        console.log("Current UI State after pop:", getCurrentUIStateId(), uiStateStack);
        // Execute the Esc action for the state being popped (simulates button click)
        if (currentState.onEsc) {
            currentState.onEsc();
        }
        // Execute the onHide action for general cleanup/state reset when popped
        if (currentState.onHide) {
            currentState.onHide();
        }

        // If there's a previous state, activate its onShowAction (e.g., re-focus input)
        if (uiStateStack.length > 0) {
            const previousState = uiStateStack[uiStateStack.length - 1];
            if (previousState.onShow) {
                previousState.onShow();
            }
        }
        
    } else {
        console.log("UI State Stack is empty. No more states to pop.");
        alert("No more screens to go back to. Exiting app (demo).");
    }
}
window.popUIState = popUIState;

/**
 * Gets the ID of the current active UI state.
 */
function getCurrentUIStateId() {
    if (uiStateStack.length > 0) {
        return uiStateStack[uiStateStack.length - 1].id;
    }
    return null;
}

/**
 * Gets the current active UI state object.
 */
function getCurrentUIState() {
    if (uiStateStack.length > 0) {
        return uiStateStack[uiStateStack.length - 1];
    }
    return null;
}
// Helper to normalize key combinations (e.g., "Shift+A", "Ctrl+S", "F1")
function normalizeKeyEvent(event) {
    let key = event.key;
    if (event.code.startsWith('F')) { // Use event.code for F-keys for consistency
        key = event.code;
    }

    let modifiers = [];
    if (event.ctrlKey) modifiers.push('Ctrl');
    if (event.shiftKey) modifiers.push('Shift');
    if (event.altKey) modifiers.push('Alt');
    if (event.metaKey) modifiers.push('Meta'); // For Cmd key on Mac

    if (modifiers.length > 0) {
        // Sort modifiers to ensure consistent key like "Ctrl+Shift+S" vs "Shift+Ctrl+S"
        return [...modifiers.sort(), key.toUpperCase()].join('+');
    }
    return key.toUpperCase();
}

$(document).on('keydown', ".modal", function(event) {
    /* console.log("Modal keydown event:", event.key, "Code:", event.code);
    const isBootstrapModalOpen = $('.modal.show').length > 0;
    console.log("Keydown event:", event.key, "Code:", event.code, "isBootstrapModalOpen:", isBootstrapModalOpen); */
    event.stopPropagation(); // Prevent keydown events in modals from bubbling up
});


$(document).on('keydown', function(event) {

    const currentState = getCurrentUIState();
    if (!currentState) {
        return; // No active UI state, do nothing
    }

    const normalizedKey = normalizeKeyEvent(event);

    if (event.key === 'Escape' || event.keyCode === 27) {
        event.preventDefault();
        popUIState(); // Calls the onEscAction of the current state
        return; // Handled
    } else if (event.key === 'Enter' || event.keyCode === 13) {
        /* // If Enter is pressed in an input, let it do its default (submit form, new line)
        if (!$(event.target).is('input, textarea, select')) {
            event.preventDefault(); // Prevent default browser behavior if not typing
            if (currentState.onEnter) {
                currentState.onEnter();
                return; // Handled
            }
        } else {
            // If focused on an input and it's the Enter key:
            // You might want to trigger a 'submit' on the form, or move to the next input.
            // This is often handled by specific form listeners or input behaviors.
            // For now, let default input Enter behavior proceed if an input is focused.
            return; 
        } */
    }

    // --- Check for other custom key handlers in the current UI state ---
    if (currentState.keyHandlers && typeof currentState.keyHandlers[normalizedKey] === 'function') {
        event.preventDefault(); // Prevent default browser action for this shortcut
        currentState.keyHandlers[normalizedKey](); // Execute the specific handler
        console.log(`Shortcut: ${normalizedKey} executed in context: ${currentState.id}`);
        return; // Handled
    }

});

let isBootstrapModalClosingViaEsc = false;

$(document).on('show.bs.modal', function(e) {
    
    pushUIState(
        UI_CONTEXT.BOOTSTRAP_MODAL,
        {
            onEsc: null,
            onShow: function() { 
                console.log("Bootstrap Modal is active. Focusing input.");
            },
            onHide: function() { 
                console.log("Bootstrap Modal: Performing onHide cleanup (e.g., reset form).");
            }
        }
    );
    console.log("Bootstrap Modal opened, state pushed.");
});

$(document).on('hidden.bs.modal', function(e) {
    if (getCurrentUIStateId() === UI_CONTEXT.BOOTSTRAP_MODAL) {        
        uiStateStack.pop(); 
        console.log("Bootstrap Modal hidden, state popped from stack.");
    }
});

function ShowPOSOrderScreen(){
    $(".left-pos-container").hide();
    $(".sales-inv-container").hide();
    $(".pos-order-container").show();
    if (getCurrentUIStateId() === UI_CONTEXT.POS_ORDER_SCREEN) {    
        return; // Already in POS Order Screen, do nothing
    }
    uiStateStack = [];
    pushUIState(
        UI_CONTEXT.POS_ORDER_SCREEN,
        {
            onEsc: function() { 
                back_home_screen();
            },
            onShow: function() { 
                console.log("Dashboard Left Screen is active.");
            }
        }
    );
}
window.ShowPOSOrderScreen = ShowPOSOrderScreen;

function ShowInvoiceReportScreen(){
    if (getCurrentUIStateId() === UI_CONTEXT.REPORT_SCREEN) {    
        return; // Already in Report Screen, do nothing
    }
    uiStateStack.pop();
    pushUIState(
        UI_CONTEXT.REPORT_SCREEN,
        {
            onEsc: function() { 
                hideReportScreen();
            },
            onShow: function() { 
                console.log("Dashboard Report Screen is active.");
            }
        }
    );
}
window.ShowInvoiceReportScreen = ShowInvoiceReportScreen;

function ShowAddKotScreen(){
    if (getCurrentUIStateId() === UI_CONTEXT.ADD_KOT_SCREEN) {    
        return; // Already in Add KOT Screen, do nothing
    }
    pushUIState(
        UI_CONTEXT.ADD_KOT_SCREEN,
        {
            onEsc: function() { 
                cancel_main_kot();
            },
            onShow: function() {
                console.log("Dashboard Add KOT Screen is active.");
            }
        }
    );
}
window.ShowAddKotScreen = ShowAddKotScreen;

function ShowEditKotScreen(){
    if (getCurrentUIStateId() === UI_CONTEXT.EDIT_KOT_SCREEN) {    
        return; // Already in Edit KOT Screen, do nothing
    }
    pushUIState(
        UI_CONTEXT.EDIT_KOT_SCREEN,
        {
            onEsc: function() { 
                $(".clk-kot-cancel:visible").trigger("click");
            },
            onShow: function() {
                console.log("Dashboard Edit KOT Screen is active.");
            }
        }
    );
}
window.ShowEditKotScreen = ShowEditKotScreen;

function ClearAllUIStates() {
    uiStateStack = [];
    console.log("All UI States cleared.");
}
window.ClearAllUIStates = ClearAllUIStates;

function CurrentUIStateClear(clearUIName = null) {
    console.log("Current UI State Start CurrentUIStateClear", uiStateStack, clearUIName, getCurrentUIStateId());
    if (uiStateStack.length > 0) {
        if(clearUIName) {
            if(getCurrentUIStateId() === clearUIName) {
                uiStateStack.pop();
            }
        } else {
            uiStateStack.pop();
        }        
    }
    console.log("Current UI State cleared if matched.", uiStateStack);
}
window.CurrentUIStateClear = CurrentUIStateClear;