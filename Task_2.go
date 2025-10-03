package main

import (
	"fmt"
)

type Product struct {
	ID       int
	Name     string
	Price    float64
	Quantity int
}

type Inventory struct {
	Products map[int]*Product
}

func (i *Inventory) AddProduct(p Product) {
	i.Products[p.ID] = &p
}

func (i *Inventory) WriteOff(productID int, quantity int) error {
	proc, check := i.Products[productID]
	if !check || proc.Quantity < quantity {
		return fmt.Errorf("Ошибка")
	} else {
		proc.Quantity -= quantity
		fmt.Println("Товар списан")
		return nil
	}
}

func (i *Inventory) RemoveProduct(productID int) error {
	delete(i.Products, productID)

	return nil
}

func (i *Inventory) GetTotalValue() float64 {
	var sum = 0.0
	for _, proc := range i.Products {
		sum += proc.Price * float64(proc.Quantity)
	}
	return sum
}

func main() {
	var inventory = Inventory{
		Products: make(map[int]*Product),
	}

	var bananas = Product{ID: 102, Name: "бананчики", Price: 30.0, Quantity: 70}
	inventory.AddProduct(bananas)
	fmt.Println(inventory.GetTotalValue())
	inventory.WriteOff(102, 60)
	inventory.RemoveProduct(102)
}
