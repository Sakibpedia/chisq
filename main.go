package main

import (
	"flag"
	"math"
)

func normalCDF(value float64) float64 {
	return 0.5 * (1 + math.Erf(value/math.Sqrt2))
}

func chiSquareUniform(counts []float64) map[string]float64 {
	if len(counts) < 2 {
		return map[string]float64{}
	}
	total := 0.0
	for _, count := range counts {
		total += count
	}
	if total == 0 {
		return map[string]float64{}
	}
	expected := total / float64(len(counts))
	statistic := 0.0
	for _, count := range counts {
		statistic += (count - expected) * (count - expected) / expected
	}
	df := float64(len(counts) - 1)
	// Wilson-Hilferty approximation for the chi-square survival function.
	ratio := statistic / df
	z := (math.Pow(ratio, 1.0/3.0) - (1 - 2/(9*df))) / math.Sqrt(2/(9*df))
	p := 1 - normalCDF(z)
	return map[string]float64{
		"statistic": math.Round(statistic*10000) / 10000,
		"df":        df,
		"p_value":   math.Round(p*10000) / 10000,
	}
}

func main() {
	flagFile := flag.String("f", "", "input file")
	flag.Parse()
	outputJSON(chiSquareUniform(inputNumbers(*flagFile)))
}
