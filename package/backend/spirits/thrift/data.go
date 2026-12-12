package thrift

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10248, skill 1900940 (stars 1–5, in percent).
var earthDamagePerStack = []float64{3.2, 4, 4.8, 5.6, 6.4}

var Definition = public.Starred(combat.Gear{
	ID: "thrift", Name: "精打细算", Rarity: "紫色", Role: "爆发",
	Levels: map[int]combat.Stats{
		1:   {Attack: 57, Defense: 14, HP: 322, AttackBonus: 0.027},
		10:  {Attack: 95, Defense: 24, HP: 539, AttackBonus: 0.0423},
		20:  {Attack: 138, Defense: 35, HP: 779, AttackBonus: 0.0576},
		30:  {Attack: 180, Defense: 45, HP: 1019, AttackBonus: 0.0729},
		40:  {Attack: 222, Defense: 56, HP: 1259, AttackBonus: 0.0882},
		50:  {Attack: 265, Defense: 67, HP: 1499, AttackBonus: 0.1035},
		60:  {Attack: 307, Defense: 77, HP: 1739, AttackBonus: 0.1188},
		70:  {Attack: 350, Defense: 88, HP: 1980, AttackBonus: 0.1341},
		80:  {Attack: 392, Defense: 99, HP: 2220, AttackBonus: 0.1494},
		90:  {Attack: 435, Defense: 109, HP: 2460, AttackBonus: 0.1647},
		100: {Attack: 477, Defense: 120, HP: 2700, AttackBonus: 0.18},
	},
	Skills: map[string][]float64{
		"earthDamagePerStack": earthDamagePerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
