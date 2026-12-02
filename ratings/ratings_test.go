package ratings

import (
	"errors"
	"testing"
)

func TestAverage(t *testing.T) {
	tests := []struct {
		name  string
		stars []int
		want  float64
		err   error
	}{
		{"none", nil, 0, nil},
		{"one", []int{4}, 4, nil},
		{"rounded", []int{5, 4, 4}, 4.3, nil},
		{"too low", []int{0, 3}, 0, ErrOutOfRange},
		{"too high", []int{6}, 0, ErrOutOfRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Average(tt.stars)
			if !errors.Is(err, tt.err) || got != tt.want {
				t.Errorf("Average(%v) = %v, %v; want %v, %v", tt.stars, got, err, tt.want, tt.err)
			}
		})
	}
}
