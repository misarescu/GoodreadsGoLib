// Package ratings holds the rating helpers the Goodreads services share.
package ratings

import (
	"errors"
	"math"
)

// MinStars and MaxStars bound a rating.
const (
	MinStars = 1
	MaxStars = 5
)

// ErrOutOfRange is returned for a rating outside MinStars..MaxStars.
var ErrOutOfRange = errors.New("rating out of range")

// Average returns the mean of the ratings rounded to one decimal, and 0 for
// none. A rating outside MinStars..MaxStars is an error.
func Average(stars []int) (float64, error) {
	if len(stars) == 0 {
		return 0, nil
	}
	sum := 0
	for _, s := range stars {
		if s < MinStars || s > MaxStars {
			return 0, ErrOutOfRange
		}
		sum += s
	}
	return math.Round(float64(sum)/float64(len(stars))*10) / 10, nil
}

// Histogram returns how many ratings each star value has: index 0 counts one
// star, index 4 counts five stars. A rating outside MinStars..MaxStars is an
// error.
func Histogram(stars []int) ([5]int, error) {
	var counts [MaxStars]int
	for _, s := range stars {
		if s < MinStars || s > MaxStars {
			return [5]int{}, ErrOutOfRange
		}
		counts[s-MinStars]++
	}
	return counts, nil
}
