package assign

import (
	"reflect"
	"testing"
)

func TestAssign(t *testing.T) {
	for _, tt := range []struct {
		name string
		cost [][]float64
		want []int
	}{
		{"empty", nil, nil},
		{"greedy loses", [][]float64{{1, 2}, {1, 100}}, []int{1, 0}},
		{"rectangular", [][]float64{{4, 1, 3}, {2, 0, 5}}, []int{1, 0}},
		{"more rows", [][]float64{{10}, {1}, {3}}, []int{-1, 0, -1}},
		{"no columns", [][]float64{{}, {}}, []int{-1, -1}},
		{"ties", [][]float64{{1, 1}, {1, 1}}, []int{0, 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Assign(tt.cost); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Assign(%v) = %v, want %v", tt.cost, got, tt.want)
			}
		})
	}
}
