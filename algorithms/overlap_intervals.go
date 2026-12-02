package algorithms

import (
	"slices"
)

type OverlapIntervals struct {
}

func (o *OverlapIntervals) Overlap(intervals []Interval, points []int) []Interval {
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

		if left < len(intervals) {
			switch {
			case current.stop >= intervals[left].start:
				current.stop = intervals[left].stop
				current.start = min(current.start, intervals[left].start)
				left++
				continue

			case current.start > intervals[left].stop:
				left++
				continue
			}
		}

		if points[right] >= current.start && points[right] <= current.stop {
			right++

		} else {
			result = append(result, Interval{start: current.start, stop: current.stop})
			current = &Interval{start: points[right], stop: points[right]}
			right++
		}
	}

	if current != nil {
		result = append(result, *current)
	}

	return result
}
