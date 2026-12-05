package main

import (
	"errors"
	"fmt"
)

// errInsufficientFunds is a value callers can check with errors.Is.
var errInsufficientFunds = errors.New("insufficient funds")

// PaymentMethod describes the one behavior needed to make a payment.
type PaymentMethod interface {
	Pay(amount int) error
}

// Account holds a customer's name and their balance in whole credits.
type Account struct {
	Owner   string
	Balance int
}

// Deposit adds a positive amount to the account.
func (account *Account) Deposit(amount int) error {
	if amount <= 0 {
		return fmt.Errorf("deposit must be positive")
	}

	account.Balance += amount
	return nil
}

// Withdraw removes money if the account has enough balance.
func (account *Account) Withdraw(amount int) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal must be positive")
	}
	if amount > account.Balance {
		// Wrapping preserves errInsufficientFunds for errors.Is.
		return fmt.Errorf("%w: have %d, need %d", errInsufficientFunds, account.Balance, amount)
	}

	account.Balance -= amount
	return nil
}

// Pay lets Account satisfy PaymentMethod without naming the interface.
func (account *Account) Pay(amount int) error {
	return account.Withdraw(amount)
}

// GiftCard is a second concrete payment type for the same interface.
type GiftCard struct {
	Balance int
}

// Pay removes the charge from the gift card if enough value remains.
func (card *GiftCard) Pay(amount int) error {
	if amount <= 0 {
		return fmt.Errorf("payment must be positive")
	}
	if amount > card.Balance {
		return fmt.Errorf("%w: gift card has %d, needs %d", errInsufficientFunds, card.Balance, amount)
	}

	card.Balance -= amount
	return nil
}

// processPayment works with any value that implements PaymentMethod.
func processPayment(method PaymentMethod, amount int) error {
	if err := method.Pay(amount); err != nil {
		// Add context while keeping the original error available to the caller.
		return fmt.Errorf("payment failed: %w", err)
	}
	return nil
}

func main() {
	// Create a bank account and add some starting funds.
	account := &Account{Owner: "Ada"}
	if err := account.Deposit(100); err != nil {
		fmt.Println("Could not deposit:", err)
		return
	}
	fmt.Printf("%s starts with %d credits.\n", account.Owner, account.Balance)

	// Account implements PaymentMethod, so it can be passed to processPayment.
	if err := processPayment(account, 30); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Account payment succeeded. Balance: %d credits.\n", account.Balance)

	// The same function can use another type that implements PaymentMethod.
	card := &GiftCard{Balance: 25}
	if err := processPayment(card, 10); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Gift card payment succeeded. Balance: %d credits.\n", card.Balance)

	// Demonstrate checking a wrapped error without comparing its text.
	err := processPayment(account, 500)
	if errors.Is(err, errInsufficientFunds) {
		fmt.Println("The account does not have enough credits.")
	} else if err != nil {
		fmt.Println("Payment error:", err)
	}
}
