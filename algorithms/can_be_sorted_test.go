package algorithms

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCanBeSorted(t *testing.T) {
	tests := []struct {
		name   string
		input  []int
		result bool
	}{
		{
			name:   "base",
			input:  []int{2, 6, 4, 7, 8, 11},
			result: true,
		},
		{
			name:   "even odd",
			input:  []int{1, 2, 6, 11, 7},
			result: true,
		},
		{
			name:   "from even to odd",
			input:  []int{1, 2, 6, 11, 7, 12, 13, 18, 21, 19, 24},
			result: true,
		},
		{
			name:   "even odd at and",
			input:  []int{1, 2, 6, 11, 7, 3},
			result: false,
		},

		{
			name:   "even after odd",
			input:  []int{1, 2, 6, 11, 7, 12, 8},
			result: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.result, CanBeSorted(test.input))
		})
	}

}
