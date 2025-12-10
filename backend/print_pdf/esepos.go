package print_pdf

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/kenshaw/escpos"

	"eresto_pos/backend/api"
	"eresto_pos/backend/config"
	"eresto_pos/backend/database"
	"eresto_pos/backend/database/models"
	"eresto_pos/backend/utils"
)

func formatTime(t time.Time) string {
	hour := t.Hour()
	minute := t.Minute()
	ampm := "AM"
	if hour >= 12 {
		ampm = "PM"
		if hour > 12 {
			hour -= 12
		}
	} else if hour == 0 {
		hour = 12
	}
	return fmt.Sprintf("%02d:%02d %s", hour, minute, ampm)
}

func initPrinter(p *escpos.Escpos) {
	debugPrint("Init Printer")
	p.WriteRaw([]byte("\x1B\x40\x1B\x40\x1B\x21\x10"))
}

func newLine(p *escpos.Escpos) {
	p.WriteRaw([]byte(newLineRaw()))
}

func newLineRaw() string {
	return "\x1B\x21\x61\x00\x0A"
}

// func cutPaper(p *escpos.Escpos) {
//     p.WriteRaw([]byte("\n\n\n"))  // Feed a few lines
//     p.WriteRaw([]byte("\x1D\x56\x41"))  // Partial cut
// }

func makePrintableString(text string) string {
	text = strings.ReplaceAll(text, "&", "\x26")
	text = strings.ReplaceAll(text, "`", "\x60")
	text = strings.ReplaceAll(text, "%", "\x25")
	return text
}

func wideFont(p *escpos.Escpos, text string) string {
	debugPrint(text)
	if strings.Contains(text, "[L]") {
		text = strings.ReplaceAll(text, "[L]", "\x1B\x61\x00\x1B!\x28")
	}
	if strings.Contains(text, "[C]") {
		text = strings.ReplaceAll(text, "[C]", "\x1B\x61\x01\x1B!\x28")
	}
	if strings.Contains(text, "[R]") {
		text = strings.ReplaceAll(text, "[R]", "\x1B\x61\x02\x1B!\x28")
	}
	if strings.Contains(text, "<b>") {
		text = strings.ReplaceAll(text, "<b>", "\x1B\x45\x01")
	}
	if strings.Contains(text, "</b>") {
		text = strings.ReplaceAll(text, "</b>", "\x1B\x45\x00")
	}

	text = makePrintableString(text)
	p.WriteRaw([]byte(text))
	return text
}

func normalFont(p *escpos.Escpos, text string) string {
	debugPrint(text)
	if strings.Contains(text, "[L]") {
		text = strings.ReplaceAll(text, "[L]", "\x1B\x61\x00")
	}
	if strings.Contains(text, "[C]") {
		text = strings.ReplaceAll(text, "[C]", "\x1B\x61\x01")
	}
	if strings.Contains(text, "[R]") {
		text = strings.ReplaceAll(text, "[R]", "\x1B\x61\x02")
	}
	if strings.Contains(text, "<b>") {
		text = strings.ReplaceAll(text, "<b>", "\x1B\x45\x01")
	}
	if strings.Contains(text, "</b>") {
		text = strings.ReplaceAll(text, "</b>", "\x1B\x45\x00")
	}
	text = makePrintableString(text)

	// Add the prefix "\x1B!" and "\x00"
	prefixedText := "\x1B!\x00" + text

	p.WriteRaw([]byte(prefixedText))

	return prefixedText
}

func centeredTitleWithDashes(p *escpos.Escpos, invTitle string) {
	totalWidth := 24 // This matches the 24 in your PHP code
	titleLength := len(invTitle)
	diff := totalWidth - titleLength

	strTitle := "[L]"

	// Add left dashes
	for i := 0; i < diff/2; i++ {
		strTitle += "-"
	}

	// Add the title
	strTitle += invTitle

	// Add right dashes
	for i := 0; i < (diff+1)/2; i++ { // Using (diff + 1)/2 to ceil the division
		strTitle += "-"
	}

	// Use wideFont to print the result
	wideFont(p, strTitle)
}

// NewlineLCR formats a line with left, center, and right aligned text.
func newlineLCR(p *escpos.Escpos, left, center, right string) {
	const total = 48
	leftLen := len(left)
	centerLen := len(center)
	rightLen := len(right)

	// Calculate spaces
	leftSpace := (total - leftLen - centerLen - rightLen) / 2
	rightSpace := total - leftLen - centerLen - rightLen - leftSpace

	// Ensure minimum spaces
	if leftSpace < 1 {
		leftSpace = 1
	}
	if rightSpace < 1 {
		rightSpace = 1
	}

	// Construct the line
	line := left
	line += strings.Repeat(" ", leftSpace)
	line += center
	line += strings.Repeat(" ", rightSpace)
	line += right

	// Truncate if too long
	if len(line) > total {
		line = line[:total]
	}

	normalFont(p, "[L]"+line)
	// newLine(p)
}

// NewlineLR formats a line with left and right aligned text.
func newlineLR(p *escpos.Escpos, left, right string) {
	const total = 48
	sum := len(left) + len(right)
	newText := left

	if sum < total {
		space := total - sum
		newText += strings.Repeat(" ", space) + right
	} else {
		newText += right
		if len(newText) > total {
			newText = newText[:total]
		}
	}

	normalFont(p, "[L]"+newText)
	// newLine(p)
}

func checkStr(name, qty, rate, price string, p *escpos.Escpos) string {
	nameMax := 28
	qtyMax := 3
	rateMax := 8
	priceMax := 8
	indentReduction := 3 // Reduce indentation by 3 for extra lines

	// Wrap text into multiple lines if needed
	lines := breakText(name, nameMax)
	//lines := wrapText(name, nameMax)

	// Prepare the first line (Main item row)
	countName := nameMax - len(lines[0])
	countRate := rateMax - len(rate)
	countQty := qtyMax - len(qty)
	countPrice := priceMax - len(price)

	returnString := lines[0] + strings.Repeat(" ", countName)
	returnString += " " + checkCenter(countQty, qty, "center")
	returnString += checkCenter(countRate, rate, "right")
	returnString += checkCenter(countPrice, price, "right")

	// Send first line to printer
	returnString = "\x1B!\x00" + makePrintableString(returnString)
	p.WriteRaw([]byte(returnString))
	debugPrint(returnString)

	// Print remaining lines with leading spaces (3 characters less than nameMax)
	leadingSpaces := strings.Repeat(" ", indentReduction)
	if len(lines) > 1 {
		for _, extraLine := range lines[1:] {
			newLine(p)
			normalFont(p, leadingSpaces+extraLine) // Add reduced spaces at the beginning
		}
	}

	return returnString
}

