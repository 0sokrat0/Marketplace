package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/pkg/sqlite"
)

const _productSelect = `SELECT p.id, p.name, p.description, p.price, p.image_file_name, p.category_id, c.name, p.stock,
	p.pack_size, p.is_available,
	COALESCE((SELECT ROUND(AVG(rating), 1) FROM review WHERE product_id = p.id), 0),
	(SELECT COUNT(*) FROM review WHERE product_id = p.id)
	FROM product p JOIN category c ON c.id = p.category_id `

type Repo struct {
	*sqlite.SQLite
}

func New(db *sqlite.SQLite) repo.CatalogRepo {
	return &Repo{db}
}

func (r *Repo) Categories(ctx context.Context) ([]entity.Category, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, name FROM category ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("CatalogRepo - Categories - r.DB.QueryContext: %w", err)
	}
	defer rows.Close()

	categories := []entity.Category{}

	for rows.Next() {
		var category entity.Category

		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, fmt.Errorf("CatalogRepo - Categories - rows.Scan: %w", err)
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("CatalogRepo - Categories - rows.Err: %w", err)
	}

	return categories, nil
}

func (r *Repo) CategoryExists(ctx context.Context, id int) (bool, error) {
	return r.Exists(ctx, `SELECT 1 FROM category WHERE id = ?`, id)
}

func (r *Repo) CategoryNameTaken(ctx context.Context, name string, ownID int) (bool, error) {
	return r.Exists(ctx, `SELECT 1 FROM category WHERE name = ? AND id != ?`, name, ownID)
}

func (r *Repo) StoreCategory(ctx context.Context, category *entity.Category) error {
	if category.ID != 0 {
		res, err := r.DB.ExecContext(ctx, `UPDATE category SET name = ? WHERE id = ?`, category.Name, category.ID)

		return sqlite.RequireAffected(res, err, entity.ErrCategoryNotFound)
	}

	res, err := r.DB.ExecContext(ctx, `INSERT INTO category(name) VALUES(?)`, category.Name)
	if err != nil {
		return fmt.Errorf("CatalogRepo - StoreCategory - r.DB.ExecContext: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("CatalogRepo - StoreCategory - res.LastInsertId: %w", err)
	}

	category.ID = int(id)

	return nil
}

func (r *Repo) PickupPoints(ctx context.Context) ([]entity.PickupPoint, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT id, name, address FROM pickup_point ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("CatalogRepo - PickupPoints - r.DB.QueryContext: %w", err)
	}
	defer rows.Close()

	points := []entity.PickupPoint{}

	for rows.Next() {
		var point entity.PickupPoint

		if err := rows.Scan(&point.ID, &point.Name, &point.Address); err != nil {
			return nil, fmt.Errorf("CatalogRepo - PickupPoints - rows.Scan: %w", err)
		}

		points = append(points, point)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("CatalogRepo - PickupPoints - rows.Err: %w", err)
	}

	return points, nil
}

func (r *Repo) GetPickupPoint(ctx context.Context, id int) (entity.PickupPoint, error) {
	var point entity.PickupPoint

	err := r.DB.QueryRowContext(ctx, `SELECT id, name, address FROM pickup_point WHERE id = ?`, id).
		Scan(&point.ID, &point.Name, &point.Address)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.PickupPoint{}, entity.ErrPickupPointNotFound
		}

		return entity.PickupPoint{}, fmt.Errorf("CatalogRepo - GetPickupPoint - r.DB.QueryRowContext: %w", err)
	}

	return point, nil
}

func (r *Repo) PickupPointUsed(ctx context.Context, id int) (bool, error) {
	return r.Exists(ctx, `SELECT 1 FROM orders WHERE pickup_point_id = ?`, id)
}

