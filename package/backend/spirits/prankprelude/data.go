package prankprelude

import (
	"maple/combat"
	"maple/spirits/public"
)

// Soul essence 10155, skill 1900250 (stars 1–5, in percent).
var fireDamagePercentPerStack = []float64{3.2, 4, 4.8, 5.6, 6.4}

var Definition = public.Starred(combat.Gear{
	ID: "prankprelude", Name: "恶作剧前奏", Rarity: "紫色", Role: "猛攻",
	Levels: map[int]combat.Stats{
		1:   {Attack: 57, Defense: 14, HP: 322, CritDamage: 0.0563},
		10:  {Attack: 95, Defense: 24, HP: 539, CritDamage: 0.0881},
		20:  {Attack: 138, Defense: 35, HP: 779, CritDamage: 0.12},
		30:  {Attack: 180, Defense: 45, HP: 1019, CritDamage: 0.1519},
		40:  {Attack: 222, Defense: 56, HP: 1259, CritDamage: 0.1838},
		50:  {Attack: 265, Defense: 67, HP: 1499, CritDamage: 0.2156},
		60:  {Attack: 307, Defense: 77, HP: 1739, CritDamage: 0.2475},
		70:  {Attack: 350, Defense: 88, HP: 1980, CritDamage: 0.2794},
		80:  {Attack: 392, Defense: 99, HP: 2220, CritDamage: 0.3113},
		90:  {Attack: 435, Defense: 109, HP: 2460, CritDamage: 0.3431},
		100: {Attack: 477, Defense: 120, HP: 2700, CritDamage: 0.375},
	},
	Skills: map[string][]float64{
		"fireDamagePercentPerStack": fireDamagePercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
