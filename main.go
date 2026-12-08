package main

import (
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"sync"
	"tapper/coins"
	"tapper/shop"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var mx = sync.Mutex{}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	// dsn is stored in a privates.go which won't be pushed in repo
	// somewhat like vault for now
	db := sqlx.MustConnect("postgres", dsn)
	batchHandler := coins.NewBatchHandler(db, logger)
	shopHandler := shop.NewHandler(db, logger)

	logger.Info("Connection to DB is successful")

	helloHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "Hello, world!\n")
	}

	http.HandleFunc("/", helloHandler)

	http.HandleFunc("POST /batch/send", batchHandler.SendBatch)
	http.HandleFunc("/coin/add", AddCoin)
	http.HandleFunc("/coin/get", GetCoins)

	http.HandleFunc("/shop/open", shopHandler.Open)
	http.HandleFunc("/shop/buy/{item_id}", shopHandler.BuyItem)

	logger.Info("Site runs on http://127.0.0.1:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func AddCoin(w http.ResponseWriter, req *http.Request) {
	//coins++
	io.WriteString(w, "Coin accepted\n")
}

func GetCoins(w http.ResponseWriter, req *http.Request) {
	io.WriteString(w, "Coins in stash:"+strconv.Itoa(0)+"\n")
}
