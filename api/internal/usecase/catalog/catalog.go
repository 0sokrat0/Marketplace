package catalog

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/internal/usecase"
)

const (
	_maxNameLen        = 200
	_maxDescriptionLen = 2000
	_maxAddressLen     = 300
)

type UseCase struct {
	repo repo.CatalogRepo
}

func New(r repo.CatalogRepo) usecase.Catalog {
	return &UseCase{repo: r}
}

func validName(name string, limit int) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(name))

	return n > 0 && n <= limit
}

func (uc *UseCase) Categories(ctx context.Context) ([]entity.Category, error) {
	categories, err := uc.repo.Categories(ctx)
	if err != nil {
		return nil, fmt.Errorf("CatalogUseCase - Categories - uc.repo.Categories: %w", err)
	}

	return categories, nil
}

func (uc *UseCase) SaveCategory(ctx context.Context, category entity.Category) (entity.Category, error) {
	if !validName(category.Name, _maxNameLen) {
		return entity.Category{}, entity.ErrInvalidName
	}

	category.Name = strings.TrimSpace(category.Name)

	taken, err := uc.repo.CategoryNameTaken(ctx, category.Name, category.ID)
	if err != nil {
		return entity.Category{}, fmt.Errorf("CatalogUseCase - SaveCategory - uc.repo.CategoryNameTaken: %w", err)
	}

	if taken {
		return entity.Category{}, entity.ErrCategoryExists
	}

	if err := uc.repo.StoreCategory(ctx, &category); err != nil {
		return entity.Category{}, fmt.Errorf("CatalogUseCase - SaveCategory - uc.repo.StoreCategory: %w", err)
	}

	return category, nil
}

func (uc *UseCase) PickupPoints(ctx context.Context) ([]entity.PickupPoint, error) {
	points, err := uc.repo.PickupPoints(ctx)
	if err != nil {
		return nil, fmt.Errorf("CatalogUseCase - PickupPoints - uc.repo.PickupPoints: %w", err)
	}

	return points, nil
}

func (uc *UseCase) SavePickupPoint(ctx context.Context, point entity.PickupPoint) (entity.PickupPoint, error) {
	if !validName(point.Name, _maxNameLen) {
		return entity.PickupPoint{}, entity.ErrInvalidName
	}

	if !validName(point.Address, _maxAddressLen) {
		return entity.PickupPoint{}, entity.ErrInvalidAddress
	}

	point.Name, point.Address = strings.TrimSpace(point.Name), strings.TrimSpace(point.Address)

	if err := uc.repo.StorePickupPoint(ctx, &point); err != nil {
		return entity.PickupPoint{}, fmt.Errorf("CatalogUseCase - SavePickupPoint - uc.repo.StorePickupPoint: %w", err)
	}

	return point, nil
}

func (uc *UseCase) DeletePickupPoint(ctx context.Context, id int) error {
	used, err := uc.repo.PickupPointUsed(ctx, id)
	if err != nil {
		return fmt.Errorf("CatalogUseCase - DeletePickupPoint - uc.repo.PickupPointUsed: %w", err)
	}

	if used {
		return entity.ErrPickupPointUsed
	}

	if err := uc.repo.DeletePickupPoint(ctx, id); err != nil {
		return fmt.Errorf("CatalogUseCase - DeletePickupPoint - uc.repo.DeletePickupPoint: %w", err)
	}

	return nil
}

func (uc *UseCase) Products(ctx context.Context, filter entity.ProductFilter) ([]entity.Product, error) {
	products, err := uc.repo.Products(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("CatalogUseCase - Products - uc.repo.Products: %w", err)
	}

	term := strings.ToLower(strings.TrimSpace(filter.Search))
	if term == "" {
		return products, nil
	}

	found := []entity.Product{}

	for i := range products {
		if strings.Contains(strings.ToLower(products[i].Name), term) {
			found = append(found, products[i])
		}
	}

	return found, nil
}

func (uc *UseCase) Product(ctx context.Context, id int) (entity.Product, error) {
	product, err := uc.repo.GetProduct(ctx, id)
	if err != nil {
		return entity.Product{}, fmt.Errorf("CatalogUseCase - Product - uc.repo.GetProduct: %w", err)
	}

	return product, nil
}

func (uc *UseCase) validateProduct(ctx context.Context, product *entity.Product) error {
	if !validName(product.Name, _maxNameLen) {
		return entity.ErrInvalidName
	}

	if utf8.RuneCountInString(product.Description) > _maxDescriptionLen || product.Price < 0 || product.Stock < 0 ||
		(product.PackSize != nil && *product.PackSize <= 0) {
		return entity.ErrInvalidProduct
	}

	exists, err := uc.repo.CategoryExists(ctx, product.CategoryID)
	if err != nil {
		return fmt.Errorf("CatalogUseCase - validateProduct - uc.repo.CategoryExists: %w", err)
	}

	if !exists {
		return entity.ErrInvalidProduct
	}

	return nil
}

func (uc *UseCase) SaveProduct(ctx context.Context, product *entity.Product) (entity.Product, error) {
	if product.ID != 0 {
		if _, err := uc.repo.GetProduct(ctx, product.ID); err != nil {
			return entity.Product{}, fmt.Errorf("CatalogUseCase - SaveProduct - uc.repo.GetProduct: %w", err)
		}
	}

	if err := uc.validateProduct(ctx, product); err != nil {
		return entity.Product{}, err
	}

	product.Name = strings.TrimSpace(product.Name)
	product.Description = strings.TrimSpace(product.Description)
	product.Price = entity.Round2(product.Price)
	product.ImageFileName = strings.TrimSpace(product.ImageFileName)

	if product.ImageFileName != "" {
		product.ImageFileName = filepath.Base(product.ImageFileName)
	}

	if err := uc.repo.StoreProduct(ctx, product); err != nil {
		return entity.Product{}, fmt.Errorf("CatalogUseCase - SaveProduct - uc.repo.StoreProduct: %w", err)
	}

	return uc.Product(ctx, product.ID)
}
