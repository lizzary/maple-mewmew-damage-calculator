package chargetime

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	breakDurationMS  = 6000
	damageDurationMS = 24000
)

// Soul essence 10147, skill 1900110 (stars 1–5, in percent).
var (
	heavyBreakPercent  = []float64{18, 22.5, 27, 31.5, 36}
	heavyDamagePercent = []float64{14, 17.5, 21, 24.5, 28}
)

var Definition = public.Starred(combat.Gear{
	ID: "chargetime", Name: "充能时间", Role: "破坏", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 76, Defense: 19, HP: 430, BreakPower: 27},
		10:  {Attack: 127, Defense: 32, HP: 718, BreakPower: 42},
		20:  {Attack: 183, Defense: 46, HP: 1038, BreakPower: 58},
		30:  {Attack: 240, Defense: 60, HP: 1358, BreakPower: 73},
		40:  {Attack: 296, Defense: 75, HP: 1679, BreakPower: 88},
		50:  {Attack: 353, Defense: 89, HP: 1999, BreakPower: 104},
		60:  {Attack: 409, Defense: 103, HP: 2319, BreakPower: 119},
		70:  {Attack: 466, Defense: 117, HP: 2639, BreakPower: 134},
		80:  {Attack: 522, Defense: 132, HP: 2960, BreakPower: 149},
		90:  {Attack: 579, Defense: 146, HP: 3280, BreakPower: 165},
		100: {Attack: 635, Defense: 160, HP: 3600, BreakPower: 180},
	},
	Skills: map[string][]float64{
		"heavyBreakPercent":  heavyBreakPercent,
		"heavyDamagePercent": heavyDamagePercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
