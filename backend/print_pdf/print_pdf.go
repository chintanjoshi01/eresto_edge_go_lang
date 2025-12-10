package print_pdf

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"time"

	"github.com/phpdave11/gofpdf"

	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
)

func GeneratePdfUsingGofpdf(inv models.InvoiceMaster, kots []models.TableKot, isPreprint bool) (string, error) {

	db := database.DB
	// Fetch resto_profile data
	var phoneNumber, restoName, address, name, city, pin string
	err := db.QueryRow(`
		SELECT
			COALESCE(resto_cp_mobile, ''),
			COALESCE(resto_name, ''),
			COALESCE(resto_add, ''),
			COALESCE(resto_cp, ''),
			COALESCE(resto_pin, ''),
			COALESCE(resto_city, '')
		FROM
			resto_profile
		LIMIT 1
	`).Scan(&phoneNumber, &restoName, &address, &name, &pin, &city)
	if err != nil {
		return "", fmt.Errorf("failed to query: %w", err)
	}

	invoiceSettings, err := models.GetInvoiceSettings(db)
	if err != nil {
		return "", fmt.Errorf("error in fetching invoice settings: %w", err)
	}

	pdf := gofpdf.New("P", "mm", "A5", "")

	// Add custom fonts
	pdf.AddUTF8FontFromBytes("TimesNewRoman", "", config.TtfTimesNewRoman)
	pdf.AddUTF8FontFromBytes("TimesNewRoman", "I", config.TtfTimesNewRomanItalic)
	pdf.AddUTF8FontFromBytes("TimesNewRoman", "B", config.TtfTimesNewRomanBold)
	pdf.AddUTF8FontFromBytes("TimesNewRoman", "BI", config.TtfTimesNewRomanBoldItalic)

	// Contact Information
	//pageWidth, _ := 148.0, 210.0
	pageWidth, pageHeight := pdf.GetPageSize()
	topMargin := 10.0
	//bottomMargin := 10.0
	margin := 5.0
	// Set margins for content placement
	pdf.SetMargins(margin, topMargin, margin)

	DefaultPosTempl, err := models.GetDefaultInvoiceTemplate(db)
	if err != nil {
		return "", fmt.Errorf("failed to fetch Default Invoice Template: %w", err)
	}

	pdf.SetHeaderFunc(func() {
		if !isPreprint {
			if pdf.PageNo() == 1 {
				pdf.SetFont("TimesNewRoman", "", pxToPt(13))
				_, lineHt := pdf.GetFontSize()
				pdf.SetY(7) // Move to the top of the page. Adjust the value as needed.
				pdf.CellFormat(pageWidth-margin*2, lineHt, DefaultPosTempl.InvTopNote.String, "", 1, "C", false, 0, "")
			} else {
				pdf.SetFont("TimesNewRoman", "", pxToPt(16))
				_, lineHt := pdf.GetFontSize()
				pdf.SetY(6)
				pdf.CellFormat(pageWidth-margin*2, lineHt, "Continued...", "", 1, "C", false, 0, "")
			}

			pdf.Ln(1)
			pdf.SetDrawColor(0, 0, 0) // Black color
			pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
			pdf.Ln(1) // Move down after drawing the line

			contactInfo := fmt.Sprintf("Mob: %s", phoneNumber)
			pdf.SetFont("TimesNewRoman", "", pxToPt(14))
			_, lineHt := pdf.GetFontSize()
			pdf.CellFormat(pageWidth-margin*2, lineHt, contactInfo, "", 1, "R", false, 0, "")

			businessName := restoName
			pdf.SetFont("TimesNewRoman", "B", pxToPt(24))
			_, lineHt = pdf.GetFontSize()
			pdf.Ln(1)
			pdf.CellFormat(pageWidth-margin*2, lineHt, businessName, "", 1, "C", false, 0, "")

			businessAddress := address + " - " + city + " - " + pin
			pdf.SetFont("TimesNewRoman", "", pxToPt(13))
			_, lineHt = pdf.GetFontSize()
			pdf.CellFormat(pageWidth-margin*2, lineHt, businessAddress, "", 1, "C", false, 0, "")

			// Corrected: Horizontal line after the address
			pdf.Ln(1)
			pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())

		} else {
			pdf.Ln(26)
			pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
		}

		pdf.Ln(1)
		// Exclusive Invoice
		pdf.SetFont("TimesNewRoman", "U", pxToPt(16)) // Smaller, underlined, not bold
		_, lineHt := pdf.GetFontSize()
		pdf.CellFormat(pageWidth-margin*2, lineHt, DefaultPosTempl.InvTitle.String, "", 1, "C", false, 0, "")

		// Invoice Details
		pdf.SetFont("TimesNewRoman", "", pxToPt(16))
		_, lineHt = pdf.GetFontSize()

		pdf.CellFormat(pageWidth-margin, lineHt+3, fmt.Sprintf("Invoice No: %s", inv.InvNo.String), "", 0, "L", false, 0, "")

		// Calculate the width of the right-aligned text and set the X position accordingly
		// Parse inv.InvDate string to time.Time before formatting
		invDateTime, err := time.Parse("2006-01-02 15:04:05", inv.InvDate)
		dateStr := ""
		if err == nil {
			dateStr = fmt.Sprintf("Date: %s", invDateTime.Format("02-01-2006 15:04"))
		} else {
			dateStr = fmt.Sprintf("Date: %s", inv.InvDate)
		}
		dateWidth := pdf.GetStringWidth(dateStr) + 2 // Adding a small margin
		pdf.SetX(pageWidth - dateWidth - margin)     // Adjust the 10 for the right margin as needed
		pdf.CellFormat(dateWidth, lineHt+3, dateStr, "", 1, "L", false, 0, "")

		// Repeat for the second line
		pdf.CellFormat(pageWidth-margin*2, lineHt, fmt.Sprintf("Name: %s", inv.CustName.String), "", 0, "L", false, 0, "")

		tableNumberStr := fmt.Sprintf("Table: %s", inv.TabLabel)
		tableNumberWidth := pdf.GetStringWidth(tableNumberStr) + 2 // Adding a small margin
		pdf.SetX(pageWidth - tableNumberWidth - margin)            // Adjust the 10 for the right margin as needed
		pdf.CellFormat(tableNumberWidth, lineHt, tableNumberStr, "\n", 1, "L", false, 0, "")

		// Table Headers
		pdf.Ln(2)
		pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())

		pdf.SetFillColor(255, 255, 255) // Set fill color to white for vertical borders
		pdf.SetDrawColor(255, 255, 255) // Set draw color to white for vertical borders
		pdf.SetTextColor(0, 0, 0)       // Ensure text color is black

		// Headers
		headers := []string{"Sr", "Item Name", "Qty", "Rate", "Amount"}

		// Adjusted widths to fit within A5 page with 10mm margins (total usable width: 128mm)
		//widths := []float64{10, 75, 15, 15, 25}
		itemWidths := []float64{7, 92, 7, 14, 18}
		totalWidth := 0.0
		for _, w := range itemWidths {
			totalWidth += w
		}

		// Get current font size for line height
		_, lineHt = pdf.GetFontSize()

		// Print headers with alignment adjustments
		for i, header := range headers {
			align := "L"
			if header == "Amount" || header == "Rate" || header == "Qty" {
				align = "R" // Right-align numeric columns
			}
			pdf.CellFormat(itemWidths[i], lineHt+2, header, "", 0, align, false, 0, "")
		}
		pdf.Ln(lineHt + 2) // Move to the next line

		pdf.SetDrawColor(0, 0, 0)
		pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
	})

	//topNote := local.DefaultPosTempl.InvTopNote
	//pdf.SetFont("TimesNewRoman", "", 12)
	//_, lineHt := pdf.GetFontSize()
	//pdf.Ln(10)
	//pdf.CellFormat(pageWidth-margin*2, lineHt, topNote, "", 1, "C", false, 0, "")

	//widths := []float64{10, 75, 15, 15, 25}
	itemWidths := []float64{7, 92, 7, 14, 18}
	totalWidth := 0.0
	for _, w := range itemWidths {
		totalWidth += w
	}

	//setfooter func which says continued
	pdf.SetFooterFunc(func() {
		pdf.SetFont("TimesNewRoman", "", pxToPt(16)) // Set font to TimesNewRoman, Bold, size 12
		pdf.SetY(pageHeight - 20)
		pdf.CellFormat(0, 10, "Continue...", "", 0, "C", false, 0, "")
	})

	//fmt.Println("before line pdf.GetY()", pdf.GetY())
	pdf.AddPage()
	//pdf.SetDrawColor(0, 0, 0) // Set draw color to black for horizontal borders
	//pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
	//fmt.Println("after line pdf.GetY()", pdf.GetY())
	//pdf.Ln(-1)                                   // Small adjustment to align the start of the table content
	pdf.SetFont("TimesNewRoman", "", pxToPt(14)) // Set the font to TimesNewRoman, Bold, Size 12
	_, lineHt := pdf.GetFontSize()
	// Table Content
	items := formatKOTItems(kots)
	var headerHeight = pdf.GetY()
	totalNumItems := len(items)
	for _, item := range items {
		//fmt.Println("for pdf.GetY()", pdf.GetY())
		pdf.SetFillColor(255, 255, 255) // Reset fill color to white for vertical borders
		pdf.SetDrawColor(255, 255, 255) // Reset draw color to white for vertical borders
		for j, txt := range item {
			align := "L"
			if j > 1 { // Qty, Rate, Amount are right-aligned
				align = "R"
			}
			pdf.CellFormat(itemWidths[j], lineHt+2, txt, "", 0, align, false, 0, "")
		}
		pdf.Ln(lineHt + 2)
		/* if inv.Invoicing == 2 && i > 18 && i%19 == 0 {
			pdf.AddPage()
		} */
	}
	var ItemLineHeight = lineHt + 2
	//fmt.Println("ItemLineHeight", lineHt+2)
	//fmt.Println("for over pdf.GetY()", pdf.GetY())
	// Optionally, add a final horizontal line at the end of the table

	// Business Details
	pdf.SetFont("TimesNewRoman", "", pxToPt(15))
	_, lineHt = pdf.GetFontSize()
	pdf.SetDrawColor(0, 0, 0)

	//fmt.Println("Bottm Section lineHt: ", lineHt)

	// Adjust the calculation for tableStartY to move the table to the bottom end of the page
	//pageContentHeight := pageHeight // - topMargin
	minNumItems := 17
	maxNumItems := 23
	if inv.Invoicing == 2 {
		maxNumItems = 20
	}
	if isPreprint {
		minNumItems = minNumItems - 4
		maxNumItems = maxNumItems - 4
	}
	if inv.InvDisc.Float64 > 0 {
		minNumItems -= 1
	}
	if inv.RoundOff.Float64 > 0 {
		minNumItems -= 1
	}

	detailedTableHeight := (float64(minNumItems) * ItemLineHeight) // Add a bit extra for borders
	if totalNumItems > minNumItems {
		if totalNumItems > maxNumItems {
			numPages := int(totalNumItems / maxNumItems)
			if (totalNumItems - (numPages * maxNumItems)) > minNumItems {
				pdf.AddPage()
			}
		} else {
			pdf.AddPage()
		}
	}

	//fmt.Println("totalNumItems: ", totalNumItems)
	//fmt.Println("minNumItems: ", minNumItems)
	//fmt.Println("maxNumItems: ", maxNumItems)
	// Calculate the position to start the detailed table from the bottom of the page
	// Adjust by subtracting the bottom margin to ensure it aligns at the bottom
	//tableStartY := pageContentHeight - headerHeight - margin
	tableStartY := headerHeight + detailedTableHeight

	// Move to the calculated position
	pdf.SetY(tableStartY)
	//fmt.Println("pdf.GetY()", pdf.GetY())
	//fmt.Println("TablestartY:- ", tableStartY)
	//fmt.Println("Page Height:- ", pageHeight)
	//fmt.Println("Detailed Table Height:- ", detailedTableHeight)
	//fmt.Println("Bottom Margin:- ", bottomMargin)

	// Set the left column content
	leftColumn := []string{
		fmt.Sprintf("GST No.: %s", invoiceSettings.RestoGstNo),
		fmt.Sprintf("Fssai Lic No.: %s", invoiceSettings.FssiLicNo),
		fmt.Sprintf("SAC code: %s", invoiceSettings.SacCode),
	}

	//fmt.Println("inv", inv)

	// Set the middle column content
	middleColumn := []string{
		"Total Amount",
		//"Total Before TAX",
	}
	// Set the right column content
	rightColumn := []string{
		fmt.Sprintf("%0.2f", inv.ItemTotalAmt.Float64),
		//fmt.Sprintf("%0.2f", inv.InvAmtBfTax.Float64),
	}

	if inv.InvDisc.Float64 > 0 {
		middleColumn = append(middleColumn, "Discount")
		formattedRoundoffAmount := fmt.Sprintf("%0.2f", inv.RoundOff.Float64)
		rightColumn = append(rightColumn, formattedRoundoffAmount)
	}

	var invTaxes []models.InvTax

	// Convert sql.NullString to string safely
	if inv.InvTax.Valid {
		err := json.Unmarshal([]byte(inv.InvTax.String), &invTaxes)
		if err != nil {
			log.Println("Error parsing tax JSON:", err)
		}
	} else {
		log.Println("No tax data available")
	}

	if inv.Invoicing == 1 {

		middleColumn = append(middleColumn, "Total Before TAX")
		grandTotalFormatted := fmt.Sprintf("%0.2f", inv.InvAmtBfTax.Float64)
		rightColumn = append(rightColumn, grandTotalFormatted)

		for _, tax := range invTaxes {
			// Calculate tax detail
			taxDetail := fmt.Sprintf("%s @ %.1f%%", tax.Tax, tax.TaxAmt)
			// Append taxDetail to the last position of middleColumn
			middleColumn = append(middleColumn, taxDetail)

			// Calculate tax amount
			var taxAmount float64
			taxRateFloat := 0.0
			if parsed, err := strconv.ParseFloat(tax.TaxRate, 64); err == nil {
				taxRateFloat = parsed
			} else {
				log.Printf("Error parsing tax rate '%s': %v", tax.TaxRate, err)
			}
			taxAmount = inv.InvAmtBfTax.Float64 * (taxRateFloat / 100.0)

			// Append formatted taxAmount to the last position of rightColumn
			formattedTaxAmount := fmt.Sprintf("%0.2f", taxAmount)
			rightColumn = append(rightColumn, formattedTaxAmount)
		}

	}

	if inv.RoundOff.Float64 > 0 {
		middleColumn = append(middleColumn, "Round off")
		formattedRoundoffAmount := fmt.Sprintf("%0.2f", inv.RoundOff.Float64)
		rightColumn = append(rightColumn, formattedRoundoffAmount)
	}

	middleColumn = append(middleColumn, "Grand Total")
	grandTotalFormatted := fmt.Sprintf("%0.2f", inv.InvTotalAmt.Float64)
	rightColumn = append(rightColumn, grandTotalFormatted)

	//fmt.Println("2222 pdf.GetY()", pdf.GetY())

	// Define cell width for the detailed table
	leftCellWidth := 62.0
	middleCellWidth := 44.0
	rightCellWidth := 32.0
	totalTableWidth := leftCellWidth + middleCellWidth + rightCellWidth

	// Get the page width
	//pageWidth, _ = pdf.GetPageSize()

	// Calculate the left margin to center the table
	leftMargin := (pageWidth - totalTableWidth) / 2

	// Set the X position to the calculated margin before adding table rows
	pdf.SetX(leftMargin)
	//fmt.Println("leftMargin:", leftMargin)
	//fmt.Println("middleCellWidth:", middleCellWidth)
	///fmt.Println("rightCellWidth:", rightCellWidth)
	//fmt.Println("----- pdf.GetY()", pdf.GetY())

	// Add detailed table rows
	for i := 0; i < len(rightColumn)-1; i++ {
		pdf.SetX(leftMargin)
		pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
		if i < len(leftColumn) {
			pdf.CellFormat(leftCellWidth, 6.50, leftColumn[i], "R", 0, "L", false, 0, "")
		} else {
			pdf.CellFormat(leftCellWidth, 6.50, "", "R", 0, "L", false, 0, "")
		}
		pdf.CellFormat(middleCellWidth, 6.50, middleColumn[i], "R", 0, "R", false, 0, "")
		pdf.CellFormat(rightCellWidth, 6.50, rightColumn[i], "", 0, "R", false, 0, "")
		pdf.Ln(7)
	}
	//fmt.Println("3333 pdf.GetY()", pdf.GetY())

	// Add the last row with an empty bottom-left cell
	pdf.SetX(leftMargin)
	//fmt.Println("333000 pdf.GetY()", pdf.GetY())

	pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
	//fmt.Println("333111 pdf.GetY()", pdf.GetY())

	pdf.CellFormat(leftCellWidth, 6.50, "", "R", 0, "L", false, 0, "")
	//fmt.Println("3333222 pdf.GetY()", pdf.GetY())

	pdf.CellFormat(middleCellWidth, 6.50, middleColumn[len(middleColumn)-1], "R", 0, "R", false, 0, "")
	pdf.SetFont("TimesNewRoman", "B", pxToPt(16)) // Bold font for Grand Total
	pdf.CellFormat(rightCellWidth, 6.50, rightColumn[len(rightColumn)-1], "", 0, "R", false, 0, "")
	pdf.Ln(6.50)
	pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
	//fmt.Println("44444 pdf.GetY()", pdf.GetY())

	if inv.Invoicing != 1 {

		pdf.SetFont("TimesNewRoman", "U", pxToPt(15))
		pdf.CellFormat(leftCellWidth, 6.50, "Tax Details", "", 0, "L", false, 0, "")
		pdf.Ln(6.50)
		grandTotalFormatted := fmt.Sprintf("%0.2f", inv.InvAmtBfTax.Float64)
		rightColumn = append(rightColumn, grandTotalFormatted)

		for _, tax := range invTaxes {
			// Calculate tax amount
			var taxAmount float64
			taxRateFloat, err := strconv.ParseFloat(tax.TaxRate, 64)
			if err != nil {
				log.Printf("Error parsing tax rate '%s': %v", tax.TaxRate, err)
				taxRateFloat = 0.0
			}
			taxAmount = inv.InvAmtBfTax.Float64 * (taxRateFloat / 100.0)
			//} else {
			//	taxAmount = inv.ItemTotalAmt.Float64 * (tax.Rate / 100.0)
			//}

			taxDetail := fmt.Sprintf("%s @ %.2f%% - %0.2f", tax.Tax, taxRateFloat, taxAmount)
			pdf.SetFont("TimesNewRoman", "", pxToPt(15))
			pdf.CellFormat(leftCellWidth, 6.50, taxDetail, "", 0, "L", false, 0, "")
			pdf.Ln(6.50)
		}
		pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())

	}
	pdf.Ln(3)

	if !isPreprint {
		pdf.SetFooterFunc(func() {
			pdf.SetFont("TimesNewRoman", "B", pxToPt(16)) // Set font to TimesNewRoman, Bold, size 12
			pdf.CellFormat(0, lineHt, DefaultPosTempl.InvFootNote.String, "", 0, "C", false, 0, "")
		})
	} else {
		pdf.SetFooterFunc(func() {
			pdf.SetFont("TimesNewRoman", "B", pxToPt(16)) // Set font to TimesNewRoman, Bold, size 12
			pdf.CellFormat(0, lineHt, "", "", 0, "C", false, 0, "")
		})

	}
	// Save the PDF to a file
	var PDFFile = filepath.Join(config.DataDirPaths.RestoTMPDir, "invoice.pdf")
	err = pdf.OutputFileAndClose(PDFFile)
	if err != nil {
		return "", fmt.Errorf("faild create pdf file: %w", err)
		//panic(err)
	}
	return PDFFile, nil
}

