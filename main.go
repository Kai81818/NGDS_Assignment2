package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

// Struct for dataset
type Record struct {
	Year int
	CO2  float64
}

// Struct for spatial data
type Location struct {
	City      string
	Latitude  float64
	Longitude float64
}

// Linear Regression Function
func linearRegression(records []Record) (float64, float64) {
	var sumX, sumY, sumXY, sumX2 float64
	n := float64(len(records))

	for _, r := range records {
		x := float64(r.Year)
		y := r.CO2

		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}

	slope := (n*sumXY - sumX*sumY) / (n*sumX2 - sumX*sumX)
	intercept := (sumY - slope*sumX) / n

	return slope, intercept
}

func main() {

	fmt.Println("=== PROGRAM START ===")

	// Open CSV file
	file, err := os.Open("NGDS_CO2_China.csv")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	fmt.Println("File opened successfully")

	// Read CSV
	reader := csv.NewReader(file)
	data, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Error reading CSV:", err)
		return
	}

	var records []Record

	// Process data
	for i, row := range data {
		if i == 0 {
			continue // skip header
		}

		if len(row) < 6 || row[5] == "" {
			continue // skip missing values
		}

		year, err1 := strconv.Atoi(row[4])
		co2, err2 := strconv.ParseFloat(row[5], 64)

		if err1 != nil || err2 != nil {
			continue // skip invalid rows
		}

		records = append(records, Record{
			Year: year,
			CO2:  co2,
		})
	}

	fmt.Println("Total records:", len(records))

	if len(records) == 0 {
		fmt.Println("No valid data found")
		return
	}

	// =========================
	// Spatial Matching
	// =========================
	locations := map[string]Location{
		"China": {
			City:      "Beijing",
			Latitude:  39.9042,
			Longitude: 116.4074,
		},
	}

	loc := locations["China"]

	fmt.Println("\n=== Spatial Matching ===")
	fmt.Println("City:", loc.City)
	fmt.Println("Latitude:", loc.Latitude)
	fmt.Println("Longitude:", loc.Longitude)

	// =========================
	// Regression
	// =========================
	fmt.Println("\n=== Regression ===")

	slope, intercept := linearRegression(records)

	fmt.Println("Slope:", slope)
	fmt.Println("Intercept:", intercept)

	// =========================
	// Prediction
	// =========================
	fmt.Println("\n=== Prediction ===")

	futureYear := 2030.0
	predicted := slope*futureYear + intercept

	fmt.Println("Predicted CO2 in 2030:", predicted)

	// =========================
	// Max / Min
	// =========================
	fmt.Println("\n=== Analysis (Max / Min) ===")

	max := records[0]
	min := records[0]

	for _, r := range records {
		if r.CO2 > max.CO2 {
			max = r
		}
		if r.CO2 < min.CO2 {
			min = r
		}
	}

	fmt.Println("Max CO2:", max.Year, max.CO2)
	fmt.Println("Min CO2:", min.Year, min.CO2)

	fmt.Println("\n=== PROGRAM END ===")
}
