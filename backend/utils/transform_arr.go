package utils

import (
	"fmt"
	"strconv"
	"strings"
)

// Input structure
type InputMenuItem struct {
	X string  `json:"x"`
	Y *string `json:"y"`
	P *string `json:"p"`
	Z *string `json:"z"` // Using pointer to handle null values
}

type InputMenuCategory struct {
	Cn    string          `json:"cn"`
	IcID  int             `json:"ic_id"`
	Items []InputMenuItem `json:"items"`
}

// Output structure
type OutputMenuItem struct {
	ID             int    `json:"id"`
	ItemName       string `json:"item_name"`
	ItemPrice      string `json:"item_price"`
	MenuType       int    `json:"menu_type"`
	ItemCatID      int    `json:"item_cat_id"`
	KitchenCatID   int    `json:"kitchen_cat_id"`
	IsNonVeg       int    `json:"is_nonveg"`
	SpInst         string `json:"sp_inst"`
	PriceTmpl      string `json:"price_tmpl"`
	IsFsi          int    `json:"is_fsi"`
	TaxTmplID      int    `json:"tax_tmpl_id"`
	ItemTax        string `json:"item_tax"`
	TaxTmplMastID  int    `json:"tax_tmpl_mast_id"`
	DeliveryTime   int    `json:"delivery_time"`
	IsNotAvailable int    `json:"is_na"`
}

type OutputMenuCategory struct {
	CategoryName string           `json:"category_name"`
	ItemCatID    int              `json:"item_cat_id"`
	Items        []OutputMenuItem `json:"items"`
}

// Function to transform the input to the desired output
func TransformOMSMenuArray(inputData []InputMenuCategory) []OutputMenuCategory {
	var transformedData []OutputMenuCategory

	for _, category := range inputData {
		var items []OutputMenuItem

		for _, item := range category.Items {

			//fmt.Println("Items: ", item)
			// Split the 'x' string into components
			xParts := strings.Split(item.X, "~")
			if len(xParts) <= 11 {
				//if len(xParts) != 10 {
				continue // Skip if the data doesn't match the expected format
			}

			// Convert strings to the appropriate types
			id, _ := strconv.Atoi(xParts[0])
			itemName := xParts[1]
			itemPrice := xParts[2]
			isNonVeg, _ := strconv.Atoi(xParts[3])
			itemCatID, _ := strconv.Atoi(xParts[4])
			kitchenCatID, _ := strconv.Atoi(xParts[5])
			menuType, _ := strconv.Atoi(xParts[6])
			taxTmplID, _ := strconv.Atoi(xParts[7])
			taxTmplMastID, _ := strconv.Atoi(xParts[8])
			isFSI, _ := strconv.Atoi(xParts[9])
			//deliveryTime := 0
			deliveryTime, _ := strconv.Atoi(xParts[10])
			isNotAvailable, _ := strconv.Atoi(xParts[11])

			// Handle optional special instructions (z)
			spInst := "null"
			if item.Z != nil {
				spInst = *item.Z
			}

			// Handle optional Tax instructions (Y)
			itemTax := "null"
			if item.Y != nil {
				itemTax = *item.Y
			}

			// Handle optional Tax instructions (P)
			priceTmpl := "null"
			if item.P != nil {
				//fmt.Println("item.P: ", item.P)
				priceTmpl = *item.P
			}

			// Create the transformed item
			transformedItem := OutputMenuItem{
				ID:             id,
				ItemName:       itemName,
				ItemPrice:      itemPrice,
				MenuType:       menuType,
				ItemCatID:      itemCatID,
				KitchenCatID:   kitchenCatID,
				IsNonVeg:       isNonVeg,
				SpInst:         spInst,
				PriceTmpl:      priceTmpl,
				IsFsi:          isFSI,
				TaxTmplID:      taxTmplID,
				ItemTax:        itemTax,
				TaxTmplMastID:  taxTmplMastID,
				DeliveryTime:   deliveryTime,
				IsNotAvailable: isNotAvailable,
			}

			items = append(items, transformedItem)
		}

		// Create the transformed category
		transformedCategory := OutputMenuCategory{
			CategoryName: category.Cn,
			ItemCatID:    category.IcID,
			Items:        items,
		}

		transformedData = append(transformedData, transformedCategory)
	}

	return transformedData
}

func ConvertToOutputMenuCategory(dataArr []interface{}) ([]OutputMenuCategory, error) {
	var result []OutputMenuCategory

	for i, item := range dataArr {
		// Type assertion
		menuCategory, ok := item.(OutputMenuCategory)
		if !ok {
			return nil, fmt.Errorf("failed to convert item at index %d to OutputMenuCategory", i)
		}
		result = append(result, menuCategory)
	}

	return result, nil
}
