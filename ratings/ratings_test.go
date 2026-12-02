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

func TestHistogram(t *testing.T) {
	tests := []struct {
		name  string
		stars []int
		want  [5]int
		err   error
	}{
		{"empty", []int{}, [5]int{}, nil},
		{"nil", nil, [5]int{}, nil},
		{"mixed", []int{5, 4, 4, 1, 1, 1, 3}, [5]int{3, 0, 1, 2, 1}, nil},
		{"one star", []int{1}, [5]int{1, 0, 0, 0, 0}, nil},
		{"two stars", []int{2}, [5]int{0, 1, 0, 0, 0}, nil},
		{"three stars", []int{3}, [5]int{0, 0, 1, 0, 0}, nil},
		{"four stars", []int{4}, [5]int{0, 0, 0, 1, 0}, nil},
		{"five stars", []int{5}, [5]int{0, 0, 0, 0, 1}, nil},
		{"zero", []int{3, 0}, [5]int{}, ErrOutOfRange},
		{"six", []int{6}, [5]int{}, ErrOutOfRange},
		{"negative", []int{2, -1}, [5]int{}, ErrOutOfRange},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Histogram(tt.stars)
			if !errors.Is(err, tt.err) || got != tt.want {
				t.Errorf("Histogram(%v) = %v, %v; want %v, %v", tt.stars, got, err, tt.want, tt.err)
			}
		})
	}
}