// Function to split text into equal-sized chunks (breaking words)
func breakText(text string, width int) []string {
	var lines []string
	for i := 0; i < len(text); i += width {
		end := i + width
		if end > len(text) {
			end = len(text)
		}
		lines = append(lines, text[i:end]) // Break text at exact width
	}
	return lines
}

// Function to wrap text at a specific width (word-safe)
func wrapText(text string, width int) []string {
	words := strings.Fields(text) // Split words
	var lines []string
	line := ""

	for _, word := range words {
		if len(line)+len(word)+1 > width {
			lines = append(lines, line) // Store current line
			line = word                 // Start new line
		} else {
			if line != "" {
				line += " "
			}
			line += word
		}
	}
	if line != "" {
		lines = append(lines, line) // Add the last line
	}
	return lines
}

func checkCenter(max int, text, align string) string {
	if max == 0 {
		return text
	}

	var returnString string
	if align == "center" {
		div := max / 2
		remain := max - (div + div)
		returnString = strings.Repeat(" ", div) + text + strings.Repeat(" ", remain+div)
	} else {
		returnString = strings.Repeat(" ", max) + text
	}

	return returnString
}

func toMoney(val float64, r int) string {
	n := val
	sign := ""
	/* if n < 10 {
		sign = "0"
	} */
	i := fmt.Sprintf("%0.2f", float64(n))
	return sign + "" + i
}

func checkStrLCR(p *escpos.Escpos, left int, lstr string, center int, cstr string, right int, rstr string) string {
	isLB := false
	if strings.Contains(lstr, "<b>") {
		isLB = true
		lstr = strings.ReplaceAll(lstr, "<b>", "")
	}

	if len(lstr) > left {
		lstr = lstr[:left-4] + "..."
	}

	countLeft := 0
	if len(lstr) < left {
		countLeft = left - len(lstr)
	}

	countCenter := 0
	if len(cstr) < center {
		countCenter = center - len(cstr)
	}

	countRight := 0
	if len(rstr) < right {
		countRight = right - len(rstr)
	}

	var returnString string
	if isLB {
		lstrArr := strings.Split(lstr, " ")
		if len(lstrArr) == 2 {
			returnString = lstrArr[0] + " \x1B\x45\x01" + lstrArr[1] + "\x1B\x45\x00"
		} else {
			returnString = "\x1B\x45\x01" + lstr + "\x1B\x45\x00"
		}
	} else {
		returnString = lstr
	}

	returnString += strings.Repeat(" ", countLeft)
	returnString += checkCenter(countCenter, cstr, "center")
	returnString += checkCenter(countRight, rstr, "right")

	returnString = "\x1B!\x00" + makePrintableString(returnString)

	p.WriteRaw([]byte(returnString))
	debugPrint(returnString)
	return returnString
}

func generateKOTLine(p *escpos.Escpos, kotDate time.Time, tabLabel string, pax int) {
	// Format the date as "DD-MMM"
	dateString := kotDate.Format("02-Jan")

	// Extract hour and minute
	hour, minute, _ := kotDate.Clock()
	timeStr := fmt.Sprintf("%02d:%02d", hour, minute)

	// Create the pax string
	paxStr := fmt.Sprintf("Pax:%d", pax)

	// Use the full dateString instead of splitting it
	checkStrLCR(p, 16, dateString+" <b>"+timeStr, 16, tabLabel, 16, paxStr)
	// p.WriteRaw([]byte(line))
	newLine(p)
}

func itemQTY(p *escpos.Escpos, left, right string, fontSize int) string {
	isBG := false
	isLBG := false

	fontType := "\x00"
	total := 48
	itemMax := 41
	qtyMax := 5
	if fontSize == 2 {
		total = 24
		itemMax = 21
		qtyMax = 3
		fontType = "\x28"
	}

	if strings.Contains(left, "<bg-black>") {
		left = strings.ReplaceAll(left, "<bg-black>", "")
		isLBG = true
	}
	if strings.Contains(right, "<bg-black>") {
		right = strings.ReplaceAll(right, "<bg-black>", "")
		isBG = true
	}

	Qty := right

	if len(right) < 5 {
		qtyMax = qtyMax - len(right)
		div := qtyMax / 2
		newRight := strings.Repeat(" ", div) + right
		if div >= 1 {
			newRight += strings.Repeat(" ", div)
		}
		right = newRight
	}

	if right == "0" {
		Qty = "XXX"
	}

	if len(left) > itemMax {
		left = left[:itemMax]
	}

	space := total - (len(left) + len(right))
	if isLBG && Qty != "XXX" {
		space--
	}

	var text string
	if isLBG {
		text = "\x1D\x42\x01" + left + " \x1D\x42\x00"
	} else {
		text = left
	}

	text += strings.Repeat(" ", space)

	if isBG {
		if Qty == "XXX" {
			text += "\x1D\x42\x01" + Qty + "\x1D\x42\x00"
		} else {
			if len(Qty) < 5 {
				qtyMax = qtyMax - len(Qty) - 2
				div := qtyMax / 2
				newRight := ""
				if div >= 1 || !isLBG {
					newRight += strings.Repeat(" ", div)
				}
				newRight += " \x1D\x42\x01" + Qty + "\x1D\x42\x00 "
				newRight += strings.Repeat(" ", div)
				Qty = newRight
			}
			text += Qty
		}
	} else {
		text += right
	}
	text = "\x1B!" + fontType + "\x1B\x45\x00" + makePrintableString(text)
	//text = "\x1B!\x00" + makePrintableString(text)
	p.WriteRaw([]byte(text))
	debugPrint(text)
	return text
}

