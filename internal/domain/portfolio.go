package domain

import (
	"errors"
	"fmt"
)

var ErrInvalidAmount = errors.New("invalid amount")

// Holding is a stock owned in a portfolio and how many shares of it there are
type Holding struct {
	Stock  Stock
	Amount int
}

// Portfolio struct
type Portfolio struct {
	ID       int8 // could be uuid but I don't want to use that many external dependencies
	Holdings []Holding
}

func (p *Portfolio) AddStock(s Stock, amount int) error {
	if err := s.Validate(); err != nil {
		return err
	}
	if amount <= 0 {
		return fmt.Errorf("%w %d, must be greater than 0", ErrInvalidAmount, amount)
	}

	for i := range p.Holdings {
		if p.Holdings[i].Stock.ID == s.ID {
			p.Holdings[i].Amount += amount
			return nil
		}
	}

	p.Holdings = append(p.Holdings, Holding{Stock: s, Amount: amount})
	return nil
}
