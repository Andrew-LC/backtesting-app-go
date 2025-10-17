package utils

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"time"
	"image/color"

	"backtesting-engine/model"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

// datesToXY converts Data dates and float64 values to plotter.XYs
func datesToXY(data []models.Data, values []float64, offset int) plotter.XYs {
	pts := make(plotter.XYs, len(values))
	for i := range values {
		idx := i + offset
		if idx >= len(data) {
			break
		}
		t, err := time.Parse("2006-01-02", data[idx].Time) // adjust format
		if err != nil {
			log.Fatal(err)
		}
		pts[i].X = float64(t.Unix())
		pts[i].Y = values[i]
	}
	return pts
}

func PlotBacktest(res models.Result, data []models.Data, profit float64, filename string, autoOpen bool) {
	p := plot.New()
	p.Title.Text = fmt.Sprintf("Backtest Result: %s (Profit: %.2f)", res.Strategy, profit)
	p.X.Label.Text = "Time"
	p.Y.Label.Text = "Price"

	// Use TimeTicks to display readable dates
	p.X.Tick.Marker = plot.TimeTicks{Format: "2006-01-02"}

	// Price line
	priceLine, err := plotter.NewLine(datesToXY(data, res.Prices, 0))
	if err != nil {
		log.Fatal(err)
	}
	priceLine.Color = color.Black
	p.Add(priceLine)
	p.Legend.Add("Price", priceLine)

	// Short SMA
	if len(res.ShortSMA) > 0 {
		shortLine, _ := plotter.NewLine(datesToXY(data, res.ShortSMA, res.SMAOffset))
		shortLine.Color = color.RGBA{0, 0, 255, 255}
		p.Add(shortLine)
		p.Legend.Add("Short SMA", shortLine)
	}

	// Long SMA
	if len(res.LongSMA) > 0 {
		longLine, _ := plotter.NewLine(datesToXY(data, res.LongSMA, res.SMAOffset))
		longLine.Color = color.RGBA{255, 0, 0, 255}
		p.Add(longLine)
		p.Legend.Add("Long SMA", longLine)
	}

	// Save plot
	outDir := "output/plots"
	filename = fmt.Sprintf("%s/%s", outDir, filename)
	if err := p.Save(12*vg.Inch, 6*vg.Inch, filename); err != nil {
		log.Fatal(err)
	}

	// Auto-open
	if autoOpen {
		switch runtime.GOOS {
		case "linux":
			exec.Command("xdg-open", filename).Start()
		case "windows":
			exec.Command("rundll32", "url.dll,FileProtocolHandler", filename).Start()
		case "darwin":
			exec.Command("open", filename).Start()
		}
	}
}
