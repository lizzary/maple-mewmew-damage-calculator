package springletter

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10123, skill 1900590 (stars 1–5, in percent).
var windDamagePercent = []float64{10, 12.5, 15, 17.5, 20}

var Definition = public.Starred(combat.Gear{
	ID: "springletter", Name: "桃芳春笺", Rarity: "紫色", Role: "猛攻",
	Levels: map[int]combat.Stats{
		1:   {Attack: 53, Defense: 13, HP: 301, AttackBonus: 0.0252},
		10:  {Attack: 89, Defense: 22, HP: 503, AttackBonus: 0.0395},
		20:  {Attack: 128, Defense: 32, HP: 727, AttackBonus: 0.0538},
		30:  {Attack: 168, Defense: 42, HP: 951, AttackBonus: 0.068},
		40:  {Attack: 208, Defense: 52, HP: 1175, AttackBonus: 0.0823},
		50:  {Attack: 247, Defense: 62, HP: 1399, AttackBonus: 0.0966},
		60:  {Attack: 287, Defense: 72, HP: 1623, AttackBonus: 0.1109},
		70:  {Attack: 326, Defense: 82, HP: 1848, AttackBonus: 0.1252},
		80:  {Attack: 366, Defense: 92, HP: 2072, AttackBonus: 0.1394},
		90:  {Attack: 405, Defense: 102, HP: 2296, AttackBonus: 0.1537},
		100: {Attack: 445, Defense: 112, HP: 2520, AttackBonus: 0.168},
	},
	Skills: map[string][]float64{
		"windDamagePercent": windDamagePercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
