package desserttime

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	guardIntervalMS = 100 // 19003201.triggerInv
	windIntervalMS  = 100 // 19003202.triggerInv
	guardWindowMS   = 5000
)

// Soul essence 10095, skill 1900320 (stars 1–5, in percent).
var teamAttackPercent = []float64{10, 12.5, 15, 17.5, 20}

var Definition = public.Starred(combat.Gear{
	ID: "desserttime", Name: "甜点时光", Rarity: "紫色", Role: "增幅",
	Levels: map[int]combat.Stats{
		1:   {Attack: 59, Defense: 14, HP: 309, AttackBonus: 0.027},
		10:  {Attack: 98, Defense: 24, HP: 517, AttackBonus: 0.0423},
		20:  {Attack: 142, Defense: 35, HP: 748, AttackBonus: 0.0576},
		30:  {Attack: 186, Defense: 45, HP: 978, AttackBonus: 0.0729},
		40:  {Attack: 229, Defense: 56, HP: 1209, AttackBonus: 0.0882},
		50:  {Attack: 273, Defense: 67, HP: 1439, AttackBonus: 0.1035},
		60:  {Attack: 317, Defense: 77, HP: 1670, AttackBonus: 0.1188},
		70:  {Attack: 361, Defense: 88, HP: 1900, AttackBonus: 0.1341},
		80:  {Attack: 404, Defense: 99, HP: 2131, AttackBonus: 0.1494},
		90:  {Attack: 448, Defense: 109, HP: 2361, AttackBonus: 0.1647},
		100: {Attack: 492, Defense: 120, HP: 2592, AttackBonus: 0.18},
	},
	Skills: map[string][]float64{
		"teamAttackPercent": teamAttackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
