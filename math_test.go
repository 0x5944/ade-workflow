package mathutil

import (
	"math"
	"testing"
)

func TestDivide(t *testing.T) {
	tests := []struct {
		name    string
		a       float64
		b       float64
		want    float64
		wantErr bool
	}{
		{name: "positive integers", a: 6, b: 2, want: 3},
		{name: "negative dividend", a: -6, b: 2, want: -3},
		{name: "both negative", a: -6, b: -2, want: 3},
		{name: "decimals exact", a: 7.5, b: 2.5, want: 3},
		{name: "fraction", a: 1, b: 4, want: 0.25},
		{name: "zero dividend", a: 0, b: 5, want: 0},
		{name: "divide by positive zero", a: 6, b: 0, wantErr: true},
		{name: "divide by negative zero", a: 6, b: math.Copysign(0, -1), wantErr: true},
		{name: "dividend is NaN", a: math.NaN(), b: 2, wantErr: true},
		{name: "divisor is NaN", a: 6, b: math.NaN(), wantErr: true},
		{name: "both operands are NaN", a: math.NaN(), b: math.NaN(), wantErr: true},
		{name: "dividend is positive Inf", a: math.Inf(1), b: 2, wantErr: true},
		{name: "dividend is negative Inf", a: math.Inf(-1), b: 2, wantErr: true},
		{name: "divisor is positive Inf", a: 6, b: math.Inf(1), wantErr: true},
		{name: "divisor is negative Inf", a: 6, b: math.Inf(-1), wantErr: true},
		{name: "NaN dividend and zero divisor", a: math.NaN(), b: 0, wantErr: true},
		{name: "Inf dividend and zero divisor", a: math.Inf(1), b: 0, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Divide(tc.a, tc.b)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Divide(%v, %v) returned nil error, want non-nil error", tc.a, tc.b)
				}
				return
			}
			if err != nil {
				t.Fatalf("Divide(%v, %v) returned unexpected error: %v", tc.a, tc.b, err)
			}
			if got != tc.want {
				t.Fatalf("Divide(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}
