package nightowl

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10241, skill 1901090 (stars 1–5, in percent).
var critPercentPerStack = []float64{3, 3.75, 4.5, 5.25, 6}

var Definition = public.Starred(combat.Gear{
	ID: "nightowl", Name: "夜栖鸮语", Rarity: "金色", Role: "增幅",
	Levels: map[int]combat.Stats{
		1:   {Attack: 72, Defense: 18, HP: 408, AttackBonus: 0.0342},
		10:  {Attack: 120, Defense: 30, HP: 682, AttackBonus: 0.0536},
		20:  {Attack: 174, Defense: 44, HP: 986, AttackBonus: 0.073},
		30:  {Attack: 228, Defense: 57, HP: 1291, AttackBonus: 0.0923},
		40:  {Attack: 282, Defense: 71, HP: 1595, AttackBonus: 0.1117},
		50:  {Attack: 335, Defense: 84, HP: 1899, AttackBonus: 0.1311},
		60:  {Attack: 389, Defense: 98, HP: 2203, AttackBonus: 0.1505},
		70:  {Attack: 443, Defense: 111, HP: 2507, AttackBonus: 0.1699},
		80:  {Attack: 497, Defense: 125, HP: 2812, AttackBonus: 0.1892},
		90:  {Attack: 550, Defense: 138, HP: 3116, AttackBonus: 0.2086},
		100: {Attack: 604, Defense: 152, HP: 3420, AttackBonus: 0.228},
	},
	Skills: map[string][]float64{
		"critPercentPerStack": critPercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
