package deepclean

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	durationMS = 24000
)

// Soul essence 10255, skill 1901040 (stars 1–5, in percent).
var (
	breakPercent = []float64{9, 11.25, 13.5, 15.75, 18}
	critPercent  = []float64{12, 15, 18, 21, 24}
)

var Definition = public.Starred(combat.Gear{
	ID: "deepclean", Name: "彻底清理！", Role: "破坏", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 76, Defense: 18, HP: 443, BreakPower: 27},
		10:  {Attack: 127, Defense: 30, HP: 740, BreakPower: 42},
		20:  {Attack: 183, Defense: 43, HP: 1069, BreakPower: 58},
		30:  {Attack: 240, Defense: 56, HP: 1399, BreakPower: 73},
		40:  {Attack: 296, Defense: 69, HP: 1729, BreakPower: 88},
		50:  {Attack: 353, Defense: 82, HP: 2059, BreakPower: 104},
		60:  {Attack: 409, Defense: 95, HP: 2389, BreakPower: 119},
		70:  {Attack: 466, Defense: 109, HP: 2719, BreakPower: 134},
		80:  {Attack: 522, Defense: 122, HP: 3048, BreakPower: 149},
		90:  {Attack: 579, Defense: 135, HP: 3378, BreakPower: 165},
		100: {Attack: 635, Defense: 148, HP: 3708, BreakPower: 180},
	},
	Skills: map[string][]float64{
		"breakPercent": breakPercent,
		"critPercent":  critPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
