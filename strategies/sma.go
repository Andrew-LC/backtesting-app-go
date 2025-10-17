package strategies

import (
	"fmt"
	"errors"
	"backtesting-engine/model"
)

type SimpleMovingAverage struct {
	ShortPeriod  int
	LongPeriod   int
	InitialCap   float64
	PositionSize float64
	StopLoss     float64
	TakeProfit   float64
}

// --- Compute Simple Moving Average ---
func execSMA(data []float64, window int) ([]float64, error) {
	if window <= 0 {
		return nil, errors.New("window must be positive")
	}
	if len(data) < window {
		return nil, errors.New("not enough data for SMA")
	}

	sum := 0.0
	for i := 0; i < window; i++ {
		sum += data[i]
	}

	sma := make([]float64, 0, len(data)-window+1)
	sma = append(sma, sum/float64(window))

	for i := window; i < len(data); i++ {
		sum += data[i] - data[i-window]
		sma = append(sma, sum/float64(window))
	}

	return sma, nil
}

func (s SimpleMovingAverage) Run(data []models.Data) (models.Result, error) {
	if s.ShortPeriod >= s.LongPeriod {
		return models.Result{}, errors.New("short period must be less than long period")
	}

	// --- Extract closing prices and dates ---
	prices := make([]float64, len(data))
	dates := make([]string, len(data))
	for i, d := range data {
		prices[i] = d.Close
		dates[i] = d.Time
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
	equity := s.InitialCap
	inPosition := false
	entryPrice := 0.0
	stopLoss := 0.0
	takeProfit := 0.0

	res := models.Result{
		Strategy:  s.ShortPeriodString(),
		Prices:    prices,
		ShortSMA:  shortSMA,
		LongSMA:   longSMA,
		SMAOffset: offset,
	}

	// --- Trading Logic ---
	for i := 1; i < len(longSMA); i++ {
		price := prices[i+s.LongPeriod-1]

		prevShort := shortSMA[i-1+offset]
		prevLong := longSMA[i-1]
		currShort := shortSMA[i+offset]
		currLong := longSMA[i]

		// Buy Signal (Golden Cross)
		if !inPosition && prevShort <= prevLong && currShort > currLong {
			entryPrice = price
			stopLoss = entryPrice - s.StopLoss
			takeProfit = entryPrice + s.TakeProfit
			inPosition = true

			res.Trades = append(res.Trades, models.Trade{
				Side:  "BUY",
				Price: price,
				Index: i + s.LongPeriod - 1,
				Time:  dates[i+s.LongPeriod-1],
				Quantity: s.PositionSize,
			})
			res.TotalTrades += 1
			res.Signals = append(res.Signals, "Golden Cross (BUY)")
		}

		// If in position, check exit conditions
		if inPosition {
			// Stop loss hit
			if price <= stopLoss {
				pnl := (stopLoss - entryPrice) * s.PositionSize
				equity += pnl
				inPosition = false
				res.Trades = append(res.Trades, models.Trade{
					Side:  "SELL",
					Price: stopLoss,
					Index: i + s.LongPeriod - 1,
					Time:  dates[i+s.LongPeriod-1],
				})
				res.TotalTrades += 1
				res.Signals = append(res.Signals, "Stop Loss Hit")
			}

			// Take profit hit
			if inPosition && price >= takeProfit {
				pnl := (takeProfit - entryPrice) * s.PositionSize
				equity += pnl
				inPosition = false
				res.Trades = append(res.Trades, models.Trade{
					Side:  "SELL",
					Price: takeProfit,
					Index: i + s.LongPeriod - 1,
					Time:  dates[i+s.LongPeriod-1],
				})
				res.TotalTrades += 1
				res.WinTrade += 1
				res.Signals = append(res.Signals, "Take Profit Hit")
			}

			// Death Cross → exit signal
			if inPosition && prevShort >= prevLong && currShort < currLong {
				pnl := (price - entryPrice) * s.PositionSize
				equity += pnl
				inPosition = false
				res.Trades = append(res.Trades, models.Trade{
					Side:  "SELL",
					Price: price,
					Index: i + s.LongPeriod - 1,
					Time:  dates[i+s.LongPeriod-1],
				})
				res.TotalTrades += 1
				res.Signals = append(res.Signals, "Death Cross (SELL)")
			}
		}

		res.WinRate = res.WinTrade / res.TotalTrades
		res.Profit = equity - s.InitialCap
	}

	return res, nil
}

// Optional helper
func (s SimpleMovingAverage) ShortPeriodString() string {
	return fmt.Sprintf("SMA_%d_%d", s.ShortPeriod, s.LongPeriod)
}
