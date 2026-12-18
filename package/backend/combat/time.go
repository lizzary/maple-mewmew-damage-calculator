package combat

import (
	"cmp"
	"fmt"
	"slices"
)

// Clock selects the timer for a deadline. Replay timestamps always use GlobalClock.
type Clock uint8

const (
	GlobalClock  Clock = iota
	DungeonClock       // DPS denominator
	BattleClock        // skill cooldowns and natural energy regeneration
	EffectClock        // effects, periodic triggers and target recovery
	ClockCount
)

// TimeStop holds pairs of start/end offsets in global milliseconds from cast start.
// Use StopMS(1200) for a single cut-in or TimeStop{{0, 500}, {900, 1600}} for two.
type TimeStop [][2]int

// StopMS places the entire stop at the beginning of the action.
func StopMS(ms int) TimeStop {
	if ms == 0 {
		return nil
	}
	return TimeStop{{0, ms}}
}

// Windows clips and unions the intervals, leaving shared card data untouched.
func (stop TimeStop) Windows(durationMS int) (TimeStop, error) {
	if durationMS < 0 {
		return nil, fmt.Errorf("动作时长不能为负")
	}
	windows := slices.Clone(stop)
	for i, pair := range windows {
		if pair[0] < 0 || pair[1] < pair[0] {
			return nil, fmt.Errorf("无效时停区间 [%d, %d] 毫秒", pair[0], pair[1])
		}
		windows[i][1] = min(pair[1], durationMS)
	}
	slices.SortFunc(windows, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	merged := windows[:0]
	for _, pair := range windows {
		if pair[0] >= pair[1] {
			continue
		}
		if n := len(merged); n > 0 && pair[0] <= merged[n-1][1] {
			merged[n-1][1] = max(merged[n-1][1], pair[1])
		} else {
			merged = append(merged, pair)
		}
	}
	return merged, nil
}
