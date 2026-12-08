package shop

import (
	"log/slog"
	"net/http"

	"github.com/jmoiron/sqlx"
)

type Shop struct {
	ItemId         int    `db:"item_id,id"`
	Name           string `db:"name"`
	Cost           int    `db:"cost"`
	CoinsPerSecond int    `db:"coins_per_second"`
	Stock          int    `db:"stock"`
	Discount       int    `db:"discount"`
}

type Handler struct {
	db     *sqlx.DB
	logger *slog.Logger
}

func NewHandler(db *sqlx.DB, l *slog.Logger) *Handler {
	return &Handler{
		db:     db,
		logger: l,
	}
}

func (sh *Handler) fail(w http.ResponseWriter, msg string, err error) {
	sh.logger.Error(msg, "error", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}
