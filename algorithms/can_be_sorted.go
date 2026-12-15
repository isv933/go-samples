package algorithms

/*
4,2,5
4,5,7,6,2,8,34
2,10,20,21,27,28,30,3
*/
func CanBeSorted(input []int) bool {
	if len(input) < 2 {

	}

	prevMaxVal, curMaxVal := input[0], input[0]
	prevParity := parity(prevMaxVal)

	for i := 1; i < len(input); i++ {
		cur := input[i]
		prev := input[i-1]

		if parity(cur) != parity(prev) {
			prevMaxVal = curMaxVal
			curMaxVal = cur
			prevParity = parity(prev)
		} else {
			curMaxVal = max(curMaxVal, cur)
		}

		if cur < prevMaxVal && parity(cur) != prevParity {
			return false
		}
	}

	return true
}

func parity(item int) bool {
	return (item & 1) == 1
}