func qtyDescription(p *escpos.Escpos, qty string, itemName string, fontSize int) string {
	isQty := 0
	if strings.Contains(qty, "<bg-black>") {
		qty = strings.ReplaceAll(qty, "<bg-black>", "")
		isQty = 1
	}

	isName := 0
	if strings.Contains(itemName, "<bg-black>") {
		itemName = strings.ReplaceAll(itemName, "<bg-black>", "")
		isName = 1
	}

	fontType := "\x00"
	nameMax := 42
	qtyMax := 6
	if fontSize == 2 {
		nameMax = 20
		qtyMax = 4
		fontType = "\x28"
	}

	var remain string
	if len(itemName) > nameMax {
		remain = itemName[nameMax:]
		itemName = itemName[:nameMax]
	}

	/* countName := 0
	if len(itemName) < nameMax {
		countName = nameMax - len(itemName)
	} */

	countQty := 0
	if len(qty) < qtyMax {
		countQty = qtyMax - len(qty)
	}

	if isQty == 1 {
		qty = "\x1D\x42\x01" + qty + "\x1D\x42\x00"
	}

	if isName == 1 {
		itemName = "\x1D\x42\x01" + itemName + "\x1D\x42\x00"
	}

	returnString := qty
	returnString += checkCenter(countQty, itemName, "left")
	returnString = "\x1B!" + fontType + "\x1B\x45\x00" + makePritableString(returnString)

	if remain != "" {
		returnString += newLineRaw()
		qtySpace := ""
		for k := 0; k < qtyMax; k++ {
			qtySpace += " "
		}

		// FIX: Translated the non-Go (PHP-like) code block into valid Go code
		// that performs the same logic.
		specialPrefixes := []string{"** ", "++ ", "XX "}
		hasSpecialPrefix := false
		for _, prefix := range specialPrefixes {
			if strings.HasPrefix(itemName, prefix) {
				hasSpecialPrefix = true
				break
			}
		}

		if hasSpecialPrefix {
			// Corrected what appeared to be a typo (`"   ".remain`) to prepend spaces.
			remain = "   " + remain
		}
		if isName == 1 {
			remain = "\x1D\x42\x01" + remain + "\x1D\x42\x00"
		}
		returnString += "\x1B!" + fontType + "\x1B\x45\x00" + qtySpace + remain
	}

	p.WriteRaw([]byte(returnString))
	debugPrint(returnString)
	return returnString
}

// --- Corrected function with multi-line support ---

func qtyDescriptionMultiLine(p *escpos.Escpos, qty string, itemName string, fontSize int) string {
	isQty := 0
	if strings.Contains(qty, "<bg-black>") {
		qty = strings.ReplaceAll(qty, "<bg-black>", "")
		isQty = 1
	}

	isName := 0
	if strings.Contains(itemName, "<bg-black>") {
		itemName = strings.ReplaceAll(itemName, "<bg-black>", "")
		isName = 1
	}

	fontType := "\x00"
	nameMax := 42
	qtyMax := 6
	if fontSize == 2 {
		nameMax = 20
		qtyMax = 4
		fontType = "\x28"
	}

	// --- Prepare the first line with quantity ---
	if isQty == 1 {
		qty = "\x1D\x42\x01" + qty + "\x1D\x42\x00"
	}

	padding := ""
	if len([]rune(qty)) < qtyMax {
		padding = strings.Repeat(" ", qtyMax-len([]rune(qty)))
	}

	// Using strings.Builder is better for building strings in a loop
	var finalString strings.Builder

	// --- Loop to process the itemName in chunks ---

	remainingItemName := []rune(itemName)
	isFirstLine := true

	for len(remainingItemName) > 0 {
		var currentLineText string

		// Take the next chunk of the item name
		if len(remainingItemName) > nameMax {
			currentLineText = string(remainingItemName[:nameMax])
			remainingItemName = remainingItemName[nameMax:]
		} else {
			currentLineText = string(remainingItemName)
			remainingItemName = []rune{} // Empty the rest
		}

		// Apply inverse formatting if needed
		if isName == 1 {
			currentLineText = "\x1D\x42\x01" + currentLineText + "\x1D\x42\x00"
		}

		// Write the font selector for every line
		finalString.WriteString("\x1B!" + fontType + "\x1B\x45\x00")

		if isFirstLine {
			finalString.WriteString(qty)
			finalString.WriteString(padding)
			finalString.WriteString(currentLineText)
			isFirstLine = false
		} else {
			// Subsequent lines get full padding
			qtySpace := strings.Repeat(" ", qtyMax)

			// Check for special prefix to add more indentation
			specialPrefixes := []string{"** ", "++ ", "XX "}
			indentation := qtySpace
			// Note: This logic might need adjustment. It checks the *original* item name.
			for _, prefix := range specialPrefixes {
				if strings.HasPrefix(itemName, prefix) {
					indentation += "   "
					break
				}
			}
			finalString.WriteString(indentation)
			finalString.WriteString(currentLineText)
		}

		// Add a newline if there is more text to process
		if len(remainingItemName) > 0 {
			finalString.WriteString("\n")
		}
	}

	result := finalString.String()
	p.WriteRaw([]byte(result))
	debugPrint(result)
	return result
}

func makePritableString(text string) string {
	text = strings.ReplaceAll(text, "&", "\x26")
	text = strings.ReplaceAll(text, "`", "\x60")
	text = strings.ReplaceAll(text, "%", "\x25")
	return text
}

func normalfontBlack(p *escpos.Escpos, text string) string {
	if strings.Contains(text, "[L]") {
		text = strings.ReplaceAll(text, "[L]", "\x1B\x61\x00")
	}
	if strings.Contains(text, "[C]") {
		text = strings.ReplaceAll(text, "[C]", "\x1B\x61\x01")
	}
	if strings.Contains(text, "[R]") {
		text = strings.ReplaceAll(text, "[R]", "\x1B\x61\x02")
	}
	text = "\x1B!\x00\x1B\x45\x01" + makePrintableString(text)

	p.WriteRaw([]byte(text))
	debugPrint(text)
	return text
}

