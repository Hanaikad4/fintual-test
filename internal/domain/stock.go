package domain

import (
	"fmt"
	"time"
	"strings"
	"slices"
	"errors"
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

// Stock struct
type Stock struct {
	ID            int8
	Name          string
	Code          string
	Price         float32
	Currency      string
	Exchange      string
	Sector        StockSector
	PreviousClose int8
	Change        float32
	ChangePercent float32
	LastUpdated   time.Time
}

// small validations (not needed for this case but just to make sure)
func (s Stock) Validate() error {
	if !s.Sector.IsValid() {
		return fmt.Errorf("%w %q, valid options are { %s }", ErrInvalidSector, s.Sector, sectorOptions)
	}

	return nil
}

