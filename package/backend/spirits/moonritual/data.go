package moonritual

import (
	"maple/combat"
	"maple/spirits/public"
)

const (
	critDurationMS  = 20000
	maxStacks       = 5
	stackDurationMS = 5000
)

// Soul essence 10154, skill 1900240 (stars 1–5, in percent).
var (
	lightCritPercent               = []float64{10, 12.5, 15, 17.5, 20}
	lightCritDamagePercentPerStack = []float64{6, 7.5, 9, 10.5, 12}
)

var Definition = public.Starred(combat.Gear{
	ID: "moonritual", Name: "月下秘仪", Role: "猛攻", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 78, Defense: 18, HP: 430, CritDamage: 0.075},
		10:  {Attack: 130, Defense: 30, HP: 718, CritDamage: 0.1175},
		20:  {Attack: 187, Defense: 43, HP: 1038, CritDamage: 0.16},
		30:  {Attack: 245, Defense: 56, HP: 1358, CritDamage: 0.2025},
		40:  {Attack: 303, Defense: 69, HP: 1679, CritDamage: 0.245},
		50:  {Attack: 361, Defense: 82, HP: 1999, CritDamage: 0.2875},
		60:  {Attack: 419, Defense: 95, HP: 2319, CritDamage: 0.33},
		70:  {Attack: 477, Defense: 109, HP: 2639, CritDamage: 0.3725},
		80:  {Attack: 534, Defense: 122, HP: 2960, CritDamage: 0.415},
		90:  {Attack: 592, Defense: 135, HP: 3280, CritDamage: 0.4575},
		100: {Attack: 650, Defense: 148, HP: 3600, CritDamage: 0.5},
	},
	Skills: map[string][]float64{
		"lightCritPercent":               lightCritPercent,
		"lightCritDamagePercentPerStack": lightCritDamagePercentPerStack,
	},
}, func(grade int) combat.Attachment { return &card{grade: grade} })
