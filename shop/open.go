package shop

import (
	"io"
	"net/http"
	"strconv"
)

func (sh *Handler) Open(w http.ResponseWriter, req *http.Request) {
	var stock = make([]Shop, 0)

	err := sh.db.Select(&stock, "SELECT item_id, stock, discount, name, cost, coins_per_second from shop join public.items i on i.id = shop.item_id")
	if err != nil {
		sh.logger.Error("Error executing Select", "err", err)
		return
	}
	sh.logger.Debug("Received stock", "stock", stock)

	if len(stock) == 0 {
		io.WriteString(w, "Shop is empty or nothing found. Come back later\n")
		return
	}

	io.WriteString(w, "name;\tstock;\tcost\n")
	for _, stockItem := range stock {
		io.WriteString(w, stockItem.Name+";\t"+
			strconv.Itoa(stockItem.Stock)+";\t"+
			strconv.Itoa(stockItem.Cost*(100-stockItem.Discount)/100)+"\n")
	}
}
