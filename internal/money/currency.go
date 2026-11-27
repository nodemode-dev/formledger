package money

const DefaultCurrency = "USD"

type Currency struct {
	Code   string
	Digits int
	Name   string
}

var currencies = map[string]Currency{
	"USD": {"USD", 2, "US Dollar"},
	"EUR": {"EUR", 2, "Euro"},
	"GBP": {"GBP", 2, "Pound Sterling"},
	"JPY": {"JPY", 0, "Yen"},
}

func Exponent(code string) (int, bool) {
	c, ok := currencies[code]
	return c.Digits, ok
}
