package shop

import (
	"io"
	"net/http"
	"strconv"
	"sync"
)

var mx = sync.Mutex{}
var wallet int

func BuyItem(w http.ResponseWriter, req *http.Request) {
	itemId, err := strconv.Atoi(req.PathValue("item_id"))
	if err != nil {
		io.WriteString(w, "Item Id must be an integer + \n"+err.Error())
	}

	if itemInShop, found := shopStock[itemId]; found {
		if itemInShop.InStock <= 0 {
			io.WriteString(w, "Nothing to buy, stock empty\n")
			return
		}

		if wallet < itemInShop.Cost {
			io.WriteString(w, "Can't afford. Come back when you have more... monney\n")
			return
		}

		mx.Lock()
		defer mx.Unlock()

		usersStash[itemInShop.ID]++
		wallet -= itemInShop.Cost
		itemInShop.InStock--
		shopStock[itemId] = itemInShop

		io.WriteString(w, "Successfully added `"+itemInShop.Name+"` to stash\n")
		io.WriteString(w, "In user stash is: "+strconv.Itoa(usersStash[itemInShop.ID])+"\nMoney left:"+strconv.Itoa(wallet))
	} else {
		io.WriteString(w, "Item Id not found\n")
	}
}
