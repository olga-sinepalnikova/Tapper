package shop

type item struct {
	ID             int
	Name           string
	Cost           int
	CoinsPerSecond int
	InStock        int
}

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
