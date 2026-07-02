// Standard discount: Apply a normal discount to a normal price (e.g., price 100.0, discount 15.0). Check that the result is 85.0 and the error is nil.No discount: Apply a zero percent discount (e.g., price 50.0, discount 0.0). Check that the result matches the original price 50.0 and the error is nil.Full discount: Apply a one-hundred percent discount (e.g., price 75.50, discount 100.0). Check that the result is 0.0 and the error is nil.Edge Cases (Precision Rounding)Rounding up: Pass values that result in a half-cent that should round up (e.g., price 10.25, discount 15.0 results in 8.7125). Check that it rounds to 8.71 and the error is nil.Rounding down: Pass values that require cutting off trailing decimals cleanly (e.g., price 19.99, discount 7.5). Check that the result rounds correctly to two decimal places and the error is nil.Zero base price: Calculate a discount on a free item (e.g., price 0.0, discount 20.0). Check that the result is 0.0 and the error is nil.Error CasesNegative discount: Pass a discount value below the allowed limit (e.g., price 100.0, discount -5.0). Check that the result is 0.0 and the error message exactly matches "discount must be between 0 and 100".Excessive discount: Pass a discount value above the allowed limit (e.g., price 100.0, discount 105.0). Check that the result is 0.0 and the error message exactly matches "discount must be between 0 and 100".

package main

import (
	"fmt"
	"testing"
)

func TestCalculateDiscount(t *testing.T) {
	tests := []struct {
		name            string
		price           float64
		discountPercent float64
		wantResult      float64
		errMessage      error
		wantErr         bool
	}{
		{name: "Standard discount", price: 100.0, discountPercent: 15.0, wantResult: 85.0, wantErr: false},
		{name: "No discount", price: 50.0, discountPercent: 0.0, wantResult: 50.0, wantErr: false},
		{name: "Full discount", price: 75.0, discountPercent: 100.0, wantResult: 0.0, wantErr: false},
		{name: "Floating-point precision", price: 10.25, discountPercent: 15, wantResult: 8.71, wantErr: false},
		{name: "Rounding down", price: 19.99, discountPercent: 7.5, wantResult: 18.49, wantErr: false},
		{name: "Zero price", price: 0.0, discountPercent: 20.0, wantResult: 0.0, wantErr: false},
		{name: "Negative discount", price: 100.0, discountPercent: -5.0, wantResult: 0.0, errMessage: fmt.Errorf("discount must be between 0 and 100"), wantErr: true},
		{name: "Excessive discount", price: 100.0, discountPercent: 105.0, wantResult: 0.0, errMessage: fmt.Errorf("discount must be between 0 and 100"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateDiscount(tt.price, tt.discountPercent)
			if (tt.wantErr && err == nil) && err != tt.errMessage {
				t.Errorf("%s: Expected error: %s, got %e", tt.name, tt.errMessage, err)
			}
			if (got - tt.wantResult) > 1e-9 {
				t.Errorf("%s: Expected %.2f, got %.f", tt.name, tt.wantResult, got)
			}
		})
	}
}
