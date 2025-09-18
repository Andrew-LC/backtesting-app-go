package utils

import (
	"os"
	"gopkg.in/yaml.v3"
	"github.com/Andrew-LC/backtesting-engine/model"
)

func LoadConfig(filename string) (models.Config, error) {
	f, err := os.ReadFile(filename)
	if err != nil {
		return models.Config{}, err
	}

	var cfg models.Config
	if err := yaml.Unmarshal(f, &cfg); err != nil {
		return models.Config{}, err
	}

	data, err := LoadCSV(cfg.Dataset)
	if err != nil {
		return models.Config{}, err
	}
	cfg.DataSet = data

	return cfg, nil
}
