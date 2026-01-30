package main

// Order has only data, no logic
type Order struct {
	ID     string
	Amount float64
}

// ✔ Single responsibility: represent an Order
// ✔ Pure Go struct
