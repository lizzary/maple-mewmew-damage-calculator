package tidalwave

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10237, skill 1901050 (stars 1–5, in percent).
var damagePercentPerStack = []float64{5, 6.25, 7.5, 8.75, 10}

var Definition = public.Starred(combat.Gear{
	ID: "tidalwave", Name: "碧水激浪", Rarity: "金色", Role: "爆发",
	Levels: map[int]combat.Stats{
		1:   {Attack: 72, Defense: 18, HP: 408, CritDamage: 0.0713},
		10:  {Attack: 120, Defense: 30, HP: 682, CritDamage: 0.1116},
		20:  {Attack: 174, Defense: 44, HP: 986, CritDamage: 0.152},
		30:  {Attack: 228, Defense: 57, HP: 1291, CritDamage: 0.1924},
		40:  {Attack: 282, Defense: 71, HP: 1595, CritDamage: 0.2328},
		50:  {Attack: 335, Defense: 84, HP: 1899, CritDamage: 0.2731},
		60:  {Attack: 389, Defense: 98, HP: 2203, CritDamage: 0.3135},
		70:  {Attack: 443, Defense: 111, HP: 2507, CritDamage: 0.3539},
		80:  {Attack: 497, Defense: 125, HP: 2812, CritDamage: 0.3943},
		90:  {Attack: 550, Defense: 138, HP: 3116, CritDamage: 0.4346},
		100: {Attack: 604, Defense: 152, HP: 3420, CritDamage: 0.475},
	},
	Skills: map[string][]float64{
		"damagePercentPerStack": damagePercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
