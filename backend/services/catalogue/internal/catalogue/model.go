package catalogue

// Article represents an article in the catalogue.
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

// ArticleFilter selects the articles to list. A nil field does not filter.
type ArticleFilter struct {
	Search     string
	CategoryID *int
	MinPrice   *int64 // in cents
	MaxPrice   *int64 // in cents
	InStock    *bool
}
