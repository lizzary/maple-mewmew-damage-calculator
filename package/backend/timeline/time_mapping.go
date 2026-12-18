package timeline

import "sort"

// Pause is a plateau on a timer. Both global endpoints map to ElapsedMS.
type Pause struct {
	StartMS   int `json:"startMs"`
	EndMS     int `json:"endMs"`
	ElapsedMS int `json:"elapsedMs"`
}

// TimeStops is ordered by global time. ElapsedMS indexes the cumulative
// deduction, so projecting a point never requires scanning previous casts.
type TimeStops []Pause

// add receives normalized windows in execution order. Consecutive actions
// can touch, in which case their cut-ins form a single plateau.
func (stops *TimeStops) add(start, end int) {
	elapsed := start
	if n := len(*stops); n > 0 {
		last := &(*stops)[n-1]
		if start <= last.EndMS {
			last.EndMS = max(last.EndMS, end)
			return
		}
		elapsed -= last.EndMS - last.ElapsedMS
	}
	*stops = append(*stops, Pause{StartMS: start, EndMS: end, ElapsedMS: elapsed})
}

// At maps a global timestamp, including a point inside a stop, to timer time.
func (stops TimeStops) At(globalMS int) int {
	i := sort.Search(len(stops), func(i int) bool { return stops[i].StartMS > globalMS })
	if i == 0 {
		return globalMS
	}
	p := stops[i-1]
	return p.ElapsedMS + max(0, globalMS-p.EndMS)
}

// deadline returns the first global instant when the timer reaches elapsedMS.
// A deadline reached at the start of a pause fires before the pause.
func (stops TimeStops) deadline(elapsedMS int) int {
	i := sort.Search(len(stops), func(i int) bool { return stops[i].ElapsedMS >= elapsedMS })
	if i == 0 {
		return elapsedMS
	}
	p := stops[i-1]
	return p.EndMS + (elapsedMS - p.ElapsedMS)
}
