# Go Bill Generator

This is a simple command-line Go project that lets a user create a bill, add items, add a tip, format the final bill, and save it as a text file inside the `bills/` folder.

The project is split across two Go files:

- `main.go`: Handles user input, menu prompts, and the application flow.
- `bill.go`: Defines the `bill` data structure and the methods used to update, format, and save a bill.

## Project Flow

1. The program starts in `main()`.
2. `createBill()` asks the user for a bill name.
3. `newBill()` creates a new `bill` value with an empty item list and a zero tip.
4. `promptOptions()` displays a menu where the user can:
   - Add an item.
   - Add a tip.
   - Save the bill.
5. When the user saves, `save()` calls `format()` and writes the formatted bill to a `.txt` file in `bills/`.

## How To Run

Run the project with both Go files:

```bash
go run main.go bill.go
```

Example interaction:

```text
Create a new bill name: mcenny's bill
Created the bill -  mcenny's bill
Choose an option:
 a - add item
 s - save bill
 t - add tip
:
```

## Data Structure

### `type bill struct`

```go
type bill struct {
	name  string
	items map[string]float64
	tip   float64
}
```

The `bill` struct stores all information needed for one bill.

- `name`: The bill name. This is also used as the output filename.
- `items`: A map where each key is an item name and each value is the item price.
- `tip`: The tip amount added to the final total.

Example:

```go
b := bill{
	name: "Lunch",
	items: map[string]float64{
		"Burger": 5.50,
		"Drink":  1.25,
	},
	tip: 1.00,
}
```

## Functions In `main.go`

### `getInput(prompt string, r *bufio.Reader) (string, error)`

`getInput` is a helper function for reading text from the terminal.

It does three things:

1. Prints a prompt to the screen.
2. Reads user input until the user presses Enter.
3. Removes extra spaces and the newline from the input.

```go
func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')
	input = strings.TrimSpace(input)
	return input, err
}
```

Parameters:

- `prompt`: The message shown to the user.
- `r`: A `bufio.Reader` used to read from standard input.

Returns:

- `string`: The cleaned user input.
- `error`: Any error returned by `ReadString`.

Current behavior:

- The function returns an error, but most callers ignore it using `_`.
- `strings.TrimSpace` removes the newline and any extra whitespace around the input.

Example:

```go
reader := bufio.NewReader(os.Stdin)
name, err := getInput("Enter your name: ", reader)
```

### `createBill() bill`

`createBill` creates a new bill from user input.

```go
func createBill() bill {
	reader := bufio.NewReader(os.Stdin)
	name, _ := getInput("Create a new bill name: ", reader)
	b := newBill(name)
	fmt.Println("Created the bill - ", b.name)
	return b
}
```

What it does:

1. Creates a new terminal reader.
2. Asks the user for a bill name.
3. Passes that name to `newBill`.
4. Prints a confirmation message.
5. Returns the new `bill`.

Important detail:

- The returned bill is passed into `promptOptions`, where the user can add items, add tips, and save it.

### `promptOptions(b bill)`

`promptOptions` controls the main menu of the application.

```go
func promptOptions(b bill) {
	reader := bufio.NewReader(os.Stdin)
	opt, _ := getInput("Choose an option: \n a - add item \n s - save bill \n t - add tip \n: ", reader)

	switch opt {
	case "a":
		// add item
	case "t":
		// add tip
	case "s":
		// save bill
	default:
		// invalid option
	}
}
```

Supported options:

- `a`: Add an item to the bill.
- `t`: Add a tip to the bill.
- `s`: Save the bill to a file.

When the user chooses `a`:

1. The program asks for the item name.
2. The program asks for the item price.
3. The price string is converted into a `float64` using `strconv.ParseFloat`.
4. If the price is valid, `addItem` is called.
5. The menu is shown again.

When the user chooses `t`:

1. The program asks for a tip amount.
2. The tip string is converted into a `float64`.
3. If the tip is valid, `updateTip` is called.
4. The menu is shown again.

When the user chooses `s`:

1. `save()` is called.
2. The formatted bill is written to a file.

Current behavior:

- The menu is repeated by calling `promptOptions(b)` again.
- Invalid numbers are rejected with an error message.
- Invalid menu options are rejected with an error message.
- The function uses recursion to keep showing the menu. For a small learning project this is fine, but a `for` loop would be safer in a larger program.

### `main()`

`main` is the entry point of the program.

```go
func main() {
	myBill := createBill()
	promptOptions(myBill)
}
```

What it does:

1. Creates a bill by calling `createBill`.
2. Starts the menu by calling `promptOptions`.

