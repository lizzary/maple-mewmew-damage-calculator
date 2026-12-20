package timeline

import (
	"slices"
	"sort"
)

// Pause is a plateau on a timer. Both global endpoints map to ElapsedMS.
type Pause struct {
	StartMS   int `json:"startMs"`
	EndMS     int `json:"endMs"`
	ElapsedMS int `json:"elapsedMs"`
}

// TimeStops is ordered by global time. ElapsedMS indexes the cumulative
// deduction, so projecting a point never requires scanning previous casts.
type TimeStops []Pause

// A companion may have registered future pauses before the lead starts a
// move. Merge the intersecting range and re-project the affected suffix.
func (stops *TimeStops) add(start, end int) {
	if end <= start {
		return
	}
	v := *stops
	i := sort.Search(len(v), func(i int) bool { return v[i].EndMS >= start })
	j := i
	for j < len(v) && v[j].StartMS <= end {
		start = min(start, v[j].StartMS)
		end = max(end, v[j].EndMS)
		j++
	}
	v = slices.Replace(v, i, j, Pause{StartMS: start, EndMS: end})
	for ; i < len(v); i++ {
		v[i].ElapsedMS = v[i].StartMS
		if i > 0 {
			v[i].ElapsedMS -= v[i-1].EndMS - v[i-1].ElapsedMS
		}
	}
	*stops = v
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
