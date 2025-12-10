//go:build linux || darwin
// +build linux darwin

package print_pdf

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strings"

	"eresto_pos/backend/database"
)

func GetListOfInstalledPrinters() ([]string, error) {
	switch runtime.GOOS {
	case "linux":
		return getLinuxPrinters()
	case "darwin":
		return getDarwinPrinters()
	default:
		return nil, fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

func getLinuxPrinters() ([]string, error) {
	cmd := exec.Command("lpstat", "-a")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get Linux printers: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	var printers []string
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			printers = append(printers, fields[0])
		}
	}
	return printers, nil
}

func getDarwinPrinters() ([]string, error) {
	cmd := exec.Command("lpstat", "-p")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get macOS printers: %v", err)
	}

	lines := strings.Split(string(output), "\n")
	var printers []string
	for _, line := range lines {
		if strings.HasPrefix(line, "printer") {
			fields := strings.Fields(line)
			if len(fields) > 1 {
				printers = append(printers, fields[1])
			}
		}
	}
	return printers, nil
}

func PrintDocument(filePath, printerName string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin", "linux":
		cmd = exec.Command("lpr", "-P", printerName, filePath)
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to execute print command: %v", err)
	}

	return nil
}

func PrintThermal(printerName string, filepath string) error {
	return printUnixThermal(printerName, filepath)
}

func printUnixThermal(printerName string, filepath string) error {
	err := PrintDocument(filepath, printerName)
	if err == nil {
		return nil
	} else {
		log.Println("Printer name: ", printerName)
		log.Println("file path: ", filepath)
		log.Println("erro while using linux usb:", err)
		return err
	}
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

// func printUnixThermal(printerAddress string, printerName string, filepath string, data []byte) error {
// 	err := printUnixNetwork(printerAddress, data)
// 	if err != nil{
// 		// Try USB printing first for Linux
// 		// err := printLinuxUSB(data)
// 		err := PrintDocument(filepath, printerName)
// 		if err == nil {
// 			return nil
// 		} else {
// 			log.Println("Printer name: ",printerName)
// 			log.Println("file path: ",filepath)
// 			log.Println("erro while using linux usb:", err)
// 			return err
// 		}
// 	}

// 	// Network printing for both Linux and macOS
// 	return nil
// }

// func printLinuxUSB(data []byte) error {
// 	if runtime.GOOS != "linux" {
// 		return fmt.Errorf("USB printing is only supported on Linux")
// 	}

// 	// Use lp command for Linux USB printing
// 	cmd := exec.Command("lp", "-d", "usb")
// 	stdin, err := cmd.StdinPipe()
// 	if err != nil {
// 		return fmt.Errorf("error creating stdin pipe: %v", err)
// 	}

// 	if err := cmd.Start(); err != nil {
// 		return fmt.Errorf("error starting lp command: %v", err)
// 	}

// 	if _, err := stdin.Write(data); err != nil {
// 		return fmt.Errorf("error writing data to lp command: %v", err)
// 	}

// 	if err := stdin.Close(); err != nil {
// 		return fmt.Errorf("error closing stdin pipe: %v", err)
// 	}

// 	if err := cmd.Wait(); err != nil {
// 		return fmt.Errorf("error waiting for lp command to finish: %v", err)
// 	}

// 	return nil
// }

// func printUnixNetwork(printerAddress string, data []byte) error {
// 	dialer := net.Dialer{Timeout: 1 * time.Second}
// 	socket, err := dialer.Dial("tcp", printerAddress)
// 	if err != nil {
// 		return fmt.Errorf("error connecting to printer: %v", err)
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