/* Genrate 80 Col POS KOT Print */
func FetchKOTAndGenerateTicket(db *sql.DB, kotID int64, invId int, version int) error {
	debugPrint("Start KOT Print.....", kotID, invId, version)
	// Fetch the KOT
	kot, err := models.GetKotsByKotId(db, kotID)
	debugPrint("KOT: ", kot)
	debugPrint("KOT item: ", kot.Item)
	if err != nil {
		return fmt.Errorf("failed to fetch KOT: %w", err)
	}
	if invId == -1 {
		invId = kot.InvId
	}
	inv, _ := models.GetInvoiceByID(db, invId)

	//fmt.Println("KOT JSON: ", kot)
	//fmt.Println("KOT Item JSON: ", kot.Item)
	//Parse the JSON items
	/* var items []models.OrderItem
	err = json.Unmarshal([]byte(kot.Item), &items)
	if err != nil {
		return fmt.Errorf("failed to parse KOT items: %w", err)
	} */

	NoOfPpl := 1
	table, err := models.GetCustomerDetailsByInvoiceId(db, invId)
	if err != nil {
		debugPrint("Error fetching records from 33 GetCustomerDetailsByInvoiceId: ", err)
	} else {
		NoOfPpl = table.NumberOfPeople
	}

	var buffer bytes.Buffer
	w := &buffer
	p := escpos.New(w)

	// Initialize the printer
	initPrinter(p)
	// newLine(p)

	if kot.IsEdited != 0 {
		wideFont(p, "[C]\x1D\x42\x01 \x1D\x42\x00 \x1D\x42\x01 \x1D\x42\x00 \x1D\x42\x01 \x1D\x42\x00")
		newLine(p)
	}

	wideFont(p, "[L]------------------------")
	newLine(p)
	parts := strings.Split(kot.KotInstanceId, "_")
	var isRuningString string = ""
	x, _ := strconv.Atoi(parts[2])
	if x > 1 {
		isRuningString = "..."
	}

	//debugPrint("[C]" + parts[0] + "/" + parts[2] + "/" + kot.ShortName.String + isRuningString)
	wideFont(p, "[C]"+parts[0]+"/"+parts[2]+"/"+kot.ShortName+isRuningString)
	newLine(p)
	newLine(p)

	kotDate, _ := time.Parse("2006-01-02 15:04:05", kot.CreatedAt.String)
	generateKOTLine(p, kotDate, inv.TabLabel, int(NoOfPpl))

	wideFont(p, "[L]------------------------")
	newLine(p)
	if version == 1 { //KOT Print version 1

		checkStrLCR(p, 16, "Item", 16, "", 16, "Qty")
		newLine(p)

		wideFont(p, "[L]------------------------")
		newLine(p)

		// isUPOrder := false

		for _, item := range kot.Item {
			if item.SoftDelete == 1 && item.IsEdited == 0 {
				continue // Skip this Old Deleted Item
			}
			itemName := strings.ToUpper(trim(item.ItemName)) //fmt.Sprintf("%d. %s", i+1, item.ItemName)
			itemQty := fmt.Sprintf("%d", item.ItemQty)
			bgBlackItem := ""

			if (kot.SoftDelete.Valid && kot.SoftDelete.Int64 != 0) || item.SoftDelete != 0 {
				//itemQty = "<bg-black>" + "XXX"
				itemQty = "X"
				itemName = "XX " + itemName
			} else if item.IsEdited == 1 || item.IsEdited == 3 {
				//itemQty = "<bg-black>" + itemQty
				itemName = "** " + itemName
			}
			if item.IsEdited == 9 && item.SoftDelete == 0 {
				//bgBlackItem = "<bg-black>"
				itemName = "++ " + itemName
			}

			//debugPrint("Item Name: ", itemName)
			fontSize := 2
			ItemTextLimit := 20 //if fonttype 1 that time 40 textlimit and fonttype 2 that time 21 textlimit
			if len(itemName) > ItemTextLimit {
				remain := itemName[ItemTextLimit:]
				itemName = itemName[:ItemTextLimit]
				itemQTY(p, bgBlackItem+itemName, itemQty, fontSize)
				newLine(p)
				if ((kot.SoftDelete.Valid && kot.SoftDelete.Int64 != 0) || item.SoftDelete != 0) || item.IsEdited == 1 || item.IsEdited == 3 || (item.IsEdited == 9 && item.SoftDelete == 0) {
					itemQTY(p, "   "+remain, "", fontSize)
				} else {
					itemQTY(p, remain, "", fontSize)
				}
			} else {
				itemQTY(p, bgBlackItem+itemName, itemQty, fontSize)
			}
			newLine(p)

			if item.KotNcv != 0 {
				//debugPrint("HI this item is kot ncv")
				//ncvList := map[int]string{0: "", 1: "Complimentary", 2: "NO Charge", 3: "Void"}
				ncvText := config.NcvList[item.KotNcv]
				//debugPrint("THis should be in the kot: ", ncvText)
				normalFont(p, "[L]   ("+ncvText+")")
				newLine(p)
			}

			// if item.OrderType.Int64 == 8 || item.OrderType.Int64 == 9 {
			//     isUPOrder = true
			//     var itemOptions []struct {
			//         Modifier string `json:"modifier"`
			//         Options  []struct {
			//             Title string `json:"title"`
			//         } `json:"options"`
			//     }
			//     json.Unmarshal([]byte(item.ItemOptions), &itemOptions)
			//     for _, modifier := range itemOptions {
			//         optionsString := make([]string, len(modifier.Options))
			//         for i, opt := range modifier.Options {
			//             optionsString[i] = opt.Title
			//         }
			//         newLine(p)
			//         normalfontBlack(p, "   - "+modifier.Modifier+" : "+strings.Join(optionsString, ", "))
			//     }
			// }

			var spInst []string
			json.Unmarshal([]byte(item.SpInst), &spInst)
			if len(spInst) > 0 && inv.InvType != 8 && inv.InvType != 9 {
				//debugPrint("Does it go here")
				beforeText := "   - "
				afterText := ""
				if item.IsEdited == 2 || item.IsEdited == 3 || item.IsEdited == 9 {
					//beforeText = "\x1D\x42\x01"
					//beforeText = "**"
					//afterText = "\x1D\x42\x00"
					beforeText = "   -- "
				}
				//newLine(p)
				//normalfontBlack(p, beforeText+"   - "+trim(item.SpInst)+afterText)
				//normalfontBlack(p, beforeText+trim(item.SpInst)+afterText)

				// Split the instructions by comma
				//instructions := strings.Split(trim(item.SpInst), ",")

				// Print each instruction on a new line
				for _, instruction := range spInst {
					if trim(instruction) == "" {
						continue
					}
					normalfontBlack(p, beforeText+trim(instruction)+afterText)
					newLine(p)
				}
			}
			//newLine(p)
			newLine(p)
		}

	} else {
		//qtyDescription(p, "Qty", "Item", 1)
		normalFont(p, "[L]Qty     Item")
		newLine(p)
		wideFont(p, "[L]------------------------")
		newLine(p)

		for _, item := range kot.Item {
			if item.SoftDelete == 1 && item.IsEdited == 0 {
				continue // Skip this Old Deleted Item
			}

			itemName := strings.ToUpper(trim(item.ItemName))
			itemQty := fmt.Sprintf("%d", item.ItemQty)

			if (kot.SoftDelete.Valid && kot.SoftDelete.Int64 != 0) || item.SoftDelete != 0 {
				//itemQty = "<bg-black>" + "XXX"
				itemQty = "X"
				itemName = "XX " + itemName
			} else if item.IsEdited == 1 || item.IsEdited == 3 {
				//itemQty = "<bg-black>" + itemQty
				itemName = "** " + itemName
			}
			if item.IsEdited == 9 && item.SoftDelete == 0 {
				//itemName = "**" + itemName
				itemName = "++ " + itemName
			}
			qtyDescription(p, itemQty, trim(itemName), 2)
			newLine(p)

			if item.KotNcv != 0 {
				//ncvList := map[int]string{0: "", 1: "Complimentary", 2: "NO Charge", 3: "Void"}
				ncvText := config.NcvList[item.KotNcv]
				//newLine(p)
				normalFont(p, fmt.Sprintf("[L]          (%s)", ncvText))
				newLine(p)
			}
			//newLine(p)

			var spInst []string
			json.Unmarshal([]byte(item.SpInst), &spInst)
			if len(spInst) > 0 && inv.InvType != 8 && inv.InvType != 9 {
				beforeText := "          - "
				afterText := ""
				if item.IsEdited == 2 || item.IsEdited == 3 || item.IsEdited == 9 {
					// beforeText = "\x1D\x42\x01"
					// afterText = "\x1D\x42\x00"
					//beforeText = "**"
					beforeText = "          -- "
				}
				//spInstText := fmt.Sprintf("%s- %s", strings.Repeat(" ", 6-1), trim(item.SpInst))
				//newLine(p)
				//normalfontBlack(p, beforeText+spInstText+afterText)
				//normalfontBlack(p, beforeText+trim(item.SpInst)+afterText)

				// Print each instruction on a new line
				for _, instruction := range spInst {
					if trim(instruction) == "" {
						continue
					}
					normalfontBlack(p, beforeText+trim(instruction)+afterText)
					newLine(p)
				}
			} else {
				//newLine(p)
			}
			newLine(p)
		}

	}

	// if isUPOrder {
	//     if len(spInst) > 0 {
	//         wideFont(p, "[L]------------------------")
	//         newLine(p)
	//         normalfontBlack(p, "[L]"+trim(spInst[0]))
	//         newLine(p)
	//     }
	// }

	wideFont(p, "[L]------------------------")
	newLine(p)

	// for i := 0; i < 5; i++ {
	//     newLine(p)
	// }
	p.Write("\x1DVA0") //cut Paper

	// Save the buffer content to a binary file
	file, err := os.Create("kot.bin")
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer file.Close()

	_, err = file.Write(buffer.Bytes())
	if err != nil {
		return fmt.Errorf("error writing to file: %w", err)
	}

	debugPrint("KOT saved to kot.bin")
	return nil
}

