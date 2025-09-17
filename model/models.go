package models

import(
	"github.com/Andrew-LC/backtesting-engine/utils"
)

type Strategy interface {
	Run(data []utils.Data) (Result, error)
}

// Trade represents a buy/sell action
type Trade struct {
	Side   string  // "BUY" or "SELL"
	Price  float64 // execution price
	Index  int     // index in the dataset
}

type Result struct {
	Trades   []Trade
	Signals  []string
	Profit   float64
	Strategy string
}
