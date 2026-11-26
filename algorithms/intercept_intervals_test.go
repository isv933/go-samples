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
			right:  []Interval{{left: 6, right: 7}, {left: 13, right: 15}},
			result: []Interval{},
		},
		{
			name:   "intercept zero",
			left:   []Interval{{left: 1, right: 5}, {left: 10, right: 12}},
			right:  []Interval{{left: 6, right: 7}, {left: 13, right: 15}},
			result: []Interval{},
		},
		{
			name:   "intercept one",
			left:   []Interval{{left: 1, right: 5}},
			right:  []Interval{{left: 5, right: 6}},
			result: []Interval{},
		},
		{
			name:   "intercept equal",
			left:   []Interval{{left: 1, right: 3}},
			right:  []Interval{{left: 1, right: 3}},
			result: []Interval{{1, 3}},
		},

		{
			name:   "intercept 2 intervals",
			left:   []Interval{{left: 1, right: 5}, {left: 6, right: 8}},
			right:  []Interval{{left: 2, right: 3}, {left: 4, right: 9}},
			result: []Interval{{left: 2, right: 3}, {4, 5}, {left: 6, right: 8}},
		},
		{
			name:   "intercept 1 left, two right",
			left:   []Interval{{left: 1, right: 8}},
			right:  []Interval{{left: 2, right: 3}, {left: 4, right: 9}},
			result: []Interval{{left: 2, right: 3}, {4, 8}},
		},
		{
			name:   "intercept second left",
			left:   []Interval{{left: 4, right: 8}},
			right:  []Interval{{left: 1, right: 3}, {left: 5, right: 9}},
			result: []Interval{{5, 8}},
		},
		{
			name:   "left not empty, right empty",
			left:   []Interval{{left: 1, right: 5}},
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
			left:   []Interval{{left: 6, right: 8}, {left: 1, right: 5}},
			right:  []Interval{{left: 4, right: 9}, {left: 2, right: 3}},
			result: []Interval{{left: 2, right: 3}, {left: 4, right: 5}, {left: 6, right: 8}},
		},
		{
			name:   "left contains right",
			left:   []Interval{{left: 1, right: 10}},
			right:  []Interval{{left: 4, right: 6}},
			result: []Interval{{left: 4, right: 6}},
		},
		{
			name:   "right contains left",
			left:   []Interval{{left: 4, right: 6}},
			right:  []Interval{{left: 1, right: 10}},
			result: []Interval{{left: 4, right: 6}},
		},
		{
			name:   "same right edges",
			left:   []Interval{{left: 1, right: 5}, {left: 6, right: 9}},
			right:  []Interval{{left: 2, right: 5}, {left: 7, right: 9}},
			result: []Interval{{left: 2, right: 5}, {left: 7, right: 9}},
		},
	}

	for _, s := range tests {
		t.Run(s.name, func(t *testing.T) {
			require.Equal(t, s.result, InterceptIntervals{}.InterceptIntervals(s.left, s.right))
		})
	}

}

func TestInterceptIntervalsDoesNotMutateInput(t *testing.T) {
	left := []Interval{{left: 6, right: 8}, {left: 1, right: 5}}
	right := []Interval{{left: 4, right: 9}, {left: 2, right: 3}}
	leftOriginal := slices.Clone(left)
	rightOriginal := slices.Clone(right)

	InterceptIntervals{}.InterceptIntervals(left, right)

	require.Equal(t, leftOriginal, left)
	require.Equal(t, rightOriginal, right)
}
