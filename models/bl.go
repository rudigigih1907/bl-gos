package models

type BillOfLading struct {
	ID int    `json:"id"`
	BLNo string `json:"bl_no"`
	SerialNo string `json:"serial_no"`
	Shipper string `json:"shipper"`                  
	Consignee string `json:"consignee"`
	NotifyParty string `json:"notify_party"`             
	PreCarriage string `json:"pre_carriage"`            
	PlaceOfReceipt string `json:"place_of_receipt"`
	OceanVessel string `json:"ocean_vessel"`
	PortOfLoading string `json:"port_of_loading"`
	PortOfDischarge string `json:"port_of_discharge"`
	PlaceOfDelivery string `json:"place_of_delivery"`
	ArrivalContact string `json:"arrival_contact"`
	MarksAndNumbers string `json:"marks_and_numbers"`
	NoOfPkgs string `json:"no_of_pkgs"`
	DescriptionOfGoods string `json:"description_of_goods"`
	GrossWeight string `json:"gross_weight"`             
	Measurement string `json:"measurement"`
	TotalContainersWords string `json:"total_containers_words"`
	FreightAndCharges string `json:"freight_and_charges"`
	RevenueTons string `json:"revenue_tons"`
	Rate string `json:"rate"`
	PerUnit string `json:"per_unit"`
	Prepaid string `json:"prepaid"`
	Collect string `json:"collect"`
	ExchangeRate string `json:"exchange_rate"`
	PrepaidAt string `json:"prepaid_at"`
	PayableAt string `json:"payable_at"`
	PlaceOfIssue string `json:"place_of_issue"`
	DateOfIssue string `json:"date_of_issue"`
	TotalPrepaidNational string `json:"total_prepaid_national"`
	NoOfOriginalBL string `json:"no_of_original_bl"`
	LadenOnBoardDate string `json:"laden_on_board_date"`
	LadenOnBoardBy string `json:"laden_on_board_by"`
	AttachmentDesc string `json:"attachment_desc"`
	AttachmentMarks string `json:"attachment_marks"`
}
