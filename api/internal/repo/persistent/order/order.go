package order

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/0sokrat0/marketplace/internal/entity"
	"github.com/0sokrat0/marketplace/internal/repo"
	"github.com/0sokrat0/marketplace/pkg/sqlite"
)

const _orderSelect = `SELECT o.id, o.user_id, u.login, o.created_at, s.name, d.name, COALESCE(o.delivery_address, ''),
	pp.id, pp.name, pp.address, i.product_id, p.name, i.quantity, i.unit_price
	FROM orders o JOIN order_status s ON s.id = o.status_id JOIN delivery_method d ON d.id = o.delivery_method_id
	JOIN user u ON u.id = o.user_id LEFT JOIN pickup_point pp ON pp.id = o.pickup_point_id
	JOIN order_item i ON i.order_id = o.id JOIN product p ON p.id = i.product_id `

type Repo struct {
	*sqlite.SQLite
}

func New(db *sqlite.SQLite) repo.OrderRepo {
	return &Repo{db}
}

type row struct {
	order     entity.Order
	item      entity.OrderItem
	createdAt int64
	pointID   sql.NullInt64
	pointName sql.NullString
	pointAddr sql.NullString
}

func (r *row) scan(rows *sql.Rows) error {
	o := &r.order

	return rows.Scan(&o.ID, &o.UserID, &o.UserLogin, &r.createdAt, &o.Status, &o.DeliveryMethod, &o.Address,
		&r.pointID, &r.pointName, &r.pointAddr, &r.item.ProductID, &r.item.Name, &r.item.Quantity, &r.item.UnitPrice)
}

func (r *row) toOrder() entity.Order {
	order := r.order
	order.CreatedAt = time.Unix(0, r.createdAt).UTC()
	order.Items = []entity.OrderItem{r.item}

	if r.pointID.Valid {
		order.PickupPoint = &entity.PickupPoint{ID: int(r.pointID.Int64), Name: r.pointName.String, Address: r.pointAddr.String}
	}

	return order
}

func (r *Repo) query(ctx context.Context, where, order string, args ...any) ([]entity.Order, error) {
	rows, err := r.DB.QueryContext(ctx, _orderSelect+where+order, args...)
	if err != nil {
		return nil, fmt.Errorf("OrderRepo - query - r.DB.QueryContext: %w", err)
	}
	defer rows.Close()

	orders := []entity.Order{}

	for rows.Next() {
		var current row

		if err := current.scan(rows); err != nil {
			return nil, fmt.Errorf("OrderRepo - query - rows.Scan: %w", err)
		}

		last := len(orders) - 1
		if last >= 0 && orders[last].ID == current.order.ID {
			orders[last].Items = append(orders[last].Items, current.item)

			continue
		}

		orders = append(orders, current.toOrder())
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("OrderRepo - query - rows.Err: %w", err)
	}

	return orders, nil
}

func (r *Repo) List(ctx context.Context, userID int, newestFirst bool) ([]entity.Order, error) {
	direction := "ASC"
	if newestFirst {
		direction = "DESC"
	}

	order := ` ORDER BY o.created_at ` + direction + `, o.id ` + direction + `, p.name`

	if userID == 0 {
		return r.query(ctx, ``, order)
	}

	return r.query(ctx, `WHERE o.user_id = ?`, order, userID)
}

func (r *Repo) Get(ctx context.Context, id, userID int) (entity.Order, error) {
	where, args := `WHERE o.id = ?`, []any{id}

	if userID != 0 {
		where, args = where+` AND o.user_id = ?`, append(args, userID)
	}

	orders, err := r.query(ctx, where, ` ORDER BY p.name`, args...)
	if err != nil {
		return entity.Order{}, err
	}

	if len(orders) == 0 {
		return entity.Order{}, entity.ErrOrderNotFound
	}

	return orders[0], nil
}

func (r *Repo) Store(ctx context.Context, order *entity.Order, clearCart bool) error {
	return r.InTx(ctx, func(tx *sql.Tx) error {
		var pointID *int
		if order.PickupPoint != nil {
			pointID = &order.PickupPoint.ID
		}

		res, err := tx.ExecContext(ctx, `INSERT INTO orders(user_id, created_at, status_id, delivery_method_id, delivery_address,
			pickup_point_id) VALUES(?, ?, (SELECT id FROM order_status WHERE name = ?),
			(SELECT id FROM delivery_method WHERE name = ?), NULLIF(?, ''), ?)`,
			order.UserID, order.CreatedAt.UnixNano(), order.Status, order.DeliveryMethod, order.Address, pointID)
		if err != nil {
			return fmt.Errorf("OrderRepo - Store - tx.ExecContext: %w", err)
		}

		id, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("OrderRepo - Store - res.LastInsertId: %w", err)
		}

		order.ID = int(id)

		return r.storeItems(ctx, tx, order, clearCart)
	})
}

func (r *Repo) storeItems(ctx context.Context, tx *sql.Tx, order *entity.Order, clearCart bool) error {
	for _, item := range order.Items {
		_, err := tx.ExecContext(ctx, `INSERT INTO order_item(order_id, product_id, quantity, unit_price) VALUES(?, ?, ?, ?)`,
			order.ID, item.ProductID, item.Quantity, item.UnitPrice)
		if err != nil {
			return fmt.Errorf("OrderRepo - storeItems - insert item: %w", err)
		}

		res, err := tx.ExecContext(ctx, `UPDATE product SET stock = stock - ? WHERE id = ? AND stock >= ?`,
			item.Quantity, item.ProductID, item.Quantity)
		if err != nil {
			return fmt.Errorf("OrderRepo - storeItems - decrease stock: %w", err)
		}

		n, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("OrderRepo - storeItems - res.RowsAffected: %w", err)
		}

		if n == 0 {
			return entity.ErrNotEnoughStock
		}
	}

	if clearCart {
		if _, err := tx.ExecContext(ctx, `DELETE FROM cart_item WHERE user_id = ?`, order.UserID); err != nil {
			return fmt.Errorf("OrderRepo - storeItems - clear cart: %w", err)
		}
	}

	return nil
}

func (r *Repo) UpdateStatus(ctx context.Context, id int, status string, restock bool) error {
	return r.InTx(ctx, func(tx *sql.Tx) error {
		if restock {
			_, err := tx.ExecContext(ctx, `UPDATE product SET stock = stock +
				(SELECT quantity FROM order_item WHERE order_id = ?1 AND product_id = product.id)
				WHERE id IN (SELECT product_id FROM order_item WHERE order_id = ?1)`, id)
			if err != nil {
				return fmt.Errorf("OrderRepo - UpdateStatus - restock: %w", err)
			}
		}

		_, err := tx.ExecContext(ctx, `UPDATE orders SET status_id = (SELECT id FROM order_status WHERE name = ?) WHERE id = ?`,
			status, id)
		if err != nil {
			return fmt.Errorf("OrderRepo - UpdateStatus - tx.ExecContext: %w", err)
		}

		return nil
	})
}
