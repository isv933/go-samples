package algorithms

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInterceptIntervals(t *testing.T) {

	tests := []struct {
		name   string
		left   []Interval
		right  []Interval
		result []Interval
	}{
		{
			name:   "intercept empty both",
			left:   []Interval{},
			right:  []Interval{},
			result: []Interval{},
		},
		{
			name:   "intercept empty",
			left:   []Interval{},
			right:  []Interval{{start: 6, stop: 7}, {start: 13, stop: 15}},
			result: []Interval{},
		},
		{
			name:   "intercept zero",
			left:   []Interval{{start: 1, stop: 5}, {start: 10, stop: 12}},
			right:  []Interval{{start: 6, stop: 7}, {start: 13, stop: 15}},
			result: []Interval{},
		},
		{
			name:   "intercept one",
			left:   []Interval{{start: 1, stop: 5}},
			right:  []Interval{{start: 5, stop: 6}},
			result: []Interval{},
		},
		{
			name:   "intercept equal",
			left:   []Interval{{start: 1, stop: 3}},
			right:  []Interval{{start: 1, stop: 3}},
			result: []Interval{{1, 3}},
		},

		{
			name:   "intercept 2 intervals",
			left:   []Interval{{start: 1, stop: 5}, {start: 6, stop: 8}},
			right:  []Interval{{start: 2, stop: 3}, {start: 4, stop: 9}},
			result: []Interval{{start: 2, stop: 3}, {4, 5}, {start: 6, stop: 8}},
		},
		{
			name:   "intercept 1 left, two right",
			left:   []Interval{{start: 1, stop: 8}},
			right:  []Interval{{start: 2, stop: 3}, {start: 4, stop: 9}},
			result: []Interval{{start: 2, stop: 3}, {4, 8}},
		},
		{
			name:   "intercept second left",
			left:   []Interval{{start: 4, stop: 8}},
			right:  []Interval{{start: 1, stop: 3}, {start: 5, stop: 9}},
			result: []Interval{{5, 8}},
		},
		{
			name:   "left not empty, right empty",
			left:   []Interval{{start: 1, stop: 5}},
			right:  []Interval{},
			result: []Interval{},
		},
		{
			name:   "nil inputs",
			left:   nil,
			right:  nil,
			result: []Interval{},
		},
		{
			name:   "unsorted inputs",
			left:   []Interval{{start: 6, stop: 8}, {start: 1, stop: 5}},
			right:  []Interval{{start: 4, stop: 9}, {start: 2, stop: 3}},
			result: []Interval{{start: 2, stop: 3}, {start: 4, stop: 5}, {start: 6, stop: 8}},
		},
		{
			name:   "left contains right",
			left:   []Interval{{start: 1, stop: 10}},
			right:  []Interval{{start: 4, stop: 6}},
			result: []Interval{{start: 4, stop: 6}},
		},
		{
			name:   "right contains left",
			left:   []Interval{{start: 4, stop: 6}},
			right:  []Interval{{start: 1, stop: 10}},
			result: []Interval{{start: 4, stop: 6}},
		},
		{
			name:   "same right edges",
			left:   []Interval{{start: 1, stop: 5}, {start: 6, stop: 9}},
			right:  []Interval{{start: 2, stop: 5}, {start: 7, stop: 9}},
			result: []Interval{{start: 2, stop: 5}, {start: 7, stop: 9}},
		},
	}

	for _, s := range tests {
		t.Run(s.name, func(t *testing.T) {
			require.Equal(t, s.result, InterceptIntervals{}.InterceptIntervals(s.left, s.right))
		})
	}

}

func TestInterceptIntervalsDoesNotMutateInput(t *testing.T) {
	left := []Interval{{start: 6, stop: 8}, {start: 1, stop: 5}}
	right := []Interval{{start: 4, stop: 9}, {start: 2, stop: 3}}
	leftOriginal := slices.Clone(left)
	rightOriginal := slices.Clone(right)

	InterceptIntervals{}.InterceptIntervals(left, right)

	require.Equal(t, leftOriginal, left)
	require.Equal(t, rightOriginal, right)
}
