/*
   На вход подается массив непересекающихся интервалов, в каждом интервале массива start<=end и массив точек.
	Необходимо вернуть интервалы, где заданные точки лежат либо внутри входных интервалов, либо при присоединении
   	к границе интервала, образуют непрерывный диапазон. Диапазон объединяется с точкой, если: start-1 <= point <= end+1.
    Если точка не входит ни в один интервал, то она сама по себе образует интервал.
    Интервалы, не связанные ни с одной точкой, в результат не попадают; каждая точка присутствует в результате
    внутри объединённого диапазона или как отдельный интервал [point-point].
    Примеры:
    Intervals: [0-5] [8-9] [12-13] points: 4,7,10,20 -> [0-5], [7], [20-20]
*/

package algorithms

import (
	"slices"
)

type OverlapIntervalsWithPoints struct {
}

func (o *OverlapIntervalsWithPoints) Overlap(intervals []Interval, points []int) []Interval {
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

	for left, right := 0, 0; left < len(intervals) || right < len(points); {

		var point *int
		if right < len(points) {
			point = &points[right]
		}

		if point == nil || (left < len(intervals) &&
			*point >= intervals[left].start) {
			interval := intervals[left]
			var (
				nextInterval *Interval
				maxStop      int
			)

			if left+1 < len(intervals) {
				nextInterval = &intervals[left+1]
			}

			if nextInterval != nil && point != nil && nextInterval.start == *point {
				maxStop = interval.stop
			} else {
				maxStop = interval.stop + 1
			}

			if point != nil && (*point <= maxStop) {
				if current.start >= interval.start && current.stop <= maxStop {
					current.start = interval.start
					current.stop = interval.stop
				} else {
					result = append(result, Interval{start: current.start, stop: current.stop})
					current = &Interval{start: interval.start, stop: interval.stop}
				}
			}
			left++
		} else {
			if current.stop+1 >= *point {
				current.stop = max(current.stop, *point)
			} else {
				result = append(result, Interval{start: current.start, stop: current.stop})
				current = &Interval{start: *point, stop: *point}
			}
			right++
		}

	}

	result = append(result, Interval{start: current.start, stop: current.stop})

	return result
}
