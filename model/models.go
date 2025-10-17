package models

type Data struct {
	Time      string    `json:"time"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"` 
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    float64   `json:"volume,omitempty"`
}

type Strategy interface {
	Run(data []Data) (Result, error)
}

// Trade represents a buy/sell action
type Trade struct {
	Side   string  // "BUY" or "SELL"
	Time   string
	Price  float64 // execution price
	Index  int     // index in the dataset
	Quantity float64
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

	TotalTrades float64
	WinTrade float64
	WinRate float64
	AvgWin float64
	AvgLoss float64
}

type StrategyConfig struct {
	Type string `yaml:"type"`
	Short int `yaml:"short"`
	Long int `yaml:"long"`
}

type Config struct {
	Capital       float64          `yaml:"capital"`
	PositionSize  float64          `yaml:"position_size"`
	StopLoss      float64          `yaml:"stop_loss"`
	TakeProfit    float64          `yaml:"take_profit"`
	Strategies    []StrategyConfig `yaml:"strategies"`
	Dataset       string           `yaml:"dataset"`
	DataSet       []Data           `yaml:"-"`  
	Workers       int              `yaml:"workers"`
}
