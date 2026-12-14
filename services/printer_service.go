package services

import (
	"bl-gos/spooler"
)

type PrinterService struct {
	dbService *DatabaseService
	blService *BLService
}

func NewPrinterService(dbSvc *DatabaseService, blSvc *BLService) *PrinterService {
	return &PrinterService{
		dbService: dbSvc,
		blService: blSvc,
	}
}

func (p *PrinterService) GetPrinters() ([]string, error) {
	return spooler.ListPrinters()
}