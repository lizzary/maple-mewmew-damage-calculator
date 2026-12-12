package starwill

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10253, skill 1901020 (stars 1–5, in energy points).
var energy = []float64{1.6, 2, 2.4, 2.8, 3.2}

var Definition = public.Starred(combat.Gear{
	ID: "starwill", Name: "星之意志", Rarity: "紫色", Role: "增幅",
	Levels: map[int]combat.Stats{
		1:   {Attack: 57, Defense: 12, HP: 288, AttackBonus: 0.0252},
		10:  {Attack: 95, Defense: 20, HP: 481, AttackBonus: 0.0395},
		20:  {Attack: 137, Defense: 29, HP: 696, AttackBonus: 0.0538},
		30:  {Attack: 179, Defense: 38, HP: 910, AttackBonus: 0.068},
		40:  {Attack: 221, Defense: 47, HP: 1125, AttackBonus: 0.0823},
		50:  {Attack: 264, Defense: 56, HP: 1339, AttackBonus: 0.0966},
		60:  {Attack: 306, Defense: 64, HP: 1554, AttackBonus: 0.1109},
		70:  {Attack: 348, Defense: 73, HP: 1768, AttackBonus: 0.1252},
		80:  {Attack: 390, Defense: 82, HP: 1983, AttackBonus: 0.1394},
		90:  {Attack: 433, Defense: 91, HP: 2197, AttackBonus: 0.1537},
		100: {Attack: 475, Defense: 100, HP: 2412, AttackBonus: 0.168},
	},
	Skills: map[string][]float64{
		"energy": energy,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
