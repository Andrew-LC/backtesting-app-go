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
		"Date", "ClosePrice", "ShortSMA", "LongSMA", "Signal",
		"TradeSide", "TradePrice", "CumulativeProfit",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	tradeMap := make(map[int]models.Trade)
	for _, t := range result.Trades {
		if t.Date != "" {
			tradeMap[t.Index] = t
		}
	}

	cumProfit := 0.0
	position := 0.0

	for i := 0; i < len(result.Prices); i++ {
		// Skip if no real date
		trade, ok := tradeMap[i]
		if !ok || trade.Date == "" {
			continue
		}
		date := trade.Date
		price := result.Prices[i]

		shortSMA := 0.0
		longSMA := 0.0
		signal := ""
		if i < len(result.ShortSMA) {
			shortSMA = result.ShortSMA[i]
		}
		if i < len(result.LongSMA) {
			longSMA = result.LongSMA[i]
		}
		if i < len(result.Signals) {
			signal = result.Signals[i]
		}

		tradeSide := trade.Side
		tradePrice := fmt.Sprintf("%.2f", trade.Price)

		switch trade.Side {
		case "BUY":
			position = trade.Price
		case "SELL":
			if position != 0 {
				cumProfit += trade.Price - position
				position = 0
			}
		}

		row := []string{
			date,
			fmt.Sprintf("%.2f", price),
			fmt.Sprintf("%.2f", shortSMA),
			fmt.Sprintf("%.2f", longSMA),
			signal,
			tradeSide,
			tradePrice,
			strconv.FormatFloat(cumProfit, 'f', 2, 64),
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write CSV row: %w", err)
		}
	}

	return nil
}
