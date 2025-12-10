package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"sort"

	"eresto_pos/backend/database"
)

type Items struct {
	Id             int     `db:"id"`
	ItemCatId      int     `db:"item_cat_id"`
	IsNonveg       int     `db:"is_nonveg"`
	ItemName       string  `db:"item_name"`
	ItemPrice      float64 `db:"item_price"`
	KitchenCatId   int     `db:"kitchen_cat_id"`
	MenuType       int     `db:"menu_type"`
	SpInst         string  `db:"sp_inst"`
	PriceTmpl      string  `db:"price_tmpl"`
	IsFsi          int     `db:"is_fsi"`
	ItemTax        string  `db:"item_tax"`
	TaxIds         string  `db:"tax_ids"`
	TaxTmplId      int     `db:"tax_tmpl_id"`
	TaxTmplMastId  int     `db:"tax_tmpl_mast_id"`
	DeliveryTime   int     `db:"delivery_time"`
	IsNotAvailable int     `db:"is_na"`
}

// Define your tax struct
type ItemTax struct {
	TaxID int     `json:"tax_id"`
	Name  string  `json:"tax"`
	Rate  float64 `json:"tax_rate,string"`
}

func GetItems(db *sql.DB) ([]Items, error) {
	rows, err := db.Query(`SELECT id, item_cat_id, is_nonveg, item_name, item_price, kitchen_cat_id, menu_type, sp_inst, price_tmpl, is_fsi, item_tax, tax_ids, tax_tmpl_id, tax_tmpl_mast_id, delivery_time, is_na FROM items`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []Items
	for rows.Next() {
		var obj Items
		err := rows.Scan(&obj.Id, &obj.ItemCatId, &obj.IsNonveg, &obj.ItemName, &obj.ItemPrice, &obj.KitchenCatId, &obj.MenuType, &obj.SpInst, &obj.PriceTmpl, &obj.IsFsi, &obj.ItemTax, &obj.TaxIds, &obj.TaxTmplId, &obj.TaxTmplMastId, &obj.DeliveryTime, &obj.IsNotAvailable)
		if err != nil {
			return nil, err
		}
		result = append(result, obj)
	}
	return result, nil
}

func GetOMSMenuJSON(db *sql.DB) ([]map[string]interface{}, error) {
	// Step 1: Fetch items
	rows, err := db.Query(`SELECT id, item_cat_id, is_nonveg, item_name, item_price, kitchen_cat_id, menu_type, sp_inst, price_tmpl, item_tax, tax_tmpl_id, tax_tmpl_mast_id, is_fsi, delivery_time, is_na FROM items`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allItems []map[string]interface{}
	var fsiItems []map[string]interface{}

	for rows.Next() {
		var (
			id, itemCatID, isNonVeg, kitchenCatID, menuType, taxTmplID, taxTmplMastID, isFSI, deliveryTime, isNotAvailable int
			itemName, spInst, priceTmpl, itemTax                                                                           string
			itemPrice                                                                                                      float64
		)

		err := rows.Scan(&id, &itemCatID, &isNonVeg, &itemName, &itemPrice, &kitchenCatID, &menuType, &spInst, &priceTmpl, &itemTax, &taxTmplID, &taxTmplMastID, &isFSI, &deliveryTime, &isNotAvailable)
		if err != nil {
			return nil, err
		}

		var ptPrices map[string]string
		if err := json.Unmarshal([]byte(priceTmpl), &ptPrices); err != nil {
			ptPrices = map[string]string{}
		}

		item := map[string]interface{}{
			"id":               id,
			"item_name":        itemName,
			"item_price":       itemPrice,
			"menu_type":        menuType,
			"item_cat_id":      itemCatID,
			"kitchen_cat_id":   kitchenCatID,
			"is_nonveg":        isNonVeg,
			"sp_inst":          spInst,
			"tax_tmpl_id":      taxTmplID,
			"item_tax":         itemTax,
			"tax_tmpl_mast_id": taxTmplMastID,
			"pt_prices":        ptPrices,
			"delivery_time":    deliveryTime,
			"is_na":            isNotAvailable,
		}

		if isFSI == 1 {
			fsiItems = append(fsiItems, item)
		}

		allItems = append(allItems, item)
	}

	// Step 2: Fetch category names
	catRows, err := db.Query(`SELECT id, category_name FROM item_category`)
	if err != nil {
		return nil, err
	}
	defer catRows.Close()

	categoryMap := make(map[int]string)
	for catRows.Next() {
		var id int
		var name string
		if err := catRows.Scan(&id, &name); err != nil {
			return nil, err
		}
		categoryMap[id] = name
	}

	// Step 3: Group items by item_cat_id
	groupedItems := make(map[int][]map[string]interface{})
	for _, item := range allItems {
		catID := item["item_cat_id"].(int)
		groupedItems[catID] = append(groupedItems[catID], item)
	}

	// Step 4: Construct JSON
	var output []map[string]interface{}

	// Add FSI section at the top
	if len(fsiItems) > 0 {
		output = append(output, map[string]interface{}{
			"category_name": "Frequently Sold Items",
			"item_cat_id":   -1,
			"items":         fsiItems,
		})
	}

	// Add all category-wise sections
	catIDs := make([]int, 0, len(groupedItems))
	for id := range groupedItems {
		catIDs = append(catIDs, id)
	}
	sort.Ints(catIDs) // sort for consistency

	for _, catID := range catIDs {
		output = append(output, map[string]interface{}{
			"category_name": categoryMap[catID],
			"item_cat_id":   catID,
			"items":         groupedItems[catID],
		})
	}

	return output, nil
}

func GetTaxMenuItem(db database.DBExecutor, itemID int) ([]ItemTax, error) {
	var itemTaxStr string
	err := db.QueryRow("SELECT item_tax FROM items WHERE id = ?", itemID).Scan(&itemTaxStr)
	if err != nil {
		return nil, err
	}

	var itemTax []ItemTax
	if err := json.Unmarshal([]byte(itemTaxStr), &itemTax); err != nil {
		return nil, fmt.Errorf("unable to parse itemTax JSON: %w", err)
	}

	return itemTax, nil
}
