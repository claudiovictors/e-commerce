package repositories

import "github.com/jackc/pgx/v5"

// pgxRow is satisfied by both pgx.Row and pgx.Rows.
type pgxRow interface {
	Scan(dest ...any) error
}

var _ pgxRow = pgx.Row(nil)
var _ pgxRow = pgx.Rows(nil)
