package main

import (
	"backtesting-engine/model"
	"backtesting-engine/strategies"
	"backtesting-engine/utils"
	"backtesting-engine/web"
	"github.com/a-h/templ"
	"backtesting-engine/web/components"
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"github.com/sirupsen/logrus"
)

var log = logrus.New()

func init() {
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
	})
	log.SetLevel(logrus.InfoLevel)
}

func FormHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.WithError(err).Error("Failed to parse form")
		http.Error(w, "failed to parse form", http.StatusBadRequest)
		return
	}

	// Parse global configuration
	cfg := models.Config{}

	if initial_capital := r.FormValue("initial_capital"); initial_capital != "" {
		f, err := strconv.ParseFloat(initial_capital, 64)
		if err == nil {
			cfg.Capital = f
		}
	}

	if position_size := r.FormValue("position_size"); position_size != "" {
		psize, err := strconv.ParseFloat(position_size, 64)
		if err == nil {
			cfg.PositionSize = psize
		}
	}

	if stop_loss := r.FormValue("stop_loss"); stop_loss != "" {
		stopLoss, err := strconv.ParseFloat(stop_loss, 64)
		if err == nil {
			cfg.StopLoss = stopLoss
		}
	}

	if take_profit := r.FormValue("take_profit"); take_profit != "" {
		takeProfit, err := strconv.ParseFloat(take_profit, 64)
		if err == nil {
			cfg.TakeProfit = takeProfit
		}
	}

	value := r.FormValue("strategy-0_short")
        if value == "" {
          log.WithField("field", "strategy-0_short").Warn("Form value is empty")
	} else {
	  log.WithField("strategy-0_short", value).Info("Form value received")
	}

	// Load CSV file
	file, header, err := r.FormFile("dataset")
	if err == nil {
		defer file.Close()
		cfg.DataSet, err = utils.LoadCSVFromReader(file)
		if err != nil {
			log.WithError(err).Error("Failed to read CSV")
			http.Error(w, "failed to read CSV", http.StatusInternalServerError)
			return
		}
		cfg.Dataset = header.Filename
		log.WithField("filename", header.Filename).Info("CSV file loaded")
	} else {
		log.WithError(err).Error("Dataset file is required")
		http.Error(w, "dataset file is required", http.StatusBadRequest)
		return
	}

	var strategyList []models.Strategy
	
	strategyMap := make(map[string]map[string]string)
	
	for key, values := range r.Form {
		if strings.HasPrefix(key, "strategy-") && len(values) > 0 {
			parts := strings.Split(key, "_")
			if len(parts) >= 2 {
				strategyID := parts[0]
				paramName := strings.Join(parts[1:], "_")
				
				if strategyMap[strategyID] == nil {
					strategyMap[strategyID] = make(map[string]string)
				}
				strategyMap[strategyID][paramName] = values[0]
			}
		}
	}

	for strategyID, params := range strategyMap {
		strategyType := params["type"]
		
		switch strategyType {
		case "sma":
			short, _ := strconv.Atoi(params["short"])
			long, _ := strconv.Atoi(params["long"])
			
			if short > 0 && long > 0 && short < long {
				sma := strategies.SimpleMovingAverage{
					ShortPeriod:  short,
					LongPeriod:   long,
					InitialCap:   cfg.Capital,
					PositionSize: cfg.PositionSize,
					StopLoss:     cfg.StopLoss,
					TakeProfit:   cfg.TakeProfit,
				}
				strategyList = append(strategyList, sma)
				log.WithFields(logrus.Fields{
					"strategy":   "SMA",
					"id":         strategyID,
					"short":      short,
					"long":       long,
				}).Info("Strategy added")
			}
			
		case "ema":
			short, _ := strconv.Atoi(params["short"])
			long, _ := strconv.Atoi(params["long"])
			log.WithFields(logrus.Fields{
				"strategy": "EMA",
				"id":       strategyID,
				"short": short,
				"long": long,
			}).Warn("EMA strategy not yet implemented")
			
		case "rsi":
			period, _ := strconv.Atoi(params["period"])
			oversold, _ := strconv.Atoi(params["oversold"])
			overbought, _ := strconv.Atoi(params["overbought"])
			log.WithFields(logrus.Fields{
				"strategy":   "RSI",
				"id":         strategyID,
				"period": period,
				"oversold": oversold,
				"overbought": overbought,
			}).Warn("RSI strategy not yet implemented")
			
		case "macd":
			fast, _ := strconv.Atoi(params["fast"])
			slow, _ := strconv.Atoi(params["slow"])
			signal, _ := strconv.Atoi(params["signal"])
			log.WithFields(logrus.Fields{
				"strategy": "MACD",
				"id":       strategyID,
				"fast": fast,
				"slow": slow,
				"signal": signal,
			}).Warn("MACD strategy not yet implemented")
		}
	}

	log.WithField("count", len(strategyList)).Info("Starting backtest")
	results := RunBackTest(strategyList, cfg.DataSet)

	if len(results) == 0 {
		log.Error("No strategies configured or all strategies failed")
		http.Error(w, "No strategies configured or all strategies failed", http.StatusBadRequest)
		return
	}

	// Log results
	for i, res := range results {
		log.WithFields(logrus.Fields{
			"index":           i,
			"strategy":        res.Strategy,
			"profit":          res.Profit,
			"total_trades":    res.TotalTrades,
			"winning_trades":  res.WinTrade,
			"win_rate":        res.WinRate,
		}).Info("Backtest result")
	}

	result := components.Results(results)
	result.Render(context.Background(), w)
}

func RunBackTest(strategyList []models.Strategy, dataset []models.Data) []models.Result {
	var wg sync.WaitGroup
	resultsChan := make(chan models.Result, len(strategyList))

	for _, strat := range strategyList {
		wg.Add(1)
		go func(s models.Strategy) {
			defer wg.Done()
			res, err := s.Run(dataset)
			if err != nil {
				log.WithError(err).WithField("strategy", s).Error("Strategy execution failed")
				return
			}
			resultsChan <- res
		}(strat)
	}

	wg.Wait()
	close(resultsChan)

	results := make([]models.Result, 0, len(strategyList))
	for res := range resultsChan {
		results = append(results, res)
	}

	log.WithField("completed_strategies", len(results)).Info("Backtest completed")
	return results
}

func main() {
	log.Info("Starting backtesting engine")
	
	index := web.Index()

	http.Handle("/", templ.Handler(index))
	http.HandleFunc("/configform", FormHandler)

	log.Info("Server listening on :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.WithError(err).Fatal("Server failed to start")
	}
}

