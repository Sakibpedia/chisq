package main

import (
	"testing"
)

func TestChiSquareUniformPerfectFit(t *testing.T) {
	result := chiSquareUniform([]float64{10, 10, 10, 10})
	if result["statistic"] != 0 || result["p_value"] < 0.95 {
		t.Fatalf("expected perfect fit, got %v", result)
	}
}

func TestChiSquareUniformSkewed(t *testing.T) {
	result := chiSquareUniform([]float64{100, 0, 0, 0})
	if result["statistic"] <= 0 || result["p_value"] > 0.1 {
		t.Fatalf("expected significant skew, got %v", result)
	}
}
