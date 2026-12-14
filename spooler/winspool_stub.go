//go:build !windows

package spooler

import (
	"fmt"
	"os"
)

func ListPrinters() ([]string, error) {
	return []string{
		"EPSON LQ-2190 ESC/P2 (Simulasi macOS)",
		"Save to File (.prn)",
	}, nil
}

func SendRawBytes(printerName, docTitle string, rawBytes []byte) error {
	fileName := fmt.Sprintf("%s.prn", docTitle)
	if err := os.WriteFile(fileName, rawBytes, 0644); err != nil {
		return fmt.Errorf("gagal menyimpan simulasi cetak: %v", err)
	}
	return nil
}
