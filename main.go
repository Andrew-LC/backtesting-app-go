package main

import (
	"fmt"
	"log"
	"sync"

	"github.com/Andrew-LC/backtesting-engine/utils"
	"github.com/Andrew-LC/backtesting-engine/strategies"
	"github.com/Andrew-LC/backtesting-engine/model"
)

func main() {
	var totalMoney float64 = 10000

	data, err := utils.LoadCSV("data/^RUT_historical_data.csv")
	if err != nil {
		log.Fatal(err)
	}

	strategiesList := []models.Strategy{
		strategies.SimpleMovingAverage{ShortPeriod: 5, LongPeriod: 20},
		strategies.SimpleMovingAverage{ShortPeriod: 10, LongPeriod: 30},
		strategies.SimpleMovingAverage{ShortPeriod: 15, LongPeriod: 60},
		strategies.SimpleMovingAverage{ShortPeriod: 20, LongPeriod: 50},
		strategies.SimpleMovingAverage{ShortPeriod: 30, LongPeriod: 100},
		strategies.SimpleMovingAverage{ShortPeriod: 50, LongPeriod: 200}, 
	}

	var wg sync.WaitGroup
	results := make(chan models.Result, len(strategiesList))

	for _, strat := range strategiesList {
		wg.Add(1)
		go func(s models.Strategy) {
			defer wg.Done()
			res, err := s.Run(data)
			if err != nil {
				return
			}
			results <- res
		}(strat)
	}

	wg.Wait()
	close(results)

	fmt.Println("=== Parallel Backtest Results ===")
	for res := range results {
		net := res.Profit                
		finalCapital := totalMoney + net 
		strat := res.Strategy

		status := "Profit"
		if net < 0 {
			status = "Loss"
		}

		if net == 0 {
			status = "Neutral"
		}

		fmt.Printf("Strategy %s → Final: %.2f (%s: %.2f)\n",
			strat, finalCapital, status, net)
	}
}
