package utils

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"backtesting-engine/model"
)

func ExportResultCSV(result models.Result, filename string) error {
	outDir := "output/csv"
	if err := os.MkdirAll(outDir, os.ModePerm); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	
	filename = fmt.Sprintf("%s/%s", outDir, filename)
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"Time", "ClosePrice", "ShortSMA", "LongSMA", "Signal",
		"TradeSide", "TradePrice", "TradeQuantity", "TradePnL", "CumulativeProfit",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	// Build a map of trades by index for quick lookup
	tradeMap := make(map[int]models.Trade)
	for _, t := range result.Trades {
		tradeMap[t.Index] = t
	}

	// Build a map of signals by index
	signalMap := make(map[int]string)
	if len(result.Signals) == len(result.Trades) {
		for i, t := range result.Trades {
			signalMap[t.Index] = result.Signals[i]
		}
	}

	cumProfit := 0.0
	entryPrice := 0.0
	quantity := 0.0
	
	// Iterate through all prices and write rows
	for i := 0; i < len(result.Prices); i++ {
		trade, hasTrade := tradeMap[i]
		
		// Calculate SMA indices based on offset
		shortIdx := i - result.SMAOffset
		longIdx := i - (result.SMAOffset + len(result.LongSMA) - len(result.ShortSMA))
		
		shortSMA := ""
		longSMA := ""
		
		if shortIdx >= 0 && shortIdx < len(result.ShortSMA) {
			shortSMA = fmt.Sprintf("%.2f", result.ShortSMA[shortIdx])
		}
		if longIdx >= 0 && longIdx < len(result.LongSMA) {
			longSMA = fmt.Sprintf("%.2f", result.LongSMA[longIdx])
		}

		signal := ""
		tradeSide := ""
		tradePrice := ""
		tradeQuantity := ""
		tradePnL := ""
		
		if hasTrade {
			tradeSide = trade.Side
			tradePrice = fmt.Sprintf("%.2f", trade.Price)
			tradeQuantity = fmt.Sprintf("%.2f", trade.Quantity)
			
			if sig, ok := signalMap[i]; ok {
				signal = sig
			}
			
			// Calculate cumulative profit
			switch trade.Side {
			case "BUY":
				entryPrice = trade.Price
				quantity = trade.Quantity
			case "SELL":
				if entryPrice != 0 && quantity != 0 {
					pnl := (trade.Price - entryPrice) * quantity
					cumProfit += pnl
					tradePnL = fmt.Sprintf("%.2f", pnl)
					entryPrice = 0
					quantity = 0
				}
			}
		}

		// Get time - use trade time if available, otherwise leave empty
		time := ""
		if hasTrade {
			time = trade.Time
		}

		row := []string{
			time,
			fmt.Sprintf("%.2f", result.Prices[i]),
			shortSMA,
			longSMA,
			signal,
			tradeSide,
			tradePrice,
			tradeQuantity,
			tradePnL,
			strconv.FormatFloat(cumProfit, 'f', 2, 64),
		}
		
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	return nil
}
