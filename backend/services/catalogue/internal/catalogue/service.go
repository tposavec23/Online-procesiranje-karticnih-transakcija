package catalogue

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

var errInvalidStockUpdate = errors.New("invalid stock update request")

// ArticleService fetches catalogue articles.
type ArticleService struct {
	repo *ArticleRepository
}

func NewArticleService(repo *ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) fetchAll(ctx context.Context, filter ArticleFilter, limit, offset int) ([]Article, error) {
	articles, err := s.repo.fetchAll(ctx, filter, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("fetch all articles: %w", err)
	}
	if articles == nil {
		articles = []Article{} // JSON is [] instead of null when there are no articles
	}
	return articles, nil
}

func (s *ArticleService) fetchByID(ctx context.Context, id int) (Article, error) {
	article, err := s.repo.fetchByID(ctx, id)
	if err != nil {
		return Article{}, fmt.Errorf("fetch article: %w", err)
	}
	return article, nil
}

func (s *ArticleService) decreaseStock(ctx context.Context, request StockUpdateRequest) error {
	var transactionID pgtype.UUID
	if err := transactionID.Scan(request.TransactionID); err != nil || !transactionID.Valid || transactionID.Bytes == [16]byte{} {
		return errInvalidStockUpdate
	}

	if len(request.Items) == 0 {
		return errInvalidStockUpdate
	}

	for _, item := range request.Items {
		if strings.TrimSpace(item.Code) == "" || item.Quantity <= 0 {
			return errInvalidStockUpdate
		}
	}

	request.TransactionID = transactionID.String()

	sort.Slice(request.Items, func(i, j int) bool {
		return request.Items[i].Code < request.Items[j].Code
	})

	if err := s.repo.decreaseStock(ctx, request); err != nil {
		return fmt.Errorf("decrease stock: %w", err)
	}

	return nil
}
