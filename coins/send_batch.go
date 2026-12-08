package coins

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func (bh *BatchHandler) SendBatch(w http.ResponseWriter, req *http.Request) {
	if req == nil {
		return
	}

	var batch = Batch{}
	if err := json.NewDecoder(req.Body).Decode(&batch); err != nil {
		bh.logger.Error("Error decoding JSON", "error", err)
		return
	}
	bh.logger.Debug("SendBatch", "body", batch)

	var existingBatch []int
	if err := bh.db.Select(&existingBatch, "SELECT Count(*) FROM batches_history WHERE idempotency_key=$1", batch.IdempotencyKey); err != nil {
		bh.logger.Error("Error executing SELECT", "error", err)
		return
	}

	if existingBatch[0] != 0 {
		w.WriteHeader(http.StatusConflict)
		io.WriteString(w, "Batch already exists")
		return
	}

	_, err := bh.db.Exec(
		"INSERT INTO batches_history (coins_amount, user_id, updated_at, idempotency_key) VALUES ($1, $2, $3, $4)",
		batch.CoinsAmount, batch.UserId, time.Now(), batch.IdempotencyKey,
	)
	if err != nil {
		bh.logger.Error("Error executing INSERT", "error", err)
		return
	}

	// TODO: find latest updated time, count how many seconds passed and multiply it by each item and each CPS

	_, err = bh.db.Exec(
		"UPDATE users SET wallet = wallet + $1 WHERE id = $2",
		batch.CoinsAmount, batch.UserId)
	if err != nil {
		bh.logger.Error("Error executing UPDATE", "error", err)
		return
	}
	bh.logger.Info("User's wallet updated")
}
