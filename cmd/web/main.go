package main

import (
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"backtesting-engine/web" // Replace with your actual package path if different
	"backtesting-engine/web/components" // Replace with your actual package path if different
)

func main() {
	// define sample data
	labels := []string{"january", "february", "march", "april"}
	datasets := []components.Dataset{
		{
			Label: "sales",
			Data:  []float64{120.0, 195.0, 301.0, 240.0},
		},
	}

	chartData := components.ChartData{
		ID:        "saleschart",
		ChartType: "line",
		Labels:    labels,
		Data:      datasets,
	}

	index := web.Index(chartData)

	// register the handler
	http.Handle("/", templ.Handler(index))

	fmt.Println("listening on :3000")
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Printf("server failed to start: %v\n", err)
	}
}
