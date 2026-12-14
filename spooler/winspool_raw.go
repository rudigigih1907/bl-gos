//go:build windows

package spooler

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	winspool             = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinterW     = winspool.NewProc("OpenPrinterW")
	procClosePrinter     = winspool.NewProc("ClosePrinter")
	procStartDocPrinterW = winspool.NewProc("StartDocPrinterW")
	procEndDocPrinter    = winspool.NewProc("EndDocPrinter")
	procStartPagePrinter = winspool.NewProc("StartPagePrinter")
	procEndPagePrinter   = winspool.NewProc("EndPagePrinter")
	procWritePrinter     = winspool.NewProc("WritePrinter")
	procEnumPrintersW    = winspool.NewProc("EnumPrintersW")
)

const (
	PRINTER_ENUM_LOCAL       = 0x00000002
	PRINTER_ENUM_CONNECTIONS = 0x00000004
)

type docInfo1W struct {
	pDocName    *uint16
	pOutputFile *uint16
	pDatatype   *uint16
}

type printerInfo4W struct {
	pPrinterName *uint16
	pServerName  *uint16
	Attributes   uint32
}

func ListPrinters() ([]string, error) {
	flags := uint32(PRINTER_ENUM_LOCAL | PRINTER_ENUM_CONNECTIONS)
	var bytesNeeded, countReturned uint32

	procEnumPrintersW.Call(uintptr(flags), 0, 4, 0, 0, (unsafe.Pointer(&bytesNeeded)), uintptr(unsafe.Pointer(&countReturned)))
	if bytesNeeded == 0 {
		return []string{}, nil
	}

	buf := make([]byte, bytesNeeded)
	ret, _, err := procEnumPrintersW.Call(
		uintptr(flags), 0, 4,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(bytesNeeded),
		uintptr(unsafe.Pointer(&bytesNeeded)),
		uintptr(unsafe.Pointer(&countReturned)),
	)
	if ret == 0 {
		return nil, fmt.Errorf("EnumPrintersW gagal: %v", err)
	}

	printers := make([]string, 0, countReturned)
	infoSlice := unsafe.Slice((*printerInfo4W)(unsafe.Pointer(&buf[0])), countReturned)
	for _, info := range infoSlice {
		if info.pPrinterName != nil {
			name := syscall.UTF16ToString(unsafe.Slice(info.pPrinterName, 256))
			printers = append(printers, name)
		}
	}
	return printers, nil
}

func SendRawBytes(printerName, docTitle string, rawBytes []byte) error {
	var hPrinter syscall.Handle
	pNameUTF16, err := syscall.UTF16PtrFromString(printerName)
	if err != nil {
		return err
	}

	ret, _, sysErr := procOpenPrinterW.Call(uintptr(unsafe.Pointer(pNameUTF16)), uintptr(unsafe.Pointer(&hPrinter)), 0)
	if ret == 0 {
		return fmt.Errorf("OpenPrinterW gagal untuk '%s': %v", printerName, sysErr)
	}
	defer procClosePrinter.Call(uintptr(hPrinter))

	docNameUTF16, _ := syscall.UTF16PtrFromString(docTitle)
	dataTypeUTF16, _ := syscall.UTF16PtrFromString("RAW")
	di := docInfo1W{pDocName: docNameUTF16, pOutputFile: nil, pDatatype: dataTypeUTF16})

	ret, _, sysErr = procStartDocPrinterW.Call(uintptr(hPrinter), 1, uintptr(unsafe.Pointer(&di)))
	if ret == 0 {
		return fmt.Errorf("StartDocPrinterW gagal: %v", sysErr)
	}
	defer procEndDocPrinter.Call(uintptr(hPrinter))

	ret, _, sysErr = procStartPagePrinter.Call(uintptr(hPrinter))
	if ret == 0 {
		return fmt.Errorf("StartPagePrinter gagal: %v", sysErr)
	}
	
	defer procEndPagePrinter.Call(uintptr(hPrinter))

	var bytesWritten uint32
	ret, _, sysErr = procWritePrinter.Call(
		uintptr(hPrinter),
		uintptr(unsafe.Pointer(&rawBytes[0])),
		uintptr(len(rawBytes)),
		uintptr(unsafe.Pointer(&bytesWritten)),
	)
	if ret == 0 {
		return fmt.Errorf("WritePrinter gagal: %v", sysErr)
	}
	return nil
}