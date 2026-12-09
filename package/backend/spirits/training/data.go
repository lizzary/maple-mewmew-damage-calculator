package training

import "maple/combat"

const (
	lightDamagePercent = 25
	heavyDamagePercent = 20
)

// Level tiers and grade-zero skill values from client soul essence 10021.
var Definition = combat.Gear{
	ID: "training", Name: "修行中", Role: "爆发", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {HP: 417, Attack: 78, Defense: 19, CritDamage: 0.075},
		10:  {HP: 697, Attack: 130, Defense: 32, CritDamage: 0.1175},
		20:  {HP: 1007, Attack: 187, Defense: 46, CritDamage: 0.16},
		30:  {HP: 1318, Attack: 245, Defense: 60, CritDamage: 0.2025},
		40:  {HP: 1628, Attack: 303, Defense: 75, CritDamage: 0.245},
		50:  {HP: 1939, Attack: 361, Defense: 89, CritDamage: 0.2875},
		60:  {HP: 2250, Attack: 419, Defense: 103, CritDamage: 0.33},
		70:  {HP: 2560, Attack: 477, Defense: 117, CritDamage: 0.3725},
		80:  {HP: 2871, Attack: 534, Defense: 132, CritDamage: 0.415},
		90:  {HP: 3181, Attack: 592, Defense: 146, CritDamage: 0.4575},
		100: {HP: 3492, Attack: 650, Defense: 160, CritDamage: 0.5},
	},
	Skills: map[string][]float64{
		"lightDamagePercent": {lightDamagePercent},
		"heavyDamagePercent": {heavyDamagePercent},
	},
	New: func(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil },
}
