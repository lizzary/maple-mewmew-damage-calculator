package moonritual

import "maple/combat"

const (
	lightCritPercent               = 10
	critDurationMS                 = 20000
	lightCritDamagePercentPerStack = 6
	maxStacks                      = 5
	stackDurationMS                = 5000
)

// Client 10154, grade zero.
var Definition = combat.Gear{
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
		"lightCritPercent":               {lightCritPercent},
		"lightCritDamagePercentPerStack": {lightCritDamagePercentPerStack},
	},
	New: func(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil },
}
