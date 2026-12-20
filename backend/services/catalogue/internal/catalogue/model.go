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

// ArticleFilter selects the articles to list. A nil field does not filter.
type ArticleFilter struct {
	Search     string
	CategoryID *int
	MinPrice   *int64 // in cents
	MaxPrice   *int64 // in cents
	InStock    *bool
}
