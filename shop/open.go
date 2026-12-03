package shop

import (
	"io"
	"net/http"
	"strconv"
)

func Open(w http.ResponseWriter, req *http.Request) {
	var stock string

	for _, v := range shopStock {
		stock = stock + v.Name + " in stock: " + strconv.Itoa(v.InStock) + "\n" +
			"you have:" + strconv.Itoa(usersStash[v.ID]) + "\n"
	}

	io.WriteString(w, stock)
}
