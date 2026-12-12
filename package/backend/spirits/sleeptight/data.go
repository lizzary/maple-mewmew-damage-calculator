package sleeptight

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10197, skill 1900770 (stars 1–5, in percent).
var kiboDamagePercent = []float64{14, 17.5, 21, 24.5, 28}

var Definition = public.Starred(combat.Gear{
	ID: "sleeptight", Name: "安睡吧，宝贝", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 55, Defense: 12, HP: 301, AttackBonus: 0.0252},
		10:  {Attack: 92, Defense: 20, HP: 503, AttackBonus: 0.0395},
		20:  {Attack: 133, Defense: 29, HP: 727, AttackBonus: 0.0538},
		30:  {Attack: 174, Defense: 38, HP: 951, AttackBonus: 0.068},
		40:  {Attack: 215, Defense: 47, HP: 1175, AttackBonus: 0.0823},
		50:  {Attack: 255, Defense: 56, HP: 1399, AttackBonus: 0.0966},
		60:  {Attack: 296, Defense: 64, HP: 1623, AttackBonus: 0.1109},
		70:  {Attack: 337, Defense: 73, HP: 1848, AttackBonus: 0.1252},
		80:  {Attack: 378, Defense: 82, HP: 2072, AttackBonus: 0.1394},
		90:  {Attack: 419, Defense: 91, HP: 2296, AttackBonus: 0.1537},
		100: {Attack: 460, Defense: 100, HP: 2520, AttackBonus: 0.168},
	},
	Skills: map[string][]float64{
		"kiboDamagePercent": kiboDamagePercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
