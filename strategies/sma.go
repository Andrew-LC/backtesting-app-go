package strategies

import (
	"errors"
	"github.com/Andrew-LC/backtesting-engine/model"
)

type SimpleMovingAverage struct {
	ShortPeriod int
	LongPeriod  int
}

func execSMA(data []float64, window int) ([]float64, error) {
	if window <= 0 {
		return nil, errors.New("window must be positive")
	}
	if len(data) < window {
		return nil, errors.New("not enough data for SMA")
	}

	sma := make([]float64, 0, len(data)-window+1)
	for i := 0; i <= len(data)-window; i++ {
		sum := 0.0
		for j := 0; j < window; j++ {
			sum += data[i+j]
		}
		sma = append(sma, sum/float64(window))
	}
	return sma, nil
}

func (s SimpleMovingAverage) Run(data []models.Data) (models.Result, error) {
	if s.ShortPeriod >= s.LongPeriod {
		return models.Result{}, errors.New("short period must be less than long period")
	}

	// Extract closing prices and dates
	prices := make([]float64, len(data))
	dates := make([]string, len(data))
	for i, d := range data {
		prices[i] = d.Close
		dates[i] = d.Date
	}

	shortSMA, err := execSMA(prices, s.ShortPeriod)
	if err != nil {
		return models.Result{}, err
	}
	longSMA, err := execSMA(prices, s.LongPeriod)
	if err != nil {
		return models.Result{}, err
	}

	offset := s.LongPeriod - s.ShortPeriod
	res := models.Result{
		Strategy: s.ShortPeriodString(),
		Prices:   prices,
		ShortSMA: shortSMA,
		LongSMA:  longSMA,
	}

	position := "FLAT"

	// Generate trades
	for i := 1; i < len(longSMA); i++ {
		prevShort := shortSMA[i-1+offset]
		prevLong := longSMA[i-1]
		currShort := shortSMA[i+offset]
		currLong := longSMA[i]

		// Golden Cross → Buy
		if prevShort <= prevLong && currShort > currLong && position == "FLAT" {
			trade := models.Trade{
				Side:  "BUY",
				Price: prices[i+s.LongPeriod-1],
				Index: i + s.LongPeriod - 1,
				Date:  dates[i+s.LongPeriod-1],
			}
			res.Trades = append(res.Trades, trade)
			res.Signals = append(res.Signals, "Golden Cross (BUY)")
			position = "LONG"
		}

		// Death Cross → Sell
		if prevShort >= prevLong && currShort < currLong && position == "LONG" {
			trade := models.Trade{
				Side:  "SELL",
				Price: prices[i+s.LongPeriod-1],
				Index: i + s.LongPeriod - 1,
				Date:  dates[i+s.LongPeriod-1],
			}
			res.Trades = append(res.Trades, trade)
			res.Signals = append(res.Signals, "Death Cross (SELL)")
			position = "FLAT"
		}
	}

	// Calculate profit from trade pairs
	for i := 0; i < len(res.Trades)-1; i += 2 {
		buy := res.Trades[i]
		sell := res.Trades[i+1]
		if buy.Side == "BUY" && sell.Side == "SELL" {
			res.Profit += sell.Price - buy.Price
		}
	}

	return res, nil
}

// Optional helper to name the strategy
func (s SimpleMovingAverage) ShortPeriodString() string {
	return "SMA"
}
