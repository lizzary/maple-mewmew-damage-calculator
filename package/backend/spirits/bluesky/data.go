package bluesky

import (
	"maple/combat"
	"maple/spirits/public"
)

const stackIntervalMS = 100 // 19001907.triggerInv

// Soul essence 10076, skill 1900190 (stars 1–5, in percent).
var (
	breakEfficiencyPercentPerStack = []float64{10, 12.5, 15, 17.5, 20}
	teamAttackPercent              = []float64{10, 12.5, 15, 17.5, 20}
)

var Definition = public.Starred(combat.Gear{
	ID: "bluesky", Name: "碧空之下", Role: "破坏", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {HP: 443, Attack: 76, Defense: 18, BreakPower: 27},
		10:  {HP: 740, Attack: 127, Defense: 30, BreakPower: 42},
		20:  {HP: 1069, Attack: 183, Defense: 43, BreakPower: 58},
		30:  {HP: 1399, Attack: 240, Defense: 56, BreakPower: 73},
		40:  {HP: 1729, Attack: 296, Defense: 69, BreakPower: 88},
		50:  {HP: 2059, Attack: 353, Defense: 82, BreakPower: 104},
		60:  {HP: 2389, Attack: 409, Defense: 95, BreakPower: 119},
		70:  {HP: 2719, Attack: 466, Defense: 109, BreakPower: 134},
		80:  {HP: 3048, Attack: 522, Defense: 122, BreakPower: 149},
		90:  {HP: 3378, Attack: 579, Defense: 135, BreakPower: 165},
		100: {HP: 3708, Attack: 635, Defense: 148, BreakPower: 180},
	},
	Skills: map[string][]float64{
		"breakEfficiencyPercentPerStack": breakEfficiencyPercentPerStack,
		"teamAttackPercent":              teamAttackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
