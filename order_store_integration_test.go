//go:build integration

package shop

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func openTestDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "orders.db")

	db, err := openTestDB(dbPath)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	if err := CreateOrdersTable(db); err != nil {
		t.Fatalf("failed to create orders table: %v", err)
	}

	return db
}

func TestDuplicateOrderIsRejected(t *testing.T) {
	db := newTestDB(t)

	err := SaveOrder(db, "order-17", 1200)
	if err != nil {
		t.Fatalf("first insert failed: %v", err)
	}

	err = SaveOrder(db, "order-17", 1200)

	if err == nil {
		t.Fatal("expected duplicate order to be rejected")
	}
}

func TestOrderAmountMustBePositive(t *testing.T) {
	tests := []struct {
		name   string
		amount int
	}{
		{"zero amount", 0},
		{"negative amount", -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)

			err := SaveOrder(db, "order-18", tt.amount)

			if err == nil {
				t.Fatalf(
					"expected database to reject amount %d",
					tt.amount,
				)
			}

			var count int

			err = db.QueryRow(
				"SELECT COUNT(*) FROM orders",
			).Scan(&count)

			if err != nil {
				t.Fatalf("failed to count orders: %v", err)
			}

			if count != 0 {
				t.Fatalf("expected 0 orders, got %d", count)
			}
		})
	}
}

func TestUnavailableDatabaseReturnsError(t *testing.T) {
	invalidPath := filepath.Join(
		t.TempDir(),
		"missing",
		"orders.db",
	)

	db, err := openTestDB(invalidPath)

	if err == nil {
		if db != nil {
			db.Close()
		}

		t.Fatal("expected database connection to fail")
	}

	t.Logf("Database connection failed as expected: %v", err)
}

func TestCountsOnlyItsOwnOrders(t *testing.T) {
	dbPath := filepath.Join(
		".testdata",
		"stage4-orders.db",
	)

	// Create the directory if it doesn't exist.
	if err := os.MkdirAll(filepath.Dir(dbPath), 0700); err != nil {
		t.Fatalf("failed to create test directory: %v", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}

	if err := CreateOrdersTable(db); err != nil {
		t.Fatal(err)
	}

	// Simulate a record left by another test.
	_, err = db.Exec(`
        INSERT OR IGNORE INTO orders (id, amount)
        VALUES ('pre-existing-order', 700)
    `)
	if err != nil {
		t.Fatal(err)
	}

	// Remove only records belonging to previous runs
	// of this particular test.
	_, err = db.Exec(
		"DELETE FROM orders WHERE id LIKE ?",
		"stage4-%",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Insert records belonging to this test.
	for _, id := range []string{
		"stage4-order-1",
		"stage4-order-2",
	} {
		if err := SaveOrder(db, id, 1200); err != nil {
			t.Fatal(err)
		}
	}

	// Count only this test's records.
	var ownCount int

	err = db.QueryRow(`
        SELECT COUNT(*)
        FROM orders
        WHERE id LIKE ?
    `, "stage4-%").Scan(&ownCount)

	if err != nil {
		t.Fatal(err)
	}

	if ownCount != 2 {
		t.Fatalf("expected 2 test orders, got %d", ownCount)
	}

	// Also inspect the entire shared table.
	var totalCount int

	err = db.QueryRow(
		"SELECT COUNT(*) FROM orders",
	).Scan(&totalCount)

	if err != nil {
		t.Fatal(err)
	}

	t.Logf(
		"Total database records: %d; this test's records: %d",
		totalCount,
		ownCount,
	)
}

func TestAsyncOrderEventuallyAppears(t *testing.T) {
	db := newTestDB(t)

	const orderID = "async-order-20"

	result := SaveOrderAsync(db, orderID, 1200)

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()

	resultReceived := false

	for {
		var count int

		err := db.QueryRow(
			"SELECT COUNT(*) FROM orders WHERE id = ?",
			orderID,
		).Scan(&count)

		if err != nil {
			t.Fatalf("database query failed: %v", err)
		}

		if count == 1 {
			break
		}

		select {
		case err := <-result:
			resultReceived = true

			if err != nil {
				t.Fatalf("asynchronous save failed: %v", err)
			}

		case <-ticker.C:
			// Check the database again.

		case <-timeout.C:
			t.Fatal("timed out waiting for the order to appear")
		}
	}

	if !resultReceived {
		select {
		case err := <-result:
			if err != nil {
				t.Fatalf("asynchronous save failed: %v", err)
			}

		case <-time.After(time.Second):
			t.Fatal("async operation did not report completion")
		}
	}
}
