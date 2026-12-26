package DatabaseHandler

type Order struct {
	int
}

type Database struct {
	Orders []Order
}

func SaveOrder(d Database, o Order) string {
	return "success"
}