/* Genrate 80 Col POS KOT Categorywise Print */
func FetchKOTAndGenerateTicketsByCategory(db *sql.DB, kotID int64, invId int, version int) ([]int, error) {
	// Fetch the KOT
	kot, err := models.GetKotsByKotId(db, kotID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch KOT: %w", err)
	}
	if invId == -1 {
		invId = kot.InvId
	}
	inv, _ := models.GetInvoiceByID(db, invId)

	// Parse the JSON items
	/* var items []models.OrderItem
	err = json.Unmarshal([]byte(kot.Item), &items)
	if err != nil {
		return nil, fmt.Errorf("failed to parse KOT items: %w", err)
	} */

	// Group items by KitchenCategory
	itemsByCategory := make(map[int][]models.OrderItem)
	for _, item := range kot.Item {
		category := item.KitCat
		if category == 0 {
			category = 0 // Default to 0 if KitchenCategory is not set
		}
		itemsByCategory[category] = append(itemsByCategory[category], item)
	}

	// Collect unique category IDs
	categoryIDs := make([]int, 0, len(itemsByCategory))
	for category := range itemsByCategory {
		categoryIDs = append(categoryIDs, category)
	}

	// Sort category IDs for consistent order
	sort.Ints(categoryIDs)

	// Generate a bin file for each category
	for _, category := range categoryIDs {
		categoryItems := itemsByCategory[category]
		var buffer bytes.Buffer
		w := &buffer
		p := escpos.New(w)

		// Initialize the printer
		initPrinter(p)

		if kot.IsEdited != 0 {
			wideFont(p, "[C]\x1D\x42\x01 \x1D\x42\x00 \x1D\x42\x01 \x1D\x42\x00 \x1D\x42\x01 \x1D\x42\x00")
			newLine(p)
		}

		wideFont(p, "[L]------------------------")
		newLine(p)
		parts := strings.Split(kot.KotInstanceId, "_")
		var isRuningString string = ""
		x, _ := strconv.Atoi(parts[2])
		if x > 1 {
			isRuningString = "..."
		}

		debugPrint("--[C]" + parts[0] + "/" + parts[2] + "/" + kot.ShortName + isRuningString)
		wideFont(p, "[C]"+parts[0]+"/"+parts[2]+"/"+kot.ShortName+isRuningString)
		newLine(p)
		newLine(p)

		kotDate, _ := time.Parse("2006-01-02 15:04:05", kot.CreatedAt.String)
		generateKOTLine(p, kotDate, inv.TabLabel, int(inv.NoOfPpl))

		wideFont(p, "[L]------------------------")
		newLine(p)

		if version == 1 { // KOT Print version 1
			checkStrLCR(p, 16, "Item", 16, "", 16, "Qty")
			newLine(p)
			wideFont(p, "[L]------------------------")
			newLine(p)

			for _, item := range categoryItems {
				itemName := strings.ToUpper(trim(item.ItemName)) //fmt.Sprintf("%d. %s", i+1, item.ItemName)
				itemQty := fmt.Sprintf("%d", item.ItemQty)
				bgBlackItem := ""

				if item.SoftDelete != 0 {
					itemQty = "<bg-black>" + "XXX"
				} else if item.IsEdited == 1 || item.IsEdited == 3 || item.IsEdited == 9 {
					itemQty = "<bg-black>" + itemQty
				}
				if item.IsEdited == 9 && item.SoftDelete == 0 {
					//bgBlackItem = "<bg-black>"
					itemName = "++" + itemName
				}

				if len(itemName) > 40 {
					remain := itemName[40:]
					itemName = itemName[:40]
					itemQTY(p, bgBlackItem+itemName, itemQty, 2)
					normalFont(p, "[L]   "+remain)
				} else {
					itemQTY(p, bgBlackItem+itemName, itemQty, 2)
				}

				if item.KotNcv != 0 {
					//ncvList := map[int]string{0: "", 1: "Complimentary", 2: "NO Charge", 3: "Void"}
					ncvText := config.NcvList[item.KotNcv]
					//debugPrint("THis should be in the kot: ", ncvText)
					normalFont(p, "[L]   ("+ncvText+")")
					newLine(p)
				}

				if len(item.SpInst) > 0 && inv.InvType != 8 && inv.InvType != 9 {
					beforeText := "   - "
					afterText := ""
					if item.IsEdited == 2 || item.IsEdited == 3 || item.IsEdited == 9 {
						//beforeText = "\x1D\x42\x01"
						//beforeText = "**"
						//afterText = "\x1D\x42\x00"
						beforeText = "   -- "
					}

					// Split the instructions by comma
					instructions := strings.Split(trim(item.SpInst), ",")

					// Print each instruction on a new line
					for _, instruction := range instructions {
						normalfontBlack(p, beforeText+trim(instruction)+afterText)
						newLine(p)
					}
				} else {
					newLine(p)
				}
				newLine(p)
			}
		} else {
			//qtyDescription(p, "Qty", "Item", 1)
			normalFont(p, "[L]Qty     Item")
			newLine(p)
			wideFont(p, "[L]------------------------")
			newLine(p)

			for _, item := range categoryItems {
				if item.SoftDelete == 0 || (item.SoftDelete != 0) {
					itemName := strings.ToUpper(trim(item.ItemName))
					itemQty := fmt.Sprintf("%d", item.ItemQty)

					if item.SoftDelete != 0 {
						itemQty = "<bg-black>" + "XXX"
					} else if item.IsEdited == 1 || item.IsEdited == 3 || item.IsEdited == 9 {
						itemQty = "<bg-black>" + itemQty
					}
					if item.IsEdited == 9 && item.SoftDelete == 0 {
						//itemName = "**" + itemName
						itemName = "++" + itemName
					}
					qtyDescription(p, itemQty, itemName, 2)

					if item.KotNcv != 0 {
						//ncvList := map[int]string{0: "", 1: "Complimentary", 2: "NO Charge", 3: "Void"}
						ncvText := config.NcvList[item.KotNcv]
						normalFont(p, fmt.Sprintf("[L]          (%s)", ncvText))
						newLine(p)
					}

					if len(item.SpInst) > 0 && inv.InvType != 8 && inv.InvType != 9 {
						beforeText := "          - "
						afterText := ""
						if item.IsEdited == 2 || item.IsEdited == 3 || item.IsEdited == 9 {
							// beforeText = "\x1D\x42\x01"
							// afterText = "\x1D\x42\x00"
							//beforeText = "**"
							beforeText = "          -- "
						}
						// Split the instructions by comma
						instructions := strings.Split(trim(item.SpInst), ",")

						// Print each instruction on a new line
						for _, instruction := range instructions {
							normalfontBlack(p, beforeText+trim(instruction)+afterText)
							newLine(p)
						}
					} else {
						newLine(p)
					}
					newLine(p)
				}
			}
		}

		wideFont(p, "[L]------------------------")
		newLine(p)

		p.Write("\x1DVA0") // cut Paper

		// Save the buffer content to a binary file
		fileName := fmt.Sprintf("%d.bin", category)
		file, err := os.Create(fileName)
		if err != nil {
			return nil, fmt.Errorf("error creating file %s: %w", fileName, err)
		}
		defer file.Close()

		_, err = file.Write(buffer.Bytes())
		if err != nil {
			return nil, fmt.Errorf("error writing to file %s: %w", fileName, err)
		}

		log.Printf("KOT for kitchen category %d saved to %s\n", category, fileName)
	}

	return categoryIDs, nil
}

