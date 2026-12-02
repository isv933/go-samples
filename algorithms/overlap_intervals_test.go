package algorithms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOverlapIntervalsOverlap(t *testing.T) {
	tests := []struct {
		name      string
		intervals []Interval
		points    []int
		expected  []Interval
	}{
		{
			name:      "base case",
			intervals: []Interval{{0, 5}, {8, 9}},
			points:    []int{3, 4, 7, 9},
			expected:  []Interval{{0, 5}, {7, 7}, {8, 9}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			intervals := OverlapIntervals{}
			require.Equal(t, test.expected, intervals.Overlap(test.intervals, test.points))
		})
	}

}
