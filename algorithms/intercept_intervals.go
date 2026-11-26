//
// Пересечение массивов интервалов слева и справа.
// Даны два массива интервалов, границы внутри массива не перекрываются.
// Нужно вернуть пересечение массивов. Пересечения нулевой длины не включаются.
// Порядок интервалов во входных массивах произвольный: массивы сортируются внутри.
// Считаем, что на вход подаются данные, соответствующие описанию.
//
// Пример: [[1,4], [5,7]] и [2,5], [6,7] => [2,4], [6,7]
//

package algorithms

import (
	"cmp"
	"slices"
)

type InterceptIntervals struct {
}

func (_ InterceptIntervals) InterceptIntervals(leftIntervals []Interval, rightIntervals []Interval) []Interval {

	leftIntervals = slices.Clone(leftIntervals)
	rightIntervals = slices.Clone(rightIntervals)

	sortFunc := func(a Interval, b Interval) int {
		return cmp.Compare(a.left, b.left)
	}

	slices.SortFunc(leftIntervals, sortFunc)
	slices.SortFunc(rightIntervals, sortFunc)
	i := 0
	j := 0

	result := make([]Interval, 0)

	for i < len(leftIntervals) && j < len(rightIntervals) {
		left := max(leftIntervals[i].left, rightIntervals[j].left)
		right := min(leftIntervals[i].right, rightIntervals[j].right)

		if left < right {
			result = append(result, Interval{left, right})
		}

		if leftIntervals[i].right < rightIntervals[j].right {
			i++
		} else if leftIntervals[i].right > rightIntervals[j].right {
			j++
		} else {
			i++
			j++
		}
	}

	return result
}
