package DatabaseHandler

type Order struct {
	foodType  int
	tableNum  int
	orderTime int
}

type Database struct {
	latestOrder Order
	err         error
}

func SaveOrder(d Database, o Order) string {
	return "success"
}
