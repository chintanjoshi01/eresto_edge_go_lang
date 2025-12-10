//go:build windows
// +build windows

package print_pdf

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"

	"eresto_pos/backend/database"
	"eresto_pos/backend/services/goprint"
)

// Include Windows-specific functions here
func GetListOfInstalledPrinters() ([]string, error) {
	return getWindowsPrinters()
}

// Helper function to execute PowerShell commands
func runPowerShellCommand(command string) (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-Command", command) // -NoProfile for faster startup
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		// Include stderr in the error message for better debugging
		return "", fmt.Errorf("powershell command failed: %v, stderr: %s", err, stderr.String())
	}
	return out.String(), nil
}

// getWindowsPrinters gets a simple list of printer names
func getWindowsPrinters() ([]string, error) {
	// PowerShell command to get printer names
	// Get-Printer | Select-Object -ExpandProperty Name
	// This pipes Get-Printer to Select-Object to expand the 'Name' property, giving a clean list.
	psCommand := "Get-Printer | Select-Object -ExpandProperty Name"
	output, err := runPowerShellCommand(psCommand)
	if err != nil {
		return nil, fmt.Errorf("failed to get Windows printer names: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	var printers []string
	for _, line := range lines {
		name := strings.TrimSpace(line)
		if name != "" {
			printers = append(printers, name)
		}
	}

	return printers, nil
}

// GetWindowsPrintersList gets detailed printer information and formats it.
func GetWindowsPrintersList() ([]string, error) {
	// PowerShell command to get printer name and port name.
	// We select Name and PortName, then format it as a list, similar to wmic /format:list.
	// It will output "Name : PrinterName" and "PortName : LPT1:" etc.
	psCommand := "Get-Printer | Select-Object Name, PortName | Format-List"
	output, err := runPowerShellCommand(psCommand)
	if err != nil {
		return nil, fmt.Errorf("failed to get Windows printers list: %w", err)
	}

	var printers []string
	printerID := 1

	// Normalize line endings and split into lines
	output = strings.ReplaceAll(output, "\r\n", "\n") // Windows might return \r\n, so standardize
	lines := strings.Split(output, "\n")

	var currentName, currentPort string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			// Empty line indicates separation between printer objects from Format-List
			if currentName != "" && currentPort != "" {
				ip, port := "null", "null"
				// Your existing logic for parsing IP/Port from PortName
				if strings.Contains(currentPort, ":") {
					parts := strings.Split(currentPort, ":")
					ip = parts[0]
					if len(parts) > 1 { // Ensure port exists after split
						port = parts[1]
					}
				} else if strings.HasPrefix(currentPort, "IP_") {
					ip = strings.TrimPrefix(currentPort, "IP_")
					port = "9100" // Default port for direct IP printing
				} else if currentPort == "USB001" || currentPort == "COM1" || currentPort == "LPT1" {
					// For local ports, IP/port might not be meaningful in this context
					ip = currentPort // Use port name as "IP" for identification
					port = "null"    // No numeric port
				}

				printerInfo := fmt.Sprintf(
					"%d~%s~1~2~%s~%s~null", // Assuming 1,2,null are fixed values you want
					printerID,
					currentName,
					ip,
					port,
				)
				printers = append(printers, printerInfo)
				printerID++
			}
			currentName, currentPort = "", "" // Reset for the next printer
			continue
		}

		// Parse "Name : PrinterName" and "PortName : LPT1:"
		if strings.HasPrefix(line, "Name :") {
			currentName = strings.TrimSpace(strings.TrimPrefix(line, "Name :"))
		} else if strings.HasPrefix(line, "PortName :") {
			currentPort = strings.TrimSpace(strings.TrimPrefix(line, "PortName :"))
		}
	}

	// Handle the last printer if the output doesn't end with an empty line
	if currentName != "" && currentPort != "" {
		ip, port := "null", "null"
		if strings.Contains(currentPort, ":") {
			parts := strings.Split(currentPort, ":")
			ip = parts[0]
			if len(parts) > 1 {
				port = parts[1]
			}
		} else if strings.HasPrefix(currentPort, "IP_") {
			ip = strings.TrimPrefix(currentPort, "IP_")
			port = "9100"
		} else if currentPort == "USB001" || currentPort == "COM1" || currentPort == "LPT1" {
			ip = currentPort
			port = "null"
		}

		printerInfo := fmt.Sprintf(
			"%d~%s~1~2~%s~%s~null",
			printerID,
			currentName,
			ip,
			port,
		)
		printers = append(printers, printerInfo)
	}

	return printers, nil
}

func GetPDFtoPrinterPath() (string, error) {
	// Read the pos.ini file
	content, err := os.ReadFile("pos.ini")
	if err != nil {
		return "", fmt.Errorf("failed to read pos.ini: %v", err)
	}

	// Parse the content
	lines := strings.Split(string(content), "\n")
	var baseDir string
	for _, line := range lines {
		if strings.HasPrefix(line, "Base_Dir=") {
			baseDir = strings.TrimPrefix(line, "Base_Dir=")
			baseDir = strings.TrimSpace(baseDir)
			break
		}
	}

	if baseDir == "" {
		return "", fmt.Errorf("Base_Dir not found in pos.ini")
	}

	// Construct the path to PDFtoPrinter.exe
	pdfToPrinterPath := filepath.Join(baseDir, "PDFtoPrinter.exe")

	// Check if the file exists
	_, err = os.Stat(pdfToPrinterPath)
	if os.IsNotExist(err) {
		return "", fmt.Errorf("PDFtoPrinter.exe not found at %s", pdfToPrinterPath)
	}

	return pdfToPrinterPath, nil
}

