package climbingcub

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10170, skill 1900740 (stars 1–5, in percent).
var attackPercent = []float64{10, 12.5, 15, 17.5, 20}

var Definition = public.Starred(combat.Gear{
	ID: "climbingcub", Name: "攀高的幼崽", Rarity: "紫色", Role: "赋予",
	Levels: map[int]combat.Stats{
		1:   {Attack: 59, Defense: 13, HP: 322, DefenseBonus: 0.027},
		10:  {Attack: 98, Defense: 22, HP: 539, DefenseBonus: 0.0423},
		20:  {Attack: 142, Defense: 31, HP: 779, DefenseBonus: 0.0576},
		30:  {Attack: 186, Defense: 41, HP: 1019, DefenseBonus: 0.0729},
		40:  {Attack: 229, Defense: 50, HP: 1259, DefenseBonus: 0.0882},
		50:  {Attack: 273, Defense: 60, HP: 1499, DefenseBonus: 0.1035},
		60:  {Attack: 317, Defense: 70, HP: 1739, DefenseBonus: 0.1188},
		70:  {Attack: 361, Defense: 79, HP: 1980, DefenseBonus: 0.1341},
		80:  {Attack: 404, Defense: 89, HP: 2220, DefenseBonus: 0.1494},
		90:  {Attack: 448, Defense: 98, HP: 2460, DefenseBonus: 0.1647},
		100: {Attack: 492, Defense: 108, HP: 2700, DefenseBonus: 0.18},
	},
	Skills: map[string][]float64{
		"attackPercent": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
