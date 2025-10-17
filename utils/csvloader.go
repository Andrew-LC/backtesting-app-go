package utils

import (
	"io"
	"encoding/csv"
	"os"
	"strconv"
	"backtesting-engine/model"
)


func LoadCSV(filename string) ([]models.Data, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var data []models.Data

	for _, record := range records {
		if len(record) < 6 {
			continue
		}

		if record[0] == "Price" || record[0] == "Ticker" || record[0] == "Date" {
			continue
		}

		open, _ := strconv.ParseFloat(record[4], 64)
		high, _ := strconv.ParseFloat(record[2], 64)
		low, _ := strconv.ParseFloat(record[3], 64)
		closePrice, _ := strconv.ParseFloat(record[1], 64)
		volume, _ := strconv.ParseFloat(record[5], 64)

		data = append(data, models.Data{
			Time:  record[0],
			Open:  open,
			High:  high,
			Low:   low,
			Close: closePrice,
			Volume: volume,
		})
	}

	return data, nil
}


func LoadCSVFromReader(r io.Reader) ([]models.Data, error) {
	reader := csv.NewReader(r)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var data []models.Data

	for _, record := range records {
		if len(record) < 6 {
			continue
		}

		if record[0] == "Price" || record[0] == "Ticker" || record[0] == "Date" {
			continue
		}

		open, _ := strconv.ParseFloat(record[4], 64)
		high, _ := strconv.ParseFloat(record[2], 64)
		low, _ := strconv.ParseFloat(record[3], 64)
		closePrice, _ := strconv.ParseFloat(record[1], 64)
		volume, _ := strconv.ParseFloat(record[5], 64)

		data = append(data, models.Data{
			Time:   record[0],
			Open:   open,
			High:   high,
			Low:    low,
			Close:  closePrice,
			Volume: volume,
		})
	}

	return data, nil
}