This keeps the top-level program easy to read because the detailed logic is handled by helper functions.

## Functions And Methods In `bill.go`

### `newBill(name string) bill`

`newBill` creates and returns a new bill.

```go
func newBill(name string) bill {
	b := bill{
		name:  name,
		items: map[string]float64{},
		tip:   0,
	}

	return b
}
```

Parameters:

- `name`: The name of the bill.

Returns:

- A `bill` value with:
  - The provided name.
  - An empty item map.
  - A tip value of `0`.

Why this function is useful:

- It keeps bill creation in one place.
- It ensures every new bill starts with a valid empty `items` map.
- Without initializing the map, adding items later would cause a runtime panic.

Example:

```go
b := newBill("Dinner")
```

### `(b bill) format() string`

`format` turns a bill into a nicely formatted string.

```go
func (b bill) format() string {
	fs := "=========================\n"
	fs += "     Bill breakdown:      \n"
	fs += "-------------------------\n"
	var total float64 = 0

	for k, v := range b.items {
		fs += fmt.Sprintf("%-14v ...$%5.2f \n", k+":", v)
		total += v
	}

	fs += fmt.Sprintf("%-14v ...$%5.2f \n", "tip:", b.tip)
	fs += "-------------------------\n"
	fs += fmt.Sprintf("%-14v ...$%5.2f", "total:", total+b.tip)

	return fs
}
```

What it does:

1. Creates a heading for the bill.
2. Loops through every item in `b.items`.
3. Adds each item name and price to the formatted string.
4. Adds each item price to the running total.
5. Adds the tip line.
6. Adds the final total.
7. Returns the complete string.

Receiver:

- `b bill` is a value receiver because `format` only reads the bill. It does not modify it.

Important detail:

- Go maps do not preserve insertion order. Because `items` is a map, the printed item order may change between runs.

Example output:

```text
=========================
     Bill breakdown:
-------------------------
Burger:        ...$ 5.50
Drink:         ...$ 1.25
tip:           ...$ 1.00
-------------------------
total:         ...$ 7.75
```

### `(b *bill) updateTip(tip float64)`

`updateTip` adds a tip amount to the bill.

```go
func (b *bill) updateTip(tip float64) {
	b.tip += tip
}
```

Parameters:

- `tip`: The tip amount to add.

Receiver:

- `b *bill` is a pointer receiver because the method changes the bill.

Current behavior:

- The method adds the new tip to the existing tip.
- If it is called multiple times, the tips accumulate.

Example:

```go
b.updateTip(2.00)
b.updateTip(1.50)
// b.tip is now 3.50
```

### `(b *bill) addItem(name string, price float64)`

`addItem` adds an item and its price to the bill.

```go
func (b *bill) addItem(name string, price float64) {
	b.items[name] = price
}
```

Parameters:

- `name`: The name of the item.
- `price`: The price of the item.

Receiver:

- `b *bill` is a pointer receiver because the method modifies the bill's `items` map.

Current behavior:

- If an item name does not already exist, it is added.
- If an item name already exists, its price is replaced with the new price.

Example:

```go
b.addItem("Pizza", 8.99)
b.addItem("Water", 1.00)
```

### `(b bill) save()`

`save` writes the formatted bill to a text file.

```go
func (b bill) save() {
	data := []byte(b.format())
	err := os.WriteFile("bills/"+b.name+".txt", data, 0644)
	if err != nil {
		panic(err)
	}
	fmt.Println("The bill saved to file")
}
```

What it does:

1. Calls `b.format()` to generate the bill text.
2. Converts the string into bytes.
3. Writes the bytes to `bills/<bill-name>.txt`.
4. Prints a success message if the file is saved.
5. Panics if the file cannot be written.

Receiver:

- `b bill` is a value receiver because `save` does not modify the bill.

Important details:

- The `bills/` folder must exist before saving.
- The filename comes directly from the bill name.
- File permissions are set to `0644`, meaning the owner can read and write, while others can read.

Example:

```go
b := newBill("Lunch")
b.addItem("Rice", 3.00)
b.updateTip(1.00)
b.save()
```

This creates:

```text
bills/Lunch.txt
```

## Notes For Future Improvements

- Handle errors returned by `getInput` instead of ignoring them.
- Replace the recursive menu in `promptOptions` with a loop.
- Create the `bills/` folder automatically if it does not exist.
- Sort item names before formatting so saved bills have a consistent order.
- Validate that prices and tips are not negative.
- Let users quit without saving.
- Consider replacing duplicate item names by asking the user whether to overwrite or add another line item.
