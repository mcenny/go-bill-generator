package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')
	input = strings.TrimSpace(input)
	return input, err
}

func createBill() bill {
	reader := bufio.NewReader(os.Stdin)
	name, _ := getInput("Create a new bill name: ", reader)
	b := newBill(name)
	fmt.Println("Created the bill - ", b.name)
	return b
}

func promptOptions(b bill) {
	reader := bufio.NewReader(os.Stdin)
	opt, _ := getInput("Choose an option: \n a - add item \n s - save bill \n t - add tip \n: ", reader)

	switch opt {
	case "a":
		name, _ := getInput("Enter the name of item: ", reader)
		price, _ := getInput("Enter the price of item: ", reader)
		fPrice, err := strconv.ParseFloat(price, 64)
		if err != nil {
			fmt.Println("Price must be a number ...")
			promptOptions(b)
		} else {
			b.addItem(name, fPrice)
			fmt.Printf("%v has been added to the list of items \n\n", name)
			promptOptions(b)
		}
	case "t":
		tip, _ := getInput("Enter the tip amount: ", reader)
		fTip, err := strconv.ParseFloat(tip, 64)
		if err != nil {
			fmt.Println("Tip amount must be a number")
			promptOptions(b)
		} else {
			b.updateTip(fTip)
			fmt.Printf("%v has been added to your bill \n\n", fTip)
			promptOptions(b)
		}
	case "s":
		b.save()
	default:
		fmt.Println("That is not a valid option")
		promptOptions(b)
	}

}

func main() {
	myBill := createBill()
	promptOptions(myBill)
}
