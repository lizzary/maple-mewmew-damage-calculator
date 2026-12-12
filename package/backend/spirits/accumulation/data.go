package accumulation

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10218, skill 1901100 (stars 1–5, in percent).
var attackPercentPerStack = []float64{3.2, 4, 4.8, 5.6, 6.4}

var Definition = public.Starred(combat.Gear{
	ID: "accumulation", Name: "点滴积累", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 66, Defense: 15, HP: 365, AttackBonus: 0.0308},
		10:  {Attack: 111, Defense: 25, HP: 610, AttackBonus: 0.0482},
		20:  {Attack: 160, Defense: 36, HP: 883, AttackBonus: 0.0656},
		30:  {Attack: 209, Defense: 47, HP: 1155, AttackBonus: 0.083},
		40:  {Attack: 259, Defense: 58, HP: 1427, AttackBonus: 0.1005},
		50:  {Attack: 308, Defense: 69, HP: 1699, AttackBonus: 0.1179},
		60:  {Attack: 358, Defense: 80, HP: 1971, AttackBonus: 0.1353},
		70:  {Attack: 407, Defense: 91, HP: 2243, AttackBonus: 0.1527},
		80:  {Attack: 456, Defense: 102, HP: 2516, AttackBonus: 0.1702},
		90:  {Attack: 506, Defense: 113, HP: 2788, AttackBonus: 0.1876},
		100: {Attack: 555, Defense: 124, HP: 3060, AttackBonus: 0.205},
	},
	Skills: map[string][]float64{
		"attackPercentPerStack": attackPercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
