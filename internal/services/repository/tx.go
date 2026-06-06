package repository

import (
	"github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewTxManager(pool *pgxpool.Pool) trm.Manager {
	return manager.Must(pgxv5.NewDefaultFactory(pool))
}
