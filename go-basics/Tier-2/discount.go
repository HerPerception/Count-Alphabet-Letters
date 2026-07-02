package main

import (
	"fmt"
	"math"
)

func CalculateDiscount(price, discountPercent float64) (float64, error) {
	if discountPercent < 0 || discountPercent > price {
		return 0.0, fmt.Errorf("discount must be between 0 and 100")
	}
	discount := (price * discountPercent) / 100
	newPrice := price - discount
	newPrice *= 100
	rounded := math.Round(newPrice)
	rounded /= 100
	return rounded, nil
}
