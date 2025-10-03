package main

import (
	"fmt"
	"time"
)

type Customer struct {
	name    string
	address string
}

type OrderItem struct {
	item_name  string
	id         int
	unit_price float64
}

type Order struct {
	customer    *Customer
	order_items []*OrderItem
	status      string
	created     time.Time
	amount      float64
}

func (o *Order) total() {
	o.amount = 0
	for _, it := range o.order_items {
		o.amount += float64(it.id) * it.unit_price
	}

}

func (o *Order) add_item(i *OrderItem) {
	o.order_items = append(o.order_items, i)
}

func (order *Order) remove_item(ind int) {
	if ind >= 0 && ind < len(order.order_items) {
		order.order_items = append(order.order_items[:ind], order.order_items[ind+1:]...)
	}
}

func (o *Order) change_status(st string) {
	o.status = st
}

func main() {
	var customer = Customer{name: "Васильев Василий Васильевич", address: "Екатеринбург"}
	var item1 = &OrderItem{"Кепка", 1, 900.0}
	var item2 = &OrderItem{"Кроссовки", 1, 2000.0}

	order := Order{
		customer:    &customer,
		order_items: []*OrderItem{item1, item2},
		status:      "Новый",
		created:     time.Now(),
	}

	order.total()
	fmt.Println("Сумма заказа:", order.amount)
	var item = &OrderItem{"Куртка", 1, 3000.0}
	order.add_item(item)
	order.remove_item(2)
	fmt.Println("Список товаров:")
	for _, i := range order.order_items {
		fmt.Printf("%s (кол-во: %d, цена: %.2f)\n", i.item_name, i.id, i.unit_price)
	}
	order.change_status("Оплачен")
	fmt.Println("Статус заказа: ", order.status)
}
