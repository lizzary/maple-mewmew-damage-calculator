package dummy

import (
	"maple/combat"
	"math"
)

// 角斗蜥 (400069) and 汐变圜影Ⅶ 柯瑞夏 (400122) share these template_value attributes.
const (
	BreakDurationMS = 11_000 // 219 WP_BREAK_TIME
	RecoveryMS      = 1_000  // 220 WP_BREAK_END_TIME, standing up without vulnerability
	// enemy.breakPoint (万分比), shared by 400069 and 400122. The earlier
	// kinsAtkPoint opens a different, timed opportunity and cannot finish the bar.
	JointStrikeThreshold = 2750
)

type anchor struct {
	level                  int
	hp, defense, toughness float64
}

// The level-85 anchor is the HP of 汐变图影 VII 柯瑞夏 from the requirements.
var anchors = [...]anchor{
	{1, 5140, 580, 7000}, {10, 23312, 632, 7000}, {20, 45216, 690, 7000},
	{30, 77472, 747, 7000}, {40, 109492, 805, 8857}, {50, 266208, 862, 10714},
	{60, 489664, 920, 12571}, {70, 1081188, 977, 14429}, {80, 1654192, 1035, 16286},
	{85, 2511764, 1063, 17214}, {90, 3046376, 1092, 18143}, {100, 4853364, 1150, 20000},
}

// The source gives checkpoints. Linearly interpolate intermediate levels and
// round each stat to the nearest integer, preserving every published checkpoint.
func panel(level int) (combat.Stats, float64) {
	for i := 1; i < len(anchors); i++ {
		lo, hi := anchors[i-1], anchors[i]
		if level > hi.level {
			continue
		}
		weight := float64(level-lo.level) / float64(hi.level-lo.level)
		lerp := func(a, b float64) float64 { return math.Round(a + (b-a)*weight) }
		return combat.Stats{HP: lerp(lo.hp, hi.hp), Defense: lerp(lo.defense, hi.defense), Attack: combat.Missing,
			CritRate: combat.Missing, CritDamage: combat.Missing, Overlimit: combat.Missing}, lerp(lo.toughness, hi.toughness)
	}
	panic("dummy panel level out of range")
}

// Level is one row of the interpolated training-dummy table.
type Level struct {
	Level     int     `json:"level"`
	HP        float64 `json:"hp"`
	Defense   float64 `json:"defense"`
	Toughness float64 `json:"toughness"`
}

// Levels lists the panel used for every selectable dummy level, 1 to 100.
func Levels() []Level {
	rows := make([]Level, 0, 100)
	for level := 1; level <= 100; level++ {
		stats, toughness := panel(level)
		rows = append(rows, Level{level, stats.HP, stats.Defense, toughness})
	}
	return rows
}
