/*
1,2,3,5,6,8,10,11 -> "1-3","5-6",8,10-11
1,5,6,10 -> 1, 5-6,10
*/

package algorithms

import (
	"slices"
	"strings"
)

import "fmt"

type MergeConsistentIntervals struct{}

func (m MergeConsistentIntervals) Merge(input []int) string {
	var result strings.Builder
	left := 0
	right := 0

	input = slices.Clone(input)
	slices.Sort(input)

	if len(input) == 0 {
		return ""
	}

	for i := 1; i < len(input); i++ {

		if input[i] != input[i-1]+1 {
			result.WriteString(m.merge(input, left, right))
			result.WriteRune(',')
			left, right = i, i
		} else {
			right++
		}
	}

	result.WriteString(m.merge(input, left, right))

	return result.String()
}

func (MergeConsistentIntervals) merge(input []int, left, right int) string {
	switch {
	case right-left > 0:
		return fmt.Sprintf("%d-%d", input[left], input[right])
	default:
		return fmt.Sprintf("%d", input[left])
	}

}
