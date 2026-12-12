package starseed

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10198, skill 1900760 (stars 1–5, in percent).
var fireDamagePercent = []float64{7, 8.75, 10.5, 12.25, 14}

var Definition = public.Starred(combat.Gear{
	ID: "starseed", Name: "星之种", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 53, Defense: 13, HP: 301, CritRate: 0.0263},
		10:  {Attack: 89, Defense: 22, HP: 503, CritRate: 0.0411},
		20:  {Attack: 128, Defense: 32, HP: 727, CritRate: 0.056},
		30:  {Attack: 168, Defense: 42, HP: 951, CritRate: 0.0709},
		40:  {Attack: 208, Defense: 52, HP: 1175, CritRate: 0.0858},
		50:  {Attack: 247, Defense: 62, HP: 1399, CritRate: 0.1006},
		60:  {Attack: 287, Defense: 72, HP: 1623, CritRate: 0.1155},
		70:  {Attack: 326, Defense: 82, HP: 1848, CritRate: 0.1304},
		80:  {Attack: 366, Defense: 92, HP: 2072, CritRate: 0.1453},
		90:  {Attack: 405, Defense: 102, HP: 2296, CritRate: 0.1601},
		100: {Attack: 445, Defense: 112, HP: 2520, CritRate: 0.175},
	},
	Skills: map[string][]float64{
		"fireDamagePercent": fireDamagePercent,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
