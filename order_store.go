package shop

import "database/sql"

func CreateOrdersTable(db *sql.DB) error {
	query := `
        CREATE TABLE IF NOT EXISTS orders (
            id TEXT PRIMARY KEY,
            amount INTEGER NOT NULL CHECK (amount > 0)
        )
    `

	_, err := db.Exec(query)
	return err
}

func SaveOrder(db *sql.DB, id string, amount int) error {
	query := `
        INSERT INTO orders (id, amount)
        VALUES (?, ?)
    `

	_, err := db.Exec(query, id, amount)
	return err
}

func SaveOrderAsync(
	db *sql.DB,
	id string,
	amount int,
) <-chan error {
	result := make(chan error, 1)

	go func() {
		result <- SaveOrder(db, id, amount)
	}()

	return result
}
