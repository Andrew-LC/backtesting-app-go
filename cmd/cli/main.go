package main

import (
	"fmt"
	"log"
	"sync"
	"backtesting-engine/utils"
	"backtesting-engine/strategies"
	"backtesting-engine/model"
)

func main() {
	config, err := utils.LoadConfig("config/config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	strategiesList := []models.Strategy{}
	for _, s := range config.Strategies {
		if s.Type == "SMA" {
			strategiesList = append(strategiesList, strategies.SimpleMovingAverage{
				ShortPeriod:  s.Short,
				LongPeriod:   s.Long,
				InitialCap:   config.Capital,
				PositionSize: config.PositionSize,
				StopLoss:     config.StopLoss,
				TakeProfit:   config.TakeProfit,
			})
		}
	}


	var wg sync.WaitGroup
	results := make(chan models.Result, len(strategiesList))

	for _, strat := range strategiesList {
		wg.Add(1)
		go func(s models.Strategy) {
			defer wg.Done()
			res, err := s.Run(config.DataSet)
			if err != nil {
				return
			}
			results <- res
		}(strat)
	}

	wg.Wait()
	close(results)

	totalCapital := config.Capital

	fmt.Println("=== Parallel Backtest Results ===")

	i := 0
	for res := range results {
		net := res.Profit
		finalCapital := totalCapital + net
		strat := res.Strategy
		winRate := res.WinRate

		status := "Profit"
		if net < 0 {
			status = "Loss"
		}
		if net == 0 {
			status = "Neutral"
		}

		fmt.Printf("Strategy %s → Final: %.2f (%s: %.2f) | Win Rate: %.2f\n",
			strat, finalCapital, status, net, winRate)

		for _, t := range res.Trades {
			fmt.Printf("Time:%s Trade: %s at %.2f (Index %d)\n", t.Time, t.Side, t.Price, t.Index)
		}

		fmt.Printf("--------------------")

		csvFilename := fmt.Sprintf("%s_%d_backtest.csv", strat, i)
		err := utils.ExportResultCSV(res, csvFilename)
		if err != nil {
			fmt.Printf("Failed to export CSV for %s: %v\n", strat, err)
		} else {
			fmt.Printf("CSV exported: %s --------------------\n", csvFilename)
		}



		// Optionally plot backtest
		filename := fmt.Sprintf("%s_backtest_%d.png", res.Strategy, i)
		utils.PlotBacktest(res, config.DataSet, finalCapital, filename, false)
		i++
	}
}
