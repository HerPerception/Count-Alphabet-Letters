// divide_test.go
package main

import (
	"math"
	"testing"
)

func TestDivide(t *testing.T) {
	tests := []struct {
		name       string
		a, b       float64
		wantResult float64
		wantErr    bool
	}{
		{name: "Divide By Zero", a: 10.0, b: 0.0, wantResult: 0.0, wantErr: true},
		{name: "Both Zero", a: 0.0, b: 0.0, wantResult: 0.0, wantErr: true},
		{name: "Positive numbers", a: 10.0, b: 5.0, wantResult: 2.0, wantErr: false},
		{name: "Negative numbers", 
    a: -10.0, b: 3.0, wantResult: -3.33, wantErr: false},
		{name: "Two Negative numbers", a: -100.0, b: -25.0, wantResult: 4.00, wantErr: false},
		{name: "Result is a fraction", a: 1.0, b: 4.0, wantResult: 0.25, wantErr: false},
		{name: "Large floating-point precision", a: 1.0, b: 3.0, wantResult: 0.33, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Divide(tt.a, tt.b)
			if tt.wantErr && err == nil {
				t.Errorf("%s: Expected error for division by zero, got nil", tt.name)
			}

			if math.Abs(got-tt.wantResult) > 1e-9 {
				t.Errorf("%s: Expected %.2f / %.2f = %.2f, got %.2f", tt.name, tt.a, tt.b, tt.wantResult, got)
			}
		})
	}
}