func (r *Repo) StorePickupPoint(ctx context.Context, point *entity.PickupPoint) error {
	if point.ID != 0 {
		res, err := r.DB.ExecContext(ctx, `UPDATE pickup_point SET name = ?, address = ? WHERE id = ?`,
			point.Name, point.Address, point.ID)

		return sqlite.RequireAffected(res, err, entity.ErrPickupPointNotFound)
	}

	res, err := r.DB.ExecContext(ctx, `INSERT INTO pickup_point(name, address) VALUES(?, ?)`, point.Name, point.Address)
	if err != nil {
		return fmt.Errorf("CatalogRepo - StorePickupPoint - r.DB.ExecContext: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("CatalogRepo - StorePickupPoint - res.LastInsertId: %w", err)
	}

	point.ID = int(id)

	return nil
}

func (r *Repo) DeletePickupPoint(ctx context.Context, id int) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM pickup_point WHERE id = ?`, id)

	return sqlite.RequireAffected(res, err, entity.ErrPickupPointNotFound)
}

func (r *Repo) Products(ctx context.Context, filter entity.ProductFilter) ([]entity.Product, error) {
	where, args := `WHERE 1 = 1`, []any{}

	if filter.CategoryID != 0 {
		where, args = where+` AND p.category_id = ?`, append(args, filter.CategoryID)
	}

	if filter.MinPrice != nil {
		where, args = where+` AND p.price >= ?`, append(args, *filter.MinPrice)
	}

	if filter.MaxPrice != nil {
		where, args = where+` AND p.price <= ?`, append(args, *filter.MaxPrice)
	}

	return queryProducts(ctx, r.DB, where, args...)
}

func (r *Repo) GetProduct(ctx context.Context, id int) (entity.Product, error) {
	products, err := queryProducts(ctx, r.DB, `WHERE p.id = ?`, id)
	if err != nil {
		return entity.Product{}, err
	}

	if len(products) == 0 {
		return entity.Product{}, entity.ErrProductNotFound
	}

	return products[0], nil
}

func (r *Repo) StoreProduct(ctx context.Context, product *entity.Product) error {
	if product.ID != 0 {
		res, err := r.DB.ExecContext(ctx, `UPDATE product SET name = ?, description = ?, price = ?, image_file_name = ?,
			category_id = ?, stock = ?, pack_size = ?, is_available = ? WHERE id = ?`,
			product.Name, product.Description, product.Price, product.ImageFileName, product.CategoryID,
			product.Stock, product.PackSize, product.IsAvailable, product.ID)

		return sqlite.RequireAffected(res, err, entity.ErrProductNotFound)
	}

	res, err := r.DB.ExecContext(ctx, `INSERT INTO product(name, description, price, image_file_name, category_id, stock, pack_size,
		is_available) VALUES(?, ?, ?, ?, ?, ?, ?, ?)`, product.Name, product.Description, product.Price,
		product.ImageFileName, product.CategoryID, product.Stock, product.PackSize, product.IsAvailable)
	if err != nil {
		return fmt.Errorf("CatalogRepo - StoreProduct - r.DB.ExecContext: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("CatalogRepo - StoreProduct - res.LastInsertId: %w", err)
	}

	product.ID = int(id)

	return nil
}

func (r *Repo) ProductsByIDs(ctx context.Context, ids []int) ([]entity.Product, error) {
	if len(ids) == 0 {
		return []entity.Product{}, nil
	}

	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}

	return queryProducts(ctx, r.DB, `WHERE p.id IN (?`+strings.Repeat(`, ?`, len(ids)-1)+`)`, args...)
}

func queryProducts(ctx context.Context, db *sql.DB, where string, args ...any) ([]entity.Product, error) {
	rows, err := db.QueryContext(ctx, _productSelect+where+` ORDER BY p.name`, args...)
	if err != nil {
		return nil, fmt.Errorf("CatalogRepo - queryProducts - db.QueryContext: %w", err)
	}
	defer rows.Close()

	products := []entity.Product{}

	for rows.Next() {
		var (
			product entity.Product
			pack    sql.NullInt64
		)

		if err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.ImageFileName,
			&product.CategoryID, &product.CategoryName, &product.Stock, &pack, &product.IsAvailable,
			&product.AverageRating, &product.ReviewCount); err != nil {
			return nil, fmt.Errorf("CatalogRepo - queryProducts - rows.Scan: %w", err)
		}

		if pack.Valid {
			size := int(pack.Int64)
			product.PackSize = &size
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("CatalogRepo - queryProducts - rows.Err: %w", err)
	}

	return products, nil
}
