package main

type PaymentProcessor interface {
	Pay(amount float64) error
}

type CreditCardPayment struct{}

func (c *CreditCardPayment) Pay(amount float64) error {
	println("Paid using Credit Card:", amount)
	println("changes for testing ")
	return nil
}

type UpiPayment struct{}

func (u *UpiPayment) Pay(amount float64) error {
	println("Paid using UPI:", amount)
	return nil
}

// changes for testing
