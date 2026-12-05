package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Item stores the name and current quantity of one inventory item.
type Item struct {
	Name     string
	Quantity int
}

func main() {
	// Scanner reads user input one line at a time.
	input := bufio.NewScanner(os.Stdin)

	// The map uses a lowercase item name as its key.
	inventory := map[string]Item{
		"notebook": {Name: "Notebook", Quantity: 10},
		"pen":      {Name: "Pen", Quantity: 20},
	}

	// The menu repeats so the user can perform several inventory actions.
	for {
		fmt.Println("\nInventory Manager")
		fmt.Println("1. List items")
		fmt.Println("2. Restock item")
		fmt.Println("3. Sell item")
		fmt.Println("4. Quit")

		choice, ok := readLine(input, "Choose an option: ")
		if !ok {
			return
		}

		switch choice {
		case "1":
			listItems(inventory)
		case "2":
			changeStock(input, inventory, true)
		case "3":
			changeStock(input, inventory, false)
		case "4":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Choose 1, 2, 3, or 4.")
		}
	}
}

// readLine displays a prompt and reads one complete line from the terminal.
func readLine(input *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !input.Scan() {
		return "", false
	}
	return strings.TrimSpace(input.Text()), true
}

// listItems displays each map entry and its quantity.
func listItems(inventory map[string]Item) {
	if len(inventory) == 0 {
		fmt.Println("The inventory is empty.")
		return
	}

	// Range visits each key and value; map order is not guaranteed.
	for _, item := range inventory {
		fmt.Printf("%s: %d\n", item.Name, item.Quantity)
	}
}

// changeStock adds or removes a quantity from one item.
func changeStock(input *bufio.Scanner, inventory map[string]Item, restock bool) {
	name, ok := readLine(input, "Item name: ")
	if !ok || name == "" {
		fmt.Println("An item name is required.")
		return
	}

	// Lowercase keys make lookups such as "Pen" and "pen" match.
	key := strings.ToLower(name)

	quantityText, ok := readLine(input, "Quantity: ")
	if !ok {
		return
	}
	quantity, err := strconv.Atoi(quantityText)
	if err != nil || quantity <= 0 {
		fmt.Println("Enter a positive whole number.")
		return
	}

	item, exists := inventory[key]
	if !exists {
		// A new item can be created by restocking it.
		if !restock {
			fmt.Println("That item is not in the inventory.")
			return
		}
		item = Item{Name: name}
	}

	if restock {
		item.Quantity += quantity
	} else {
		if quantity > item.Quantity {
			fmt.Println("There is not enough stock.")
			return
		}
		item.Quantity -= quantity
	}

	// Map values are copied out on lookup, so store the changed struct back.
	inventory[key] = item
	fmt.Println("Inventory updated.")
}
