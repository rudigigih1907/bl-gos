package services

import (
	"strings"
	"time"
)

type BLService struct {
	dbService *DatabaseService
}

func NewBLService(dbSvc *DatabaseService) *BLService {
	return &BLService{dbService: dbSvc}
}

func (b *BLService) FormatDateBL(isoDate string) string {
	if isoDate == "" {
		return ""
	}
	t, err := time.Parse("2006-01-02", isoDate)
	if err != nil {
		return strings.ToUpper(isoDate)
	}
	return strings.ToUpper(t.Format("January 02, 2006"))
}
