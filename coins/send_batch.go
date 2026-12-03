package coins

import (
	"encoding/json"
	"fmt"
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
		fmt.Println(err)
		return
	}
	fmt.Println(batch)

	var existingBatch []int
	if err := bh.db.Select(&existingBatch, "SELECT Count(*) FROM batches_history WHERE idempotency_key=$1", batch.IdempotencyKey); err != nil {
		fmt.Println("error on SELECT", err)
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
		fmt.Println("error on INSERT: ", err)
		return
	}

	// TODO: find latest updated time, count how many seconds passed and multiply it by each item and each CPS

	// TODO: update wallet with specific user
}
