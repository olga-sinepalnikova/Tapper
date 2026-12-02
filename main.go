package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
	"uuid"
)

var coins, stash int

type batch struct {
	CoinsAmount    int
	UserId         int
	LastUpdatedAt  time.Time
	IdempotencyKey uuid.UUID
}

type item struct {
	ID             int
	Name           string
	Cost           int
	CoinsPerSecond int
	InStock        int
}

var pseudoDB = make(map[uuid.UUID]batch)
var mx = sync.Mutex{}
var usersStash = make(map[int]int)
var shopStock = map[int]item{
	1: {Name: "Temp Item 1",
		CoinsPerSecond: 10,
		Cost:           2,
		ID:             1,
		InStock:        2,
	},
	2: {Name: "Temp Item 2",
		CoinsPerSecond: 10,
		Cost:           2,
		ID:             2,
		InStock:        2,
	},
}

func main() {
	helloHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "Hello, world!\n")
	}

	http.HandleFunc("/hello", helloHandler)

	http.HandleFunc("/batch/send", SendBatch)
	http.HandleFunc("/coin/add", AddCoin)
	http.HandleFunc("/coin/get", GetCoins)

	http.HandleFunc("/shop/open", OpenShop)
	http.HandleFunc("/shop/buy/{item_id}", ShopBuyItem)

	fmt.Println("Site runs on 127.0.0.1:8000")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func AddCoin(w http.ResponseWriter, req *http.Request) {
	coins++
	io.WriteString(w, "Coin accepted\n")
}

func GetCoins(w http.ResponseWriter, req *http.Request) {
	io.WriteString(w, "Coins in stash:"+strconv.Itoa(stash)+"\n")
}

func SendBatch(w http.ResponseWriter, req *http.Request) {
	mx.Lock()
	defer mx.Unlock()

	var b = batch{
		CoinsAmount:    coins,
		UserId:         1,
		LastUpdatedAt:  time.Now(),
		IdempotencyKey: uuid.New(),
	}

	if _, found := pseudoDB[b.IdempotencyKey]; !found {
		pseudoDB[b.IdempotencyKey] = b
		stash += b.CoinsAmount
		coins = 0
		io.WriteString(w, "Successfully added to pseudoDB\n")
	} else {
		io.WriteString(w, "Duplicated value, nothing added\n")
	}
}

func OpenShop(w http.ResponseWriter, req *http.Request) {
	var stock string

	for _, v := range shopStock {
		stock = stock + v.Name + " in stock: " + strconv.Itoa(v.InStock) + "\n" + "you have:" + strconv.Itoa(usersStash[v.ID]) + "\n"
	}

	io.WriteString(w, stock)
}

func ShopBuyItem(w http.ResponseWriter, req *http.Request) {
	itemId, err := strconv.Atoi(req.PathValue("item_id"))
	if err != nil {
		io.WriteString(w, "Item Id must be an integer + \n"+err.Error())
	}

	if itemInShop, found := shopStock[itemId]; found {
		if itemInShop.InStock <= 0 {
			io.WriteString(w, "Nothing to buy, stock empty\n")
			return
		}

		if stash < itemInShop.Cost {
			io.WriteString(w, "Can't afford. Come back when you have more... monney\n")
			return
		}

		usersStash[itemInShop.ID]++
		fmt.Println(usersStash)
		stash -= itemInShop.Cost
		itemInShop.InStock--
		shopStock[itemId] = itemInShop

		io.WriteString(w, "Successfully added `"+itemInShop.Name+"` to stash\n")
		io.WriteString(w, "In user stash is: "+strconv.Itoa(usersStash[itemInShop.ID])+"\nMoney left:"+strconv.Itoa(stash))
	} else {
		io.WriteString(w, "Item Id not found\n")
	}
}
