package services

import (
    "database/sql"
    "bl-gos/models"
    "os"
    "sync"
	"log"
    "fmt"

    _ "github.com/go-sql-driver/mysql"
)

type DatabaseService struct {
    mu          sync.RWMutex
    db          *sql.DB
    schemaQuery string
}

func NewDatabaseService() *DatabaseService {
    s := &DatabaseService{}
    _ = s.ConnectDB()
    return s
}

func (s *DatabaseService) ConnectDB() error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if s.db != nil {
        _ = s.db.Close()
    }

    // Ambil DSN dari Environment Variable (os.Getenv)
    dsn := os.Getenv("MYSQL_DSN")
    if dsn == "" {
        // Fallback default jika ENV belum diset
        dsn = "Admin:Adminjkt168#$@tcp(10.60.192.101:3306)/go_shipping_db?parseTime=true"
    }

    db, err := sql.Open("mysql", dsn)
    if err != nil {
        return err
    }
    if err := db.Ping(); err != nil {
        return err
    }
    s.db = db

	log.Println("Koneksi database MySQL berhasil terhubung!")

    // Otomatis jalankan sql/schema.sql saat aplikasi terkoneksi ke MySQL
    if schemaBytes, err := os.ReadFile("sql/schema.sql"); err == nil {
        _, _ = s.db.Exec(string(schemaBytes))
    }
    return nil
}

// SaveBL hanya membaca query dari file sql/insert_bl.sql dan menyimpannya ke MySQL Server
func (s *DatabaseService) SaveBL(bl models.BillOfLading) (string, error) {
	if s.db == nil {
		if err := s.ConnectDB(); err != nil {
			return "", fmt.Errorf("koneksi MySQL gagal: %v", err)
		}
	}

	queryBytes, err := os.ReadFile("sql/insert_bl.sql")
	if err != nil {
		return "", fmt.Errorf("gagal membaca file sql/insert_bl.sql: %v", err)
	}

	_, err = s.db.Exec(string(queryBytes),
		bl.BLNo, bl.SerialNo, bl.Shipper, bl.Consignee, bl.NotifyParty, bl.PreCarriage, bl.PlaceOfReceipt,
		bl.OceanVessel, bl.PortOfLoading, bl.PortOfDischarge, bl.PlaceOfDelivery, bl.ArrivalContact,
		bl.MarksAndNumbers, bl.NoOfPkgs, bl.DescriptionOfGoods, bl.GrossWeight, bl.Measurement,
		bl.TotalContainersWords, bl.FreightAndCharges, bl.RevenueTons, bl.Rate, bl.PerUnit, bl.Prepaid,
		bl.Collect, bl.ExchangeRate, bl.PrepaidAt, bl.PayableAt, bl.PlaceOfIssue, bl.DateOfIssue,
		bl.TotalPrepaidNational, bl.NoOfOriginalBL, bl.LadenOnBoardDate, bl.LadenOnBoardBy,
		bl.AttachmentDesc, bl.AttachmentMarks,
	)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("B/L %s berhasil disimpan ke database MySQL!", bl.BLNo), nil
}

func (s *DatabaseService) GetBLList() ([]models.BillOfLading, error) {
	if s.db == nil {
		if err := s.ConnectDB(); err != nil {
			return nil, fmt.Errorf("belum terhubung ke MySQL: %v", err)
		}
	}
	
	rows, err := s.db.Query(`
		SELECT id, bl_no, serial_no, shipper, consignee, notify_party, pre_carriage, place_of_receipt,
		ocean_vessel, port_of_loading, port_of_discharge, place_of_delivery, arrival_contact,
		marks_and_numbers, no_of_pkgs, description_of_goods, gross_weight, measurement,
		total_containers_words, freight_and_charges, revenue_tons, rate, per_unit, prepaid,
		collect, exchange_rate, prepaid_at, payable_at, place_of_issue,
		DATE_FORMAT(date_of_issue, '%Y-%m-%d'), total_prepaid_national, no_of_original_bl,
		DATE_FORMAT(laden_on_board_date, '%Y-%m-%d'), laden_on_board_by,
		attachment_desc, attachment_marks
		FROM bills_of_lading ORDER BY id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.BillOfLading
	for rows.Next() {
		var b models.BillOfLading
		if err := rows.Scan(
			&b.ID, &b.BLNo, &b.SerialNo, &b.Shipper, &b.Consignee, &b.NotifyParty, &b.PreCarriage, &b.PlaceOfReceipt,
			&b.OceanVessel, &b.PortOfLoading, &b.PortOfDischarge, &b.PlaceOfDelivery, &b.ArrivalContact,
			&b.MarksAndNumbers, &b.NoOfPkgs, &b.DescriptionOfGoods, &b.GrossWeight, &b.Measurement,
			&b.TotalContainersWords, &b.FreightAndCharges, &b.RevenueTons, &b.Rate, &b.PerUnit, &b.Prepaid,
			&b.Collect, &b.ExchangeRate, &b.PrepaidAt, &b.PayableAt, &b.PlaceOfIssue,
			&b.DateOfIssue, &b.TotalPrepaidNational, &b.NoOfOriginalBL,
			&b.LadenOnBoardDate, &b.LadenOnBoardBy, &b.AttachmentDesc, &b.AttachmentMarks,
		); err == nil {
			list = append(list, b)
		}
	}
	return list, nil
}