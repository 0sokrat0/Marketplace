package cart

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/pkg/sqlite"
)

type Repo struct {
	*sqlite.SQLite
}

func New(db *sqlite.SQLite) repo.CartRepo {
	return &Repo{db}
}

func (r *Repo) Cart(ctx context.Context, userID int) (entity.Cart, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT p.id, p.name, p.image_file_name, p.price, p.stock, p.is_available, c.quantity
		FROM cart_item c JOIN product p ON p.id = c.product_id WHERE c.user_id = ? ORDER BY p.name`, userID)
	if err != nil {
		return entity.Cart{}, fmt.Errorf("CartRepo - Cart - r.DB.QueryContext: %w", err)
	}
	defer rows.Close()

	cart := entity.Cart{Items: []entity.CartItem{}}

	for rows.Next() {
		var item entity.CartItem

		product := &item.Product

		if err := rows.Scan(&product.ID, &product.Name, &product.ImageFileName, &product.Price, &product.Stock,
			&product.IsAvailable, &item.Quantity); err != nil {
			return entity.Cart{}, fmt.Errorf("CartRepo - Cart - rows.Scan: %w", err)
		}

		cart.Items = append(cart.Items, item)
	}

	if err := rows.Err(); err != nil {
		return entity.Cart{}, fmt.Errorf("CartRepo - Cart - rows.Err: %w", err)
	}

	return cart, nil
}

func (r *Repo) Quantity(ctx context.Context, userID, productID int) (int, error) {
	var quantity int

	err := r.DB.QueryRowContext(ctx, `SELECT quantity FROM cart_item WHERE user_id = ? AND product_id = ?`, userID, productID).
		Scan(&quantity)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}

		return 0, fmt.Errorf("CartRepo - Quantity - r.DB.QueryRowContext: %w", err)
	}

	return quantity, nil
}

func (r *Repo) SetQuantity(ctx context.Context, userID, productID, quantity int) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO cart_item(user_id, product_id, quantity) VALUES(?, ?, ?)
		ON CONFLICT(user_id, product_id) DO UPDATE SET quantity = excluded.quantity`, userID, productID, quantity)
	if err != nil {
		return fmt.Errorf("CartRepo - SetQuantity - r.DB.ExecContext: %w", err)
	}

	return nil
}

func (r *Repo) Remove(ctx context.Context, userID, productID int) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM cart_item WHERE user_id = ? AND product_id = ?`, userID, productID)
	if err != nil {
		return fmt.Errorf("CartRepo - Remove - r.DB.ExecContext: %w", err)
	}

	return nil
}

func (r *Repo) FavoriteIDs(ctx context.Context, userID int) ([]int, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT product_id FROM favorite WHERE user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("CartRepo - FavoriteIDs - r.DB.QueryContext: %w", err)
	}
	defer rows.Close()

	ids := []int{}

	for rows.Next() {
		var id int

		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("CartRepo - FavoriteIDs - rows.Scan: %w", err)
		}

		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("CartRepo - FavoriteIDs - rows.Err: %w", err)
	}

	return ids, nil
}

func (r *Repo) IsFavorite(ctx context.Context, userID, productID int) (bool, error) {
	return r.Exists(ctx, `SELECT 1 FROM favorite WHERE user_id = ? AND product_id = ?`, userID, productID)
}

func (r *Repo) AddFavorite(ctx context.Context, userID, productID int) error {
	_, err := r.DB.ExecContext(ctx, `INSERT OR IGNORE INTO favorite(user_id, product_id) VALUES(?, ?)`, userID, productID)
	if err != nil {
		return fmt.Errorf("CartRepo - AddFavorite - r.DB.ExecContext: %w", err)
	}

	return nil
}

func (r *Repo) RemoveFavorite(ctx context.Context, userID, productID int) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM favorite WHERE user_id = ? AND product_id = ?`, userID, productID)
	if err != nil {
		return fmt.Errorf("CartRepo - RemoveFavorite - r.DB.ExecContext: %w", err)
	}

	return nil
}
