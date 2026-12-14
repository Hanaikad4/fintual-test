package domain

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Define valid sectors
type StockSector string

const (
	SectorTechnology            StockSector = "Technology"
	SectorCommunicationServices StockSector = "Communication Services"
	SectorConsumerDiscretionary StockSector = "Consumer Discretionary"
	SectorConsumerStaples       StockSector = "Consumer Staples"
	SectorFinancials            StockSector = "Financials"
	SectorHealthCare            StockSector = "Health Care"
	SectorEnergy                StockSector = "Energy"
	SectorIndustrials           StockSector = "Industrials"
	SectorMaterials             StockSector = "Materials"
)

var validSectors = []StockSector{
	SectorTechnology,
	SectorCommunicationServices,
	SectorConsumerDiscretionary,
	SectorConsumerStaples,
	SectorFinancials,
	SectorHealthCare,
	SectorEnergy,
	SectorIndustrials,
	SectorMaterials,
}

var sectorOptions = func() string {
	opts := make([]string, len(validSectors))
	for i, s := range validSectors {
		opts[i] = fmt.Sprintf("%q", s)
	}
	return strings.Join(opts, " | ")
}()

var ErrInvalidSector = errors.New("invalid sector")

func (s StockSector) IsValid() bool {
	return slices.Contains(validSectors, s)
}

// Stock represents a single entry of stocks.json
type Stock struct {
	ID            int         `json:"id"`
	Name          string      `json:"name"`
	Code          string      `json:"code"`
	Price         float64     `json:"price"`
	Currency      string      `json:"currency"`
	Exchange      string      `json:"exchange"`
	Sector        StockSector `json:"sector"`
	PreviousClose float64     `json:"previousClose"`
	Change        float64     `json:"change"`
	ChangePercent float64     `json:"changePercent"`
	LastUpdated   time.Time   `json:"lastUpdated"`
}

// small validations (not needed for this case but just to make sure)
func (s Stock) Validate() error {
	if !s.Sector.IsValid() {
		return fmt.Errorf("%w %q, valid options are { %s }", ErrInvalidSector, s.Sector, sectorOptions)
	}

	return nil
}