/* Genrate 80 Col POS Invoice Print */
func GenerateInvoice(inv models.InvoiceMaster, kots []models.TableKot) {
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
		log.Fatal(err)
	}
	invoiceSettings, err := models.GetInvoiceSettings(db)
	if err != nil {
		debugPrint("error in fetching invoice settings: ", err)
	}
	// Sample invoice data
	companyName := restoName
	// invoiceNumber := inv.InvNo

	// Create a buffer to store ESC/POS commands
	var buffer bytes.Buffer

	// Use the buffer to write ESC/POS commands
	w := &buffer
	p := escpos.New(w)

	DefaultPosTempl, err := models.GetDefaultInvoiceTemplate(db)
	if err != nil {
		fmt.Errorf("failed to fetch Default Invoice Template: %w", err)
	}

	// Initialize the printer
	// p.Init()Esc
	debugPrint("Start Print Invoice 80 COl", inv.PymtStatus)
	debugPrint("===========================")
	initPrinter(p)
	newLine(p)

	if inv.PymtStatus != 0 {
		wideFont(p, "[C]. . .") //Invoice Payment Done
		newLine(p)
	}

	if len(DefaultPosTempl.InvTopNote.String) > 1 {
		normalFont(p, "[C]"+DefaultPosTempl.InvTopNote.String) //Invoice Top Note
		newLine(p)
	}

	wideFont(p, "[C]"+companyName) //Resto Name
	newLine(p)

	wideFont(p, "[L]------------------------")
	newLine(p)

	normalFont(p, "[C]"+address)
	newLine(p)

	cityPin := city + "-" + pin
	normalFont(p, "[C]"+cityPin)
	newLine(p)

	if len(trim(phoneNumber)) > 1 {
		normalFont(p, "[C]Contact : "+phoneNumber)
		newLine(p)
	}

	wideFont(p, "[L]------------------------")
	newLine(p)

	if invoiceSettings.SacCode.Valid && len(trim(invoiceSettings.SacCode.String)) > 1 {
		normalFont(p, "[L]SAC Code : "+invoiceSettings.SacCode.String)
		newLine(p)
	}

	if invoiceSettings.FssiLicNo.Valid && len(trim(invoiceSettings.FssiLicNo.String)) > 1 {
		normalFont(p, "[L]FSSAI Lic No : "+invoiceSettings.FssiLicNo.String)
		newLine(p)
	}

	if invoiceSettings.RestoGstNo.Valid && len(trim(invoiceSettings.RestoGstNo.String)) > 1 {
		normalFont(p, "[L]Gst No : "+invoiceSettings.RestoGstNo.String)
		newLine(p)
	}

	InvTitleText := DefaultPosTempl.InvTitle.String
	if inv.InvNcv != 0 {
		InvTitleText = config.NcvList[inv.InvNcv]
	}
	centeredTitleWithDashes(p, InvTitleText)
	newLine(p)

	createdAt, err := time.Parse("2006-01-02 15:04:05", inv.CreatedAt)
	if err != nil {
		debugPrint("failed to parse created_at before centeredTitleWithDashes: %v", err)
	}
	DateTime := createdAt
	invoiceNumberText := fmt.Sprintf("Inv No.%s", inv.InvNo.String)
	tabLabel := inv.TabLabel
	dateText := DateTime.Format("02-01-2006")
	timeText := DateTime.Format("03:04 PM")

	newlineLCR(p, invoiceNumberText, tabLabel, dateText)
	newLine(p)
	if len(trim(inv.CustName.String)) > 1 {
		newlineLR(p, inv.CustName.String, timeText)
	} else {
		newlineLR(p, "-", timeText)
	}
	newLine(p)

	if inv.CustMobile.Valid && len(trim(inv.CustMobile.String)) > 1 {
		normalFont(p, "[L]"+inv.CustMobile.String)
		newLine(p)
	}

	if inv.CustGstNo.Valid && len(trim(inv.CustGstNo.String)) > 1 {
		normalFont(p, "[L]Gst No : "+inv.CustGstNo.String)
		newLine(p)
	}

	wideFont(p, "[L]------------------------")
	newLine(p)
	checkStr("Item", "Qty", "Rate", "Amount", p)
	newLine(p)
	wideFont(p, "[L]------------------------")
	newLine(p)

	var c int = 1
	for _, kot := range kots {
		if kot.SoftDelete.Int64 != 0 {
			continue
		}

		for _, obj := range kot.Item {
			if obj.SoftDelete != 0 {
				continue
			}
			priceRate := obj.ItemPrice
			if obj.KotNcv != 0 {
				priceRate = 0.00
			}
			itemAmount := 0.00
			if inv.InvNcv == 0 {
				itemAmount = float64(obj.ItemQty) * priceRate
			}
			itemName := fmt.Sprintf("%d. %s", c, trim(obj.ItemName))
			checkStr(itemName, fmt.Sprintf("%d", obj.ItemQty), toMoney(priceRate, 2), toMoney(itemAmount, 2), p)
			newLine(p)
			c += 1
		}
	}

	wideFont(p, "[L]------------------------")
	newLine(p)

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

	if inv.Invoicing == 2 { //For Inclusive
		debugPrint("========For Inclusive")

		if inv.InvNcv == 0 {
			normalFont(p, fmt.Sprintf("[R]Total : %s", toMoney(inv.ItemTotalAmt.Float64, 2)))
			newLine(p)

			if inv.InvDisc.Valid && inv.InvDisc.Float64 > float64(0) {
				if inv.InvDiscType.Valid && inv.InvDiscType.Int64 == 2 {
					var discountPercentage string

					// Check if the values are valid and format them
					if inv.DiscountPercentage.Valid {
						discountPercentage = toMoney(inv.DiscountPercentage.Float64, 2)
					} else {
						discountPercentage = "0.00" // Default value if invalid
					}

					normalFont(p, fmt.Sprintf("[R]Discount(%s)%% : -%s", discountPercentage, toMoney(inv.InvDisc.Float64, 2)))
					newLine(p)
				} else {
					normalFont(p, fmt.Sprintf("[R]Discount : -%s", toMoney(inv.InvDisc.Float64, 2)))
					newLine(p)
				}
			}

			if inv.RoundOff.Valid && inv.RoundOff.Float64 > float64(0) {
				normalFont(p, fmt.Sprintf("[R]Round Off : +%s", toMoney(inv.RoundOff.Float64, 2)))
				newLine(p)
			}

			wideFont(p, "[L]------------------------")
			newLine(p)
		}

		wideFont(p, fmt.Sprintf("[R]Grand Total : %s", toMoney(inv.InvTotalAmt.Float64, 2)))
		newLine(p)
		wideFont(p, "[L]------------------------")
		newLine(p)

	} else { //For Exclusive
		debugPrint("========For Exclusive")
		if inv.InvNcv == 0 {
			normalFont(p, fmt.Sprintf("[R]Total : %s", toMoney(inv.ItemTotalAmt.Float64, 2)))
			newLine(p)
			wideFont(p, "[L]------------------------")
			newLine(p)

			if inv.InvDisc.Valid && inv.InvDisc.Float64 > float64(0) {
				if inv.InvDiscType.Valid && inv.InvDiscType.Int64 == 2 {
					var discountPercentage string

					// Check if the values are valid and format them
					if inv.DiscountPercentage.Valid {
						discountPercentage = toMoney(inv.DiscountPercentage.Float64, 2)
					} else {
						discountPercentage = "0.00" // Default value if invalid
					}

					normalFont(p, fmt.Sprintf("[R]Discount(%s)%% : -%s", discountPercentage, toMoney(inv.InvDisc.Float64, 2)))
					newLine(p)
				} else {
					normalFont(p, fmt.Sprintf("[R]Discount : -%s", toMoney(inv.InvDisc.Float64, 2)))
					newLine(p)
				}
			}

			// Now iterate safely
			for _, tax := range invTaxes {
				taxDetail := fmt.Sprintf("%s @ %.1f%% : ", tax.Tax, utils.ToFloat(tax.TaxRate))
				taxLine := fmt.Sprintf("%s %s", taxDetail, tax.TaxAmt)

				normalFont(p, fmt.Sprintf("[R]%s", taxLine))
				newLine(p)
			}

			if inv.RoundOff.Valid && inv.RoundOff.Float64 > float64(0) {
				normalFont(p, fmt.Sprintf("[R]Round Off : +%s", toMoney(inv.RoundOff.Float64, 2)))
				newLine(p)
			}
			wideFont(p, "[L]------------------------")
			newLine(p)

		}

		wideFont(p, fmt.Sprintf("[R]Grand Total : %s", toMoney(inv.InvTotalAmt.Float64, 2)))
		newLine(p)
		wideFont(p, "[L]------------------------")
		newLine(p)

	}

	if inv.InvNcv == 0 {
		if len(inv.Receipt.String) > 2 {
			var receipts []struct {
				AccID int     `json:"acc_id"`
				Amt   float64 `json:"amt"`
			}
			err = json.Unmarshal([]byte(inv.Receipt.String), &receipts)
			if err != nil {
				debugPrint("Failed to unmarshal receipt:", err)
				return
			}
			normalFont(p, "[L]Receipt Details")
			newLine(p)
			wideFont(p, "[L]--------")
			newLine(p)

			for _, receipt := range receipts {
				var paymentMethod string
				err = db.QueryRow("SELECT rcpt_ch FROM rcpt_channels WHERE id = ?", receipt.AccID).Scan(&paymentMethod)
				if err != nil {
					debugPrint("Error fetching payment method:", err)
					continue
				}

				receiptLine := fmt.Sprintf("%s - %s", paymentMethod, toMoney(receipt.Amt, 2))
				normalFont(p, fmt.Sprintf("[L]%s", receiptLine))
				newLine(p)
			}
			wideFont(p, "[L]------------------------")
			newLine(p)
		}
	}

	if inv.Invoicing == 2 { //For Inclusive
		if inv.InvNcv == 0 {
			normalFont(p, "[L]Tax Details")
			newLine(p)
			wideFont(p, "[L]--------")
			newLine(p)

			for _, tax := range invTaxes {
				taxDetail := fmt.Sprintf("%s @ %.1f%%: ", tax.Tax, utils.ToFloat(tax.TaxRate))
				taxLine := fmt.Sprintf("%s %s", taxDetail, tax.TaxAmt)

				normalFont(p, fmt.Sprintf("[L]%s", taxLine))
				newLine(p)
			}

			wideFont(p, "[L]------------------------")
			newLine(p)
		}
	}

	normalFont(p, "[C]"+DefaultPosTempl.InvFootNote.String) //Invoice Foot Note
	newLine(p)

	p.Write("\x1DVA0") //Cut Paper

	// Save the buffer content to a binary file
	file, err := os.Create("invoice.bin")
	if err != nil {
		debugPrint("Error creating file:", err)
		return
	}
	defer file.Close()

	_, err = file.Write(buffer.Bytes())
	if err != nil {
		debugPrint("Error writing to file:", err)
		return
	}
	debugPrint("Invoice saved to invoice.bin")
}

