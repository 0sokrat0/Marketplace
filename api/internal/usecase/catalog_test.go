package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/usecase"
	"github.com/0sokrat0/marketplace/internal/usecase/catalog"
	"go.uber.org/mock/gomock"
)

func newCatalog(t *testing.T) (usecase.Catalog, *MockCatalogRepo) {
	t.Helper()

	repo := NewMockCatalogRepo(gomock.NewController(t))

	return catalog.New(repo), repo
}

func TestCatalogSaveCategory(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		taken bool
		want  error
	}{
		{"blank name", "  ", false, entity.ErrInvalidName},
		{"duplicate name", "Книги", true, entity.ErrCategoryExists},
		{"free name", "Книги", false, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, repo := newCatalog(t)

			if !errors.Is(tc.want, entity.ErrInvalidName) {
				repo.EXPECT().CategoryNameTaken(gomock.Any(), "Книги", 0).Return(tc.taken, nil)
			}

			if tc.want == nil {
				repo.EXPECT().StoreCategory(gomock.Any(), gomock.Any()).Return(nil)
			}

			_, err := uc.SaveCategory(context.Background(), entity.Category{Name: tc.input})

			if tc.want == nil {
				requireNoErr(t, err)

				return
			}

			requireErr(t, err, tc.want)
		})
	}
}

func TestCatalogDeleteUsedPickupPointIsRejected(t *testing.T) {
	t.Parallel()

	uc, repo := newCatalog(t)

	repo.EXPECT().PickupPointUsed(gomock.Any(), 1).Return(true, nil)

	requireErr(t, uc.DeletePickupPoint(context.Background(), 1), entity.ErrPickupPointUsed)
}

func TestCatalogSavePickupPointValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		point entity.PickupPoint
		want  error
	}{
		{"no name", entity.PickupPoint{Address: "Москва"}, entity.ErrInvalidName},
		{"no address", entity.PickupPoint{Name: "ПВЗ"}, entity.ErrInvalidAddress},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, _ := newCatalog(t)

			_, err := uc.SavePickupPoint(context.Background(), tc.point)

			requireErr(t, err, tc.want)
		})
	}
}

func TestCatalogProductsSearchIgnoresCaseForCyrillic(t *testing.T) {
	t.Parallel()

	uc, repo := newCatalog(t)

	repo.EXPECT().Products(gomock.Any(), gomock.Any()).Return([]entity.Product{{Name: "Кружка керамическая"}, {Name: "Блокнот"}}, nil)

	found, err := uc.Products(context.Background(), entity.ProductFilter{Search: "КРУЖКА"})

	requireNoErr(t, err)

	if len(found) != 1 || found[0].Name != "Кружка керамическая" {
		t.Fatalf("unexpected result: %+v", found)
	}
}

func TestCatalogSaveProductValidation(t *testing.T) {
	t.Parallel()

	zero := 0

	tests := []struct {
		name    string
		product entity.Product
		want    error
	}{
		{"blank name", entity.Product{Name: " ", CategoryID: 1}, entity.ErrInvalidName},
		{"negative price", entity.Product{Name: "Товар", Price: -1, CategoryID: 1}, entity.ErrInvalidProduct},
		{"negative stock", entity.Product{Name: "Товар", Stock: -1, CategoryID: 1}, entity.ErrInvalidProduct},
		{"zero pack size", entity.Product{Name: "Товар", PackSize: &zero, CategoryID: 1}, entity.ErrInvalidProduct},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			uc, _ := newCatalog(t)

			_, err := uc.SaveProduct(context.Background(), &tc.product)

			requireErr(t, err, tc.want)
		})
	}
}

func TestCatalogSaveProductUnknownCategoryIsRejected(t *testing.T) {
	t.Parallel()

	uc, repo := newCatalog(t)

	repo.EXPECT().CategoryExists(gomock.Any(), 99).Return(false, nil)

	_, err := uc.SaveProduct(context.Background(), &entity.Product{Name: "Товар", CategoryID: 99})

	requireErr(t, err, entity.ErrInvalidProduct)
}

func TestCatalogSaveProductNormalizesInput(t *testing.T) {
	t.Parallel()

	uc, repo := newCatalog(t)

	repo.EXPECT().CategoryExists(gomock.Any(), 1).Return(true, nil)
	repo.EXPECT().StoreProduct(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, p *entity.Product) error {
		if p.Name != "Товар" || p.Price != 10.13 || p.ImageFileName != "pic.png" {
			t.Fatalf("input is not normalized: %+v", p)
		}

		p.ID = 5

		return nil
	})
	repo.EXPECT().GetProduct(gomock.Any(), 5).Return(entity.Product{ID: 5}, nil)

	_, err := uc.SaveProduct(context.Background(), &entity.Product{Name: " Товар ", Price: 10.126, ImageFileName: "../x/pic.png", CategoryID: 1})

	requireNoErr(t, err)
}
