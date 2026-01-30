package orders

import (
	"database/sql"
	"errors"
	"log"
)

var ErrNotFound = errors.New("order not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) UpdateStatus(id int64, newStatus Status) (Order, error) {
	res, err := r.db.Exec(`
		UPDATE orders
		SET status = ?
		WHERE id = ?
	`, newStatus, id)

	if err != nil {
		return Order{}, err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return Order{}, err
	}
	if affected == 0 {
		return Order{}, ErrNotFound
	}

	var o Order
	var status string
	err = r.db.QueryRow(`
		SELECT id, title, description, status, created_at, updated_at
		FROM orders
		WHERE id = ?
	`, id).Scan(&o.ID, &o.Title, &o.Description, &status, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, ErrNotFound
		}
		return Order{}, err
	}

	o.Status = Status(status)
	return o, nil

}

func (r *Repository) GetByID(id int64) (Order, error) {
	var o Order
	var status string

	err := r.db.QueryRow(`
		SELECT id, title, description, status, created_at, updated_at
		FROM orders
		WHERE id = ?
	`, id).Scan(&o.ID, &o.Title, &o.Description, &status, &o.CreatedAt, &o.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Order{}, ErrNotFound
		}
		return Order{}, err
	}

	o.Status = Status(status)
	return o, nil
}

func (r *Repository) Delete(id int64) error {
	res, err := r.db.Exec(`
		DELETE FROM orders
		WHERE id = ?
	`, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

/*func (r *Repository) GetOne(id int64) (Order, error) {
	var o Order

	row, err := r.db.Query(`
		SELECT id, title, description, status, created_at, modified_at
		FROM orders
		WHERE id = ?
	`, id)

	if err != nil {
		log.Println("select error:", err)
		return Order{}, err
	}
	defer row.Close()

	row.Scan(&o.Title, &o.Description, &o.Status, &o.CreatedAt, &o.UpdatedAt)

	return o, nil
}*/

func (r *Repository) List(limit, offset int) ([]Order, error) {
	if limit <= 0 {
		limit = 3
	}
	if offset < 0 {
		offset = 0
	}

	// get list order from database
	rows, err := r.db.Query(`
		SELECT id, title, description, status, created_at, updated_at
		FROM orders
		ORDER BY id
		LIMIT ? OFFSET ?
	`, limit, offset)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Order

	for rows.Next() {
		var o Order
		var status string

		if err := rows.Scan(&o.ID, &o.Title, &o.Description, &status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			log.Println("scan failed:", err)
			return nil, err
		}

		o.Status = Status(status)
		out = append(out, o)
	}
	return out, nil
}

func (r *Repository) Create(title, description string) (Order, error) {

	res, err := r.db.Exec(`
		INSERT INTO orders (title, description, status)
		VALUES (?, ?, ?)
	`, title, description, StatusPending)

	if err != nil {
		log.Println("insert error:", err)
		return Order{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		log.Println("fetch last inserId error:", err)
		return Order{}, nil
	}

	// select the data after insert
	var o Order
	var status string

	err = r.db.QueryRow(`
		SELECT id, title, description, status, created_at, updated_at
		FROM orders
		WHERE id = ?
	`, id).Scan(&o.ID, &o.Title, &o.Description, &status, &o.CreatedAt, &o.UpdatedAt)

	if err != nil {
		log.Println("fetch created order error:", err)
		return Order{}, err
	}

	return o, nil
}
