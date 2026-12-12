package wreckingking

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10238, skill 1901060 (stars 1–5, in percent).
var teamAttackPercent = []float64{15, 18.75, 22.5, 26.25, 30}

var Definition = public.Starred(combat.Gear{
	ID: "wreckingking", Name: "破坏大王", Rarity: "金色", Role: "破坏",
	Levels: map[int]combat.Stats{
		1:   {Attack: 72, Defense: 18, HP: 408, BreakPower: 26},
		10:  {Attack: 120, Defense: 30, HP: 682, BreakPower: 40},
		20:  {Attack: 174, Defense: 44, HP: 986, BreakPower: 55},
		30:  {Attack: 228, Defense: 57, HP: 1291, BreakPower: 69},
		40:  {Attack: 282, Defense: 71, HP: 1595, BreakPower: 84},
		50:  {Attack: 335, Defense: 84, HP: 1899, BreakPower: 98},
		60:  {Attack: 389, Defense: 98, HP: 2203, BreakPower: 113},
		70:  {Attack: 443, Defense: 111, HP: 2507, BreakPower: 127},
		80:  {Attack: 497, Defense: 125, HP: 2812, BreakPower: 142},
		90:  {Attack: 550, Defense: 138, HP: 3116, BreakPower: 156},
		100: {Attack: 604, Defense: 152, HP: 3420, BreakPower: 171},
	},
	Skills: map[string][]float64{
		"teamAttackPercent": teamAttackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
