package models

type Data struct {
	Date      string
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
}

type Strategy interface {
	Run(data []Data) (Result, error)
}

// Trade represents a buy/sell action
type Trade struct {
	Side   string  // "BUY" or "SELL"
	Date   string
	Price  float64 // execution price
	Index  int     // index in the dataset
}

type Result struct {
	Trades   []Trade
	Signals  []string
	Profit   float64
	Strategy string

	Prices []float64
	ShortSMA []float64
	LongSMA []float64
	SMAOffset int
}

type StrategyConfig struct {
	Type string `yaml:"type"`
	Short int `yaml:"short"`
	Long int `yaml:"long"`
}

type Config struct {
    Capital    float64          `yaml:"capital"`
    Strategies []StrategyConfig `yaml:"strategies"`
    Dataset    string           `yaml:"dataset"`
    DataSet    []Data           `yaml:"-"`  
    Workers    int              `yaml:"workers"`
}