func PrintDocument(filePath, printerName string) error {
	pdfPrinterPath, err := GetPDFtoPrinterPath()
	if err != nil {
		log.Println("failed to get pdf printer .exe path: ", err)
		return err
	}
	log.Println("PDFtoPrinter.exe path: ", pdfPrinterPath, filePath, printerName)
	cmd := exec.Command(pdfPrinterPath, filePath, printerName)
	sa := &syscall.SysProcAttr{}
	v := reflect.ValueOf(sa).Elem()
	if f := v.FieldByName("HideWindow"); f.IsValid() && f.CanSet() && f.Kind() == reflect.Bool {
		f.SetBool(true)
	}
	cmd.SysProcAttr = sa
	// You might also want to capture stderr/stdout for more verbose errors from the external exe
	var out bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		log.Printf("Error running printPDFServices.exe: %v, stdout: %s, stderr: %s\n", err, out.String(), stderr.String())
		return fmt.Errorf("printer command failed: %w, stdout: %s, stderr: %s", err, out.String(), stderr.String())
	}
	return nil
}

func PrintThermal(printerName string, filepath string) error {
	return printWindowsThermal(printerName, filepath)
}

func printWindowsThermal(printerName string, filepath string) error {
	printer, err := goprint.GoOpenPrinter(printerName)
	if err != nil {
		log.Println("Error in opening printer:", err)
		return err
	}
	defer goprint.GoClosePrinter(printer)
	err = goprint.GoPrint(printer, filepath)

	if err != nil {
		log.Fatalln("during the func sendToPrinter, there was an error")
		return err
	}
	return nil
}

func PrintKOTTicketsByCategory(categoryIDs []int, noOfPrint int) error {
	db := database.DB

	// Prepare the query to fetch printer names
	query := `SELECT id, printer_name FROM kitchen_category WHERE id IN (`
	placeholders := make([]string, len(categoryIDs))
	args := make([]interface{}, len(categoryIDs))
	for i, id := range categoryIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	query += strings.Join(placeholders, ",") + ")"

	// Execute the query
	rows, err := db.Query(query, args...)
	if err != nil {
		return fmt.Errorf("failed to query kitchen categories: %w", err)
	}
	defer rows.Close()

	// Process the results and print tickets
	for rows.Next() {
		var id int
		var printerName string
		err := rows.Scan(&id, &printerName)
		if err != nil {
			return fmt.Errorf("failed to scan row: %w", err)
		}

		// Construct the filepath for the bin file
		filepath := fmt.Sprintf("%d.bin", id)

		// Call PrintThermal function
		for i := 0; i < noOfPrint; i++ {
			err = PrintThermal(printerName, filepath)
			if err != nil {
				return fmt.Errorf("failed to print thermal ticket for category %d: %w", id, err)
			}
		}

		log.Printf("Printed ticket for category %d on printer %s\n", id, printerName)
	}

	if err = rows.Err(); err != nil {
		return fmt.Errorf("error iterating over rows: %w", err)
	}

	return nil
}

func PrintKot(printerName string, noOfPrint int) error {
	for i := 0; i < noOfPrint; i++ {
		err := PrintThermal(printerName, "kot.bin")
		if err != nil {
			log.Println("error while printing thermal: ", err)
		}
	}
	return nil

}

// func printWindowsThermal1(printerAddress string, printerName string, filepath string, data []byte) error {
// 	dialer := net.Dialer{Timeout: 1 * time.Second}
// 	socket, err := dialer.Dial("tcp", printerAddress)

// 	if err != nil {
// 		printer, err := goprint.GoOpenPrinter(printerName)
// 		if err != nil {
// 			log.Println("Error in opening printer:", err)
// 			return err
// 		}
// 		defer goprint.GoClosePrinter(printer)
// 		err = goprint.GoPrint(printer, filepath)

// 		if err != nil {
// 			log.Fatalln("during the func sendToPrinter, there was an error")
// 			return err
// 		}
// 		return nil

// 		// return fmt.Errorf("error connecting to printer: %v", err)
// 	}
// 	defer socket.Close()
// 	p := escpos.New(socket)
// 	_, err = p.Write(string(data))
// 	if err != nil {
// 		return fmt.Errorf("error writing to printer: %v", err)
// 	}

// 	p.Print()
// 	return nil
// }

// func printWindowsThermal(printerAddress string, printerName string, filepath string, data []byte) error {
// 	printer, err := goprint.GoOpenPrinter(printerName)
// 	if err != nil {
// 		log.Println("Error in opening printer:", err)
// 		return err
// 	}
// 	defer goprint.GoClosePrinter(printer)
// 	err = goprint.GoPrint(printer, filepath)

// 	if err != nil {
// 		log.Fatalln("during the func sendToPrinter, there was an error")
// 		return err
// 	}
// 	return nil
// }
