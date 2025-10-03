package main

import (
	"errors"
	"fmt"
)

type BankAccount struct {
	accountNumber string
	holderName string
	balance float64 
}

func (b *BankAccount) Deposit(amount float64) {
	b.balance += amount
}

func (b *BankAccount) Withdraw(amount float64) error {
	if b.balance >= amount {
		b.balance -= amount
		return nil
	} 
	return errors.New("Недостаточно средств")
}

func (b *BankAccount) GetBalance() float64 {
	return b.balance
}

func main() {
	var account = BankAccount{"100320", "Васильев Василий Васильевич", 500.0}
	fmt.Println("Начальный баланс:", account.GetBalance())
	account.Withdraw(4500)
	fmt.Println("Баланс после снятия:", account.GetBalance())
	account.Deposit(500)
	fmt.Println("Баланс после пополнения:", account.GetBalance())
	account.Withdraw(3000)
}