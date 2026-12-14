package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"
)

var ErrInvalidAmount = errors.New("invalid amount")

const (
	dollarURL        = "https://findic.cl/api/dolar"
	defaultClpPerUSD = 1000.0 // used when the API is not available
)

// dollarResponse has only the fields we need from the API
type dollarResponse struct {
	Serie []struct {
		Valor float64 `json:"valor"`
	} `json:"serie"`
}

// obtainCurrentValue asks the API for the latest price of the dollar in CLP
func obtainCurrentValue() float64 {
	client := http.Client{Timeout: 5 * time.Second}

	response, err := client.Get(dollarURL)
	if err != nil {
		return defaultClpPerUSD
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return defaultClpPerUSD
	}

	var data dollarResponse
	if err := json.NewDecoder(response.Body).Decode(&data); err != nil {
		return defaultClpPerUSD
	}

	// the first value is the most recent one
	if len(data.Serie) == 0 || data.Serie[0].Valor <= 0 {
		return defaultClpPerUSD
	}
	return data.Serie[0].Valor
}

// clpPerUSD calls the API only the first time it's used, then reuses the value
var clpPerUSD = sync.OnceValue(obtainCurrentValue)

// Holding is a stock owned in a portfolio and how many shares of it there are
type Holding struct {
	Stock  Stock
	Amount int
}

// valueUSD is what the holding is worth in USD (stocks are only in USD or CLP)
func (h Holding) valueUSD() float64 {
	value := float64(h.Amount) * h.Stock.Price
	if h.Stock.Currency == "CLP" {
		return value / clpPerUSD()
	}
	return value
}

// Allocation is the percentage of the portfolio's value that a stock represents
type Allocation struct {
	Stock   Stock
	Percent float64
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

// Allocation returns the percentage of each stock, by its current value
func (p Portfolio) Allocation() []Allocation {
	var total float64
	for _, h := range p.Holdings {
		total += h.valueUSD()
	}

	var result []Allocation
	for _, h := range p.Holdings {
		result = append(result, Allocation{
			Stock:   h.Stock,
			Percent: h.valueUSD() / total * 100,
		})
	}
	return result
}
