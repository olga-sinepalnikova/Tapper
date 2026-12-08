package coins

import (
	"log/slog"
	"uuid"

	"github.com/jmoiron/sqlx"
)

type Batch struct {
	CoinsAmount    int       `json:"coins_amount"`
	UserId         int       `db:"user_id" json:"user_id"`
	IdempotencyKey uuid.UUID `json:"idempotency_key"`
}

type BatchHandler struct {
	db     *sqlx.DB
	logger *slog.Logger
}

func NewBatchHandler(db *sqlx.DB, l *slog.Logger) *BatchHandler {
	return &BatchHandler{
		db:     db,
		logger: l,
	}
}
