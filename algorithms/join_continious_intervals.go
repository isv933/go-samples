/*
   На вход подается массив непересекающихся интервалов, в каждом интервале массива start<=end и массив точек.
	Необходимо вернуть интервалы, где заданные точки лежат либо внутри входных интервалов, либо при присоединении
   	к границе интервала, образуют непрерывный диапазон. Диапазон объединяется с точкой, если: start-1 <= point <= end+1.
    Если точка не входит ни в один интервал, то она сама по себе образует интервал.
    Интервалы, не связанные ни с одной точкой, в результат не попадают; каждая точка присутствует в результате
    внутри объединённого диапазона или как отдельный интервал [point-point].
    Примеры:
    Intervals: [0-5] [8-9] [12-13] points: 4,7,10,20 -> [0-5], [7-10], [20-20]
*/

package algorithms

import (
	"slices"
)

type JoinContinuousIntervals struct {
}

func (o *JoinContinuousIntervals) Join(intervals []Interval, points []int) []Interval {
	if len(points) == 0 {
		return []Interval{}
	}

	intervals = slices.Clone(intervals)
	points = slices.Clone(points)
	slices.SortFunc(intervals, func(i, j Interval) int {
		return i.start - j.start
	})

	slices.SortFunc(points, func(i, j int) int {
		return i - j
	})

	var result []Interval
	current := &Interval{start: points[0], stop: points[0]}

	for left, right := 0, 1; left < len(intervals) || right < len(points); {
		var point *int
		var interval *Interval

		if right < len(points) {
			point = &points[right]
		}

		if left < len(intervals) {
			interval = &intervals[left]
		}

		if point != nil && *point >= current.start && *point <= current.stop+1 {
			current.stop = max(current.stop, *point)
			right++
		} else if interval != nil && max(interval.start, current.start) <= min(interval.stop, current.stop) {
			current.start = min(current.start, interval.start)
			current.stop = max(current.stop, interval.stop)
			left++
		} else if interval != nil && interval.stop < current.start {
			left++
		} else if interval != nil && point == nil && interval.start > current.stop {
			left++
		} else if point != nil && *point > current.stop+1 {
			result = append(result, *current)
			current = &Interval{start: *point, stop: *point}
			right++
		}
	}

	if current != nil {
		result = append(result, *current)
	}

	return result
}
