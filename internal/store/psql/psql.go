package psql

import (
	_ "github.com/lib/pq"
	"github.com/sidereusnuntius/beco/internal/db"
)

type PostgresDB struct {
	db *db.DB
}
