package homecoming

import (
	"maple/combat"
	"maple/spirits/public"
)

const triggerIntervalMS = 17 // 19002001.triggerInv，同刻多段只计一次。

// Soul essence 10101, skill 1900200 (stars 1–5, in percent).
var breakEfficiencyPercentPerStack = []float64{3.4, 4.25, 5.1, 5.95, 6.8}

var Definition = public.Starred(combat.Gear{
	ID: "homecoming", Name: "归来", Rarity: "紫色", Role: "破坏",
	Levels: map[int]combat.Stats{
		1:   {Attack: 59, Defense: 13, HP: 322, BreakPower: 20},
		10:  {Attack: 98, Defense: 22, HP: 539, BreakPower: 32},
		20:  {Attack: 142, Defense: 31, HP: 779, BreakPower: 43},
		30:  {Attack: 186, Defense: 41, HP: 1019, BreakPower: 55},
		40:  {Attack: 229, Defense: 50, HP: 1259, BreakPower: 66},
		50:  {Attack: 273, Defense: 60, HP: 1499, BreakPower: 78},
		60:  {Attack: 317, Defense: 70, HP: 1739, BreakPower: 89},
		70:  {Attack: 361, Defense: 79, HP: 1980, BreakPower: 101},
		80:  {Attack: 404, Defense: 89, HP: 2220, BreakPower: 112},
		90:  {Attack: 448, Defense: 98, HP: 2460, BreakPower: 124},
		100: {Attack: 492, Defense: 108, HP: 2700, BreakPower: 135},
	},
	Skills: map[string][]float64{
		"breakEfficiencyPercentPerStack": breakEfficiencyPercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
