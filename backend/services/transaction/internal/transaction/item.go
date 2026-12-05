package transaction

// maxAmount is the largest amount a transaction can store: 99 999 999.99 EUR, the limit of numeric(10,2).
const maxAmount Amount = 9_999_999_999

// Item is one line of a sale: an article code, the price of one piece and the number of pieces.
type Item struct {
	Code      string
	UnitPrice Amount
	Quantity  int64
}

func totalAmount(items []Item) (Amount, error) {
	if len(items) == 0 {
		return 0, &ValidationError{Field: "items", Code: "required"}
	}

	var total Amount
	for _, it := range items {
		if it.Code == "" || it.UnitPrice < 1 || it.Quantity < 1 {
			return 0, &ValidationError{Field: "items", Code: "invalid"}
		}
		if it.UnitPrice > (maxAmount-total)/Amount(it.Quantity) {
			return 0, &ValidationError{Field: "items", Code: "too_large"}
		}
		total += it.UnitPrice * Amount(it.Quantity)
	}

	return total, nil
}
