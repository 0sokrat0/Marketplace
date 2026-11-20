package review

import (
	"context"
	"fmt"
	"time"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/pkg/sqlite"
)

type Repo struct {
	*sqlite.SQLite
}

func New(db *sqlite.SQLite) repo.ReviewRepo {
	return &Repo{db}
}

func (r *Repo) ByProduct(ctx context.Context, productID int) ([]entity.Review, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT r.id, r.productId, u.login, r.rating, r.text, r.createdAt FROM Review r
		JOIN User u ON u.id = r.userId WHERE r.productId = ? ORDER BY r.createdAt DESC`, productID)
	if err != nil {
		return nil, fmt.Errorf("ReviewRepo - ByProduct - r.DB.QueryContext: %w", err)
	}
	defer rows.Close()

	reviews := []entity.Review{}

	for rows.Next() {
		var (
			review    entity.Review
			createdAt int64
		)

		if err := rows.Scan(&review.ID, &review.ProductID, &review.UserLogin, &review.Rating, &review.Text, &createdAt); err != nil {
			return nil, fmt.Errorf("ReviewRepo - ByProduct - rows.Scan: %w", err)
		}

		review.CreatedAt = time.Unix(0, createdAt).UTC()
		reviews = append(reviews, review)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ReviewRepo - ByProduct - rows.Err: %w", err)
	}

	return reviews, nil
}

func (r *Repo) Store(ctx context.Context, userID int, review *entity.Review) error {
	err := r.DB.QueryRowContext(ctx, `INSERT INTO Review(productId, userId, rating, text, createdAt) VALUES(?, ?, ?, ?, ?)
		ON CONFLICT(productId, userId) DO UPDATE SET rating = excluded.rating, text = excluded.text, createdAt = excluded.createdAt
		RETURNING id, (SELECT login FROM User WHERE id = ?)`,
		review.ProductID, userID, review.Rating, review.Text, review.CreatedAt.UnixNano(), userID).
		Scan(&review.ID, &review.UserLogin)
	if err != nil {
		return fmt.Errorf("ReviewRepo - Store - r.DB.QueryRowContext: %w", err)
	}

	return nil
}

func (r *Repo) Delete(ctx context.Context, id int) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM Review WHERE id = ?`, id)

	return sqlite.RequireAffected(res, err, entity.ErrReviewNotFound)
}
