package menu

// Dish represents a single item on the Addis Eats menu.
type Dish struct {
	Name        string
	PriceSantim int
	IsFasting   bool
}

// Menu returns the eight seeded Addis Eats dishes with prices in santim.
func Menu() []Dish {
	return []Dish{
		{Name: "Doro Wat", PriceSantim: 18500, IsFasting: false},
		{Name: "Shiro", PriceSantim: 12000, IsFasting: true},
		{Name: "Tibs", PriceSantim: 24000, IsFasting: false},
		{Name: "Injera basket", PriceSantim: 4500, IsFasting: true},
		{Name: "Misir Wat", PriceSantim: 13500, IsFasting: true},
		{Name: "Kitfo", PriceSantim: 28000, IsFasting: false},
		{Name: "Beyaynetu", PriceSantim: 16000, IsFasting: true},
		{Name: "Firfir", PriceSantim: 14000, IsFasting: false},
	}
}
