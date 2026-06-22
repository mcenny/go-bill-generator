package main

import (
	"fmt"
	"os"
)

type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

// make new bills
func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{},
		tip:   0,
	}

	return b
}

// format bill
func (b bill) format() string {
	fs := "=========================\n"
	fs += "     Bill breakdown:      \n"
	fs += "-------------------------\n"
	var total float64 = 0

	// list items
	for k, v := range b.items {
		fs += fmt.Sprintf("%-14v ...$%5.2f \n", k+":", v)
		total += v
	}

	// add tip
	fs += fmt.Sprintf("%-14v ...$%5.2f \n", "tip:", b.tip)

	// total
	fs += "-------------------------\n"
	fs += fmt.Sprintf("%-14v ...$%5.2f", "total:", total+b.tip)

	return fs
}

// update tip
func (b *bill) updateTip(tip float64) {
	b.tip += tip
}

// add item to the bill
func (b *bill) addItem(name string, price float64) {
	// exits := b.items[name]
	// if !exits {
	b.items[name] = price
	// }

}

// save bill to file
func (b bill) save() {
	data := []byte(b.format())
	err := os.WriteFile("bills/"+b.name+".txt", data, 0644)
	if err != nil {
		panic(err)
	}
	fmt.Println("The bill saved to file")
}