func debugPrint(args ...interface{}) {
	fmt.Println(args...)
}

func trim(s string) string {
	return strings.TrimSpace(s)
}

func PrintKOT(db *sql.DB, printKOTID int, forcePrint bool, checkSettingPrint bool) error {

	log.Println("Start Print KOT checkSettingPrint: ", checkSettingPrint, " | forcePrint : ", forcePrint)

	printerSettings, err := models.LoadPrinterSettings(database.DB)
	if err != nil {
		return fmt.Errorf("error Get Printer Settings%v", err)
	}

	noOfCopyPrint := 1
	if printerSettings.PrintKOTEnabled {
		noOfCopyPrint = printerSettings.KOTCopies
	}

	if (checkSettingPrint && printerSettings.PrintKOTEnabled) || forcePrint {
		if printerSettings.KOTPrintType == 1 {
			kitCatIds, err := FetchKOTAndGenerateTicketsByCategory(db, int64(printKOTID), -1, printerSettings.KOTPrintOption)
			if err != nil {
				return fmt.Errorf("Error while creating bin files for kit cat printing: %v", err)
			} else {
				err = PrintKOTTicketsByCategory(kitCatIds, noOfCopyPrint)
				if err != nil {
					return fmt.Errorf("Error printing KOT tickets: %v", err)
				} else {
					log.Println("All KOT tickets printed successfully")
				}
			}
		} else {
			err := FetchKOTAndGenerateTicket(db, int64(printKOTID), -1, printerSettings.KOTPrintOption) //will fetch invId from kot.InvId
			if err != nil {
				return fmt.Errorf("Error while generating kot.bin: %v", err)
			} else {
				PrintKot(printerSettings.KOTPrinter, noOfCopyPrint)
			}
		}
	}

	return nil
}

