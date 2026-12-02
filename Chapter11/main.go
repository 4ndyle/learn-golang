package main

import "errors"

type customer struct {
	id      int
	balance float64
}

type transactionType string

const (
	transactionDeposit    transactionType = "deposit"
	transactionWithdrawal transactionType = "withdrawal"
)

type transaction struct {
	customerID      int
	amount          float64
	transactionType transactionType
}

// Don't touch above this line

func updateBalance(customer *customer, txn transaction) (error) {
	if txn.transactionType != transactionDeposit && txn.transactionType != transactionWithdrawal {
		return errors.New("unknown transaction type")
	}

	// process transaction
	if txn.transactionType == "withdrawal" {
		if customer.balance >= txn.amount {
			customer.balance -= txn.amount
		} else {
			return errors.New("insufficient funds")
		}
	} else {
		customer.balance += txn.amount
	}

	return nil
}
