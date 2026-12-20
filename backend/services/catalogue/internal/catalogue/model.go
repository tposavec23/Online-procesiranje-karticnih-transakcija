package catalogue

// Article is a single item in the catalogue.
type Article struct {
	ID                int    `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	Category          string `json:"category"`
	Price             int64  `json:"price"`
	AvailableQuantity int    `json:"availableQuantity"`
}

type StockItem struct {
	Code     string `json:"code"`
	Quantity int    `json:"quantity"`
}

type StockUpdateRequest struct {
	TransactionID string      `json:"transactionId"`
	Items         []StockItem `json:"items"`
}