func PrintInvoice(db *sql.DB, invId int, forcePrint bool, checkSettingPrint bool) error {

	log.Println("Start Print Invoice")

	printerSettings, err := models.LoadPrinterSettings(database.DB)
	if err != nil {
		return fmt.Errorf("error get Printer Settings : %v", err)
	}

	noOfCopyPrint := 1
	if printerSettings.PrintInvoiceEnabled {
		noOfCopyPrint = printerSettings.InvoiceCopies
	}

	if (checkSettingPrint && printerSettings.PrintInvoiceEnabled) || forcePrint {
		inv, err := models.GetInvoiceByID(db, invId)
		if err != nil {
			return fmt.Errorf("error GetInvoiceByID time :  %v", err)
		}

		kots, err := models.GetTableKotsByInvId(db, invId)
		if err != nil {
			return fmt.Errorf("error GetTableKotsByInvId time :  %v", err)
		}

		if printerSettings.InvoicePrintSize != "2" {
			isPrePrint := printerSettings.InvoicePrintSize != "1"
			pdfFile, err := GeneratePdfUsingGofpdf(inv, kots, isPrePrint)
			if err != nil {
				return fmt.Errorf("faild to GeneratePdfUsingGofpdf: %v", err)
			}
			for i := 0; i < noOfCopyPrint; i++ {
				err = PrintDocument(pdfFile, printerSettings.InvoicePrinter)
				if err != nil {
					return fmt.Errorf("error while printing Dcument: %v", err)
				} else {
					log.Println("Succesfully printed invoice PDF")
				}
			}
		} else {
			GenerateInvoice(inv, kots)
			for i := 0; i < noOfCopyPrint; i++ {
				err = PrintThermal(printerSettings.InvoicePrinter, "invoice.bin")
				if err != nil {
					return fmt.Errorf("error while printing thermal: %v", err)
				} else {
					log.Println("Succesfully printed invoice THERMAL")
				}
			}
		}

	}
	return nil
}

func PrintOnlineInvoice(db *sql.DB, invId int, forcePrint bool, checkSettingPrint bool) error {

	log.Println("Start Print Online Invoice")

	printerSettings, err := models.LoadPrinterSettings(database.DB)
	if err != nil {
		return fmt.Errorf("error get Printer Settings : %v", err)
	}

	noOfCopyPrint := 1
	if printerSettings.PrintInvoiceEnabled {
		noOfCopyPrint = printerSettings.InvoiceCopies
	}

	if (checkSettingPrint && printerSettings.PrintInvoiceEnabled) || forcePrint {

		invoiceData, kotData, err := api.FetchAndMapOnlineInvoice(invId)
		if err != nil {
			log.Printf("Error fetching online invoice details: %v\n", err)
			return fmt.Errorf("error fetching online invoice details: %v", err)
		}

		if printerSettings.InvoicePrintSize != "2" {
			isPrePrint := printerSettings.InvoicePrintSize != "1"
			pdfFile, err := GeneratePdfUsingGofpdf(invoiceData, kotData, isPrePrint)
			if err != nil {
				return fmt.Errorf("faild to GeneratePdfUsingGofpdf: %v", err)
			}
			for i := 0; i < noOfCopyPrint; i++ {
				err = PrintDocument(pdfFile, printerSettings.InvoicePrinter)
				if err != nil {
					return fmt.Errorf("error while printing Dcument: %v", err)
				} else {
					log.Println("Succesfully printed invoice PDF")
				}
			}
		} else {
			GenerateInvoice(invoiceData, kotData)
			for i := 0; i < noOfCopyPrint; i++ {
				err = PrintThermal(printerSettings.InvoicePrinter, "invoice.bin")
				if err != nil {
					return fmt.Errorf("error while printing thermal: %v", err)
				} else {
					log.Println("Succesfully printed invoice THERMAL")
				}
			}
		}

	}
	return nil
}
