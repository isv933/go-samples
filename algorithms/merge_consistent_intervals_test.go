package algorithms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMergeConsistentIntervals(t *testing.T) {
	tests := []struct {
		name   string
		input  []int
		result string
	}{
		{
			name:   "empty",
			input:  []int{},
			result: "",
		},
		{
			name:   "single",
			input:  []int{1},
			result: "1",
		},
		{
			name:   "one interval",
			input:  []int{1, 2, 3, 4},
			result: "1-4",
		},
		{
			name:   "one interval and single first",
			input:  []int{1, 3, 4},
			result: "1,3-4",
		},
		{
			name:   "one interval and single last",
			input:  []int{1, 2, 3, 5},
			result: "1-3,5",
		},
		{
			name:   "two intervals",
			input:  []int{1, 2, 3, 5, 6, 7},
			result: "1-3,5-7",
		},

		{
			name:   "two intervals and single between and last",
			input:  []int{1, 2, 3, 6, 8, 9, 11},
			result: "1-3,6,8-9,11",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.result, MergeConsistentIntervals{}.Merge(test.input))
		})
	}

}
