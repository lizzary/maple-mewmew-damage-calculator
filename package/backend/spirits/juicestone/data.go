package juicestone

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10001, skill 1900480 (stars 1–5, in percent).
var breakEfficiencyPercent = []float64{12, 15, 18, 21, 24}

var Definition = public.Starred(combat.Gear{
	ID: "juicestone", Name: "汁石就是力量", Rarity: "紫色", Role: "破坏",
	Levels: map[int]combat.Stats{
		1:   {Attack: 57, Defense: 16, HP: 309, BreakPower: 20},
		10:  {Attack: 95, Defense: 27, HP: 517, BreakPower: 32},
		20:  {Attack: 138, Defense: 38, HP: 748, BreakPower: 43},
		30:  {Attack: 180, Defense: 50, HP: 978, BreakPower: 55},
		40:  {Attack: 222, Defense: 62, HP: 1209, BreakPower: 66},
		50:  {Attack: 265, Defense: 74, HP: 1439, BreakPower: 78},
		60:  {Attack: 307, Defense: 86, HP: 1670, BreakPower: 89},
		70:  {Attack: 350, Defense: 98, HP: 1900, BreakPower: 101},
		80:  {Attack: 392, Defense: 109, HP: 2131, BreakPower: 112},
		90:  {Attack: 435, Defense: 121, HP: 2361, BreakPower: 124},
		100: {Attack: 477, Defense: 133, HP: 2592, BreakPower: 135},
	},
	Skills: map[string][]float64{
		"breakEfficiencyPercent": breakEfficiencyPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
