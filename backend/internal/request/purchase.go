package request

type PurchaseItemInput struct {
	ProductID int     `json:"product_id"`
	UnitID    int     `json:"unit_id"`
	Qty       float64 `json:"qty"`
	CostPrice float64 `json:"cost_price"`
}

type PurchaseRequestCreate struct {
	SupplierID   uint                `json:"supplier_id"`
	PurchaseDate string              `json:"purchase_date"`
	Items        []PurchaseItemInput `json:"items"`
}

type StockAdjust struct {
	ProductID  int      `json:"product_id"`
	CountedQty *float64 `json:"counted_qty"`
}
