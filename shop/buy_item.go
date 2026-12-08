package shop

import (
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strconv"
)

func (sh *Handler) BuyItem(w http.ResponseWriter, req *http.Request) {
	//TODO: change to real users
	userID := 1

	itemID, err := strconv.Atoi(req.PathValue("item_id"))
	if err != nil {
		sh.logger.Error("Item Id must be an integer", "error", err.Error())
	}

	ctx := req.Context()
	tx, err := sh.db.BeginTxx(ctx, nil)
	if err != nil {
		sh.fail(w, "begin tx", err)
		return
	}
	defer tx.Rollback()

	var price int
	err = tx.GetContext(ctx, &price, `
		UPDATE shop SET stock = stock - 1
		FROM items
		WHERE shop.item_id = $1 AND shop.stock > 0 AND items.id = shop.item_id
		RETURNING items.cost * (100 - shop.discount) / 100`, itemID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "item not found or out of stock", http.StatusNotFound)
		return
	}
	if err != nil {
		sh.fail(w, "take from stock", err)
		return
	}

	res, err := tx.ExecContext(ctx,
		"UPDATE users SET wallet = wallet - $1 WHERE id = $2 AND wallet >= $1", price, userID)
	if err != nil {
		sh.fail(w, "charge user", err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		http.Error(w, "not enough money", http.StatusPaymentRequired)
		return
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_items (user_id, item_id, quantity) VALUES ($1, $2, 1)
		ON CONFLICT (user_id, item_id)
		DO UPDATE SET quantity = user_items.quantity + 1`, userID, itemID)
	if err != nil {
		sh.fail(w, "give item", err)
		return
	}

	if err := tx.Commit(); err != nil {
		sh.fail(w, "commit", err)
		return
	}

	sh.logger.Info("item bought", "user_id", userID, "item_id", itemID, "price", price)
	w.WriteHeader(http.StatusOK)
	io.WriteString(w, "bought\n")
}
