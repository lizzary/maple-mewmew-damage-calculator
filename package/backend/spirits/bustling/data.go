package bustling

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10196, skill 1900790 (stars 1–5, in percent).
var attackPercentPerElement = []float64{3.2, 4, 4.8, 5.6, 6.4}

var Definition = public.Starred(combat.Gear{
	ID: "bustling", Name: "热火朝天", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 64, Defense: 16, HP: 365, AttackBonus: 0.0308},
		10:  {Attack: 108, Defense: 27, HP: 610, AttackBonus: 0.0482},
		20:  {Attack: 156, Defense: 39, HP: 883, AttackBonus: 0.0656},
		30:  {Attack: 204, Defense: 51, HP: 1155, AttackBonus: 0.083},
		40:  {Attack: 252, Defense: 63, HP: 1427, AttackBonus: 0.1005},
		50:  {Attack: 300, Defense: 76, HP: 1699, AttackBonus: 0.1179},
		60:  {Attack: 348, Defense: 88, HP: 1971, AttackBonus: 0.1353},
		70:  {Attack: 396, Defense: 100, HP: 2243, AttackBonus: 0.1527},
		80:  {Attack: 444, Defense: 112, HP: 2516, AttackBonus: 0.1702},
		90:  {Attack: 492, Defense: 124, HP: 2788, AttackBonus: 0.1876},
		100: {Attack: 540, Defense: 136, HP: 3060, AttackBonus: 0.205},
	},
	Skills: map[string][]float64{
		"attackPercentPerElement": attackPercentPerElement,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
