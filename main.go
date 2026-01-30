package main

import "fmt"

// High-level module
type OrderService struct {
	repo     OrderRepository
	notifier Notifier
	payment  PaymentProcessor
}

// Constructor (Dependency Injection)
func NewOrderService(
	repo OrderRepository,
	notifier Notifier,
	payment PaymentProcessor,
) *OrderService {
	return &OrderService{
		repo:     repo,
		notifier: notifier,
		payment:  payment,
	}
}

func (s *OrderService) CreateOrder(order Order) error {
	fmt.Println("Creating order:", order.ID)

	if err := s.payment.Pay(order.Amount); err != nil {
		return err
	}

	if err := s.repo.Save(order); err != nil {
		return err
	}

	if err := s.notifier.Send(order); err != nil {
		return err
	}

	fmt.Println("Order processed successfully")
	return nil
}

func main() {
	// Wiring dependencies
	repo := &InMemoryOrderRepository{}
	notifier := &EmailNotifier{}
	payment := &UpiPayment{} // Swap with CreditCardPayment easily

	orderService := NewOrderService(repo, notifier, payment)

	order := Order{
		ID:     "ORDER-1",
		Amount: 500,
	}

	orderService.CreateOrder(order)
}
