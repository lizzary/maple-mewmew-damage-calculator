package tugofwar

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10222, skill 1901180 (stars 1–5, in percent).
var attackPercent = []float64{9, 11.25, 13.5, 15.75, 18}

var Definition = public.Starred(combat.Gear{
	ID: "tugofwar", Name: "拉锯！战！", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 55, Defense: 13, HP: 288, AttackBonus: 0.0252},
		10:  {Attack: 92, Defense: 22, HP: 481, AttackBonus: 0.0395},
		20:  {Attack: 133, Defense: 32, HP: 696, AttackBonus: 0.0538},
		30:  {Attack: 174, Defense: 42, HP: 910, AttackBonus: 0.068},
		40:  {Attack: 215, Defense: 52, HP: 1125, AttackBonus: 0.0823},
		50:  {Attack: 255, Defense: 62, HP: 1339, AttackBonus: 0.0966},
		60:  {Attack: 296, Defense: 72, HP: 1554, AttackBonus: 0.1109},
		70:  {Attack: 337, Defense: 82, HP: 1768, AttackBonus: 0.1252},
		80:  {Attack: 378, Defense: 92, HP: 1983, AttackBonus: 0.1394},
		90:  {Attack: 419, Defense: 102, HP: 2197, AttackBonus: 0.1537},
		100: {Attack: 460, Defense: 112, HP: 2412, AttackBonus: 0.168},
	},
	Skills: map[string][]float64{
		"attackPercent": attackPercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
