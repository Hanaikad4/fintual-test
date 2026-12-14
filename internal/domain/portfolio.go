
package domain

// Stock struct
type Portfolio struct {
	ID            int8 // could be uuid but I don't want to use that many external dependencies
	Stocks 				[]Stock
}

func (p *Portfolio) AddStock(s Stock) error {
	if err := s.Validate(); err != nil {
		return err
	}
	p.Stocks = append(p.Stocks, s)
	return nil
}

