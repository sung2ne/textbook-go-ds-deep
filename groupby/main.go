package main

import "fmt"

type Order struct {
	ID       int
	Customer string
	Amount   float64
}

func groupByCustomer(orders []Order) map[string][]Order {
	groups := make(map[string][]Order)
	for _, o := range orders {
		groups[o.Customer] = append(groups[o.Customer], o)
	}
	return groups
}

func main() {
	orders := []Order{
		{1, "alice", 100},
		{2, "bob", 200},
		{3, "alice", 150},
		{4, "charlie", 300},
		{5, "bob", 250},
	}

	grouped := groupByCustomer(orders)
	for customer, customerOrders := range grouped {
		total := 0.0
		for _, o := range customerOrders {
			total += o.Amount
		}
		fmt.Printf("%s: %d 주문, 합계 %.0f\n", customer, len(customerOrders), total)
	}
}