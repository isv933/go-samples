package algorithms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJoinContinuousIntervals(t *testing.T) {
	tests := []struct {
		name      string
		intervals []Interval
		points    []int
		expected  []Interval
	}{
		{
			name:      "two intervals",
			intervals: []Interval{{0, 5}, {8, 9}},
			points:    []int{3, 4, 7, 9},
			expected:  []Interval{{0, 5}, {7, 7}, {8, 9}},
		},
		{
			name:      "one and two single intervals",
			intervals: []Interval{{0, 5}, {12, 17}},
			points:    []int{0, 5, 6, 8, 18},
			expected:  []Interval{{0, 6}, {8, 8}, {12, 18}},
		},
		{
			name:      "not overlap intervals",
			intervals: []Interval{{0, 1}},
			points:    []int{5},
			expected:  []Interval{{5, 5}},
		},
		{
			name:      "equal first start",
			intervals: []Interval{{0, 1}, {10, 11}},
			points:    []int{0},
			expected:  []Interval{{0, 1}},
		},
		{
			name:      "skip first interval",
			intervals: []Interval{{0, 1}, {10, 11}},
			points:    []int{9},
			expected:  []Interval{{9, 9}},
		},
		{
			name:      "skip first join second and single",
			intervals: []Interval{{0, 1}, {11, 12}},
			points:    []int{10, 20},
			expected:  []Interval{{10, 10}, {20, 20}},
		},
		{
			name:      "skip two intervals join second and single",
			intervals: []Interval{{0, 1}, {2, 3}, {11, 12}},
			points:    []int{10, 20},
			expected:  []Interval{{10, 10}, {20, 20}},
		},
		{
			name:      "skip single points",
			intervals: []Interval{{0, 1}, {2, 3}},
			points:    []int{10, 11, 12},
			expected:  []Interval{{10, 12}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			intervals := JoinContinuousIntervals{}
			require.Equal(t, test.expected, intervals.Join(test.intervals, test.points))
		})
	}

}