type ItemDetail struct {
	ItemID    int    `json:"item_id"`
	ItemName  string `json:"item_name"`
	ItemPrice int    `json:"item_price"`
	ItemQty   int    `json:"item_qty"`
	// Add other fields as necessary
}

func formatKOTItems(kots []models.TableKot) [][]string {
	var items [][]string

	index := 1
	for _, kot := range kots {
		/* var itemDetails []ItemDetail
		err := json.Unmarshal([]byte(kot.Item), &itemDetails)
		if err != nil {
			log.Println("Error unmarshalling item JSON:", err)
			continue
		} */

		for _, detail := range kot.Item {
			//index := i
			// Assuming you want to format it as: ID, Name, Qty, Price, TotalPrice
			// Adjust the formatting as per your actual requirements
			totalPrice := detail.ItemPrice * float64(detail.ItemQty)
			item := []string{
				fmt.Sprintf("%d", index),
				detail.ItemName,
				fmt.Sprintf("%d", detail.ItemQty),
				fmt.Sprintf("%0.2f", float64(detail.ItemPrice)),
				fmt.Sprintf("%0.2f", float64(totalPrice)),
			}
			index += 1
			items = append(items, item)
		}
	}

	return items
}

func pxToPt(px float64) float64 {
	return px / 1.322
}
