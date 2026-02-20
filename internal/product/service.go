package product

import (
	"context"
)

type Service struct {
	repo *Repo
}

type PaginatedProducts struct {
	Products []Product `json:"products"`
	Page     int       `json:"page"`
	Limit    int       `json:"limit"`
	Total    int64     `json:"total"`
}

func NewService(repo *Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input ProductCreateInput) (Product, error) {
	p := Product{
		Name:        input.Name,
		Description: input.Description,
		PriceCents:  input.PriceCents,
	}

	return s.repo.Create(ctx, p)
}

func (s *Service) GetByID(ctx context.Context, id string) (Product, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) List(ctx context.Context, page int, limit int) (PaginatedProducts, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}

	products, total, err := s.repo.List(ctx, int64(page), int64(limit))
	if err != nil {
		return PaginatedProducts{}, err
	}

	return PaginatedProducts{
		Products: products,
		Page:     page,
		Limit:    limit,
		Total:    total,
	}, nil
}

func (s *Service) Update(ctx context.Context, id string, input ProductUpdateInput) (Product, error) {
	return s.repo.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
