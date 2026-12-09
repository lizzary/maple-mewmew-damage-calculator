package nightmemory

import "maple/combat"

const (
	heavyCritPercent   = 10
	heavyDamagePercent = 20
)

// Level tiers and grade-zero skill values from client soul essence 10071.
var Definition = combat.Gear{
	ID: "nightmemory", Name: "羽夜的思念", Role: "爆发", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {HP: 430, Attack: 78, Defense: 18, AttackBonus: 0.036},
		10:  {HP: 718, Attack: 130, Defense: 30, AttackBonus: 0.0564},
		20:  {HP: 1038, Attack: 187, Defense: 43, AttackBonus: 0.0768},
		30:  {HP: 1358, Attack: 245, Defense: 56, AttackBonus: 0.0972},
		40:  {HP: 1679, Attack: 303, Defense: 69, AttackBonus: 0.1176},
		50:  {HP: 1999, Attack: 361, Defense: 82, AttackBonus: 0.138},
		60:  {HP: 2319, Attack: 419, Defense: 95, AttackBonus: 0.1584},
		70:  {HP: 2639, Attack: 477, Defense: 109, AttackBonus: 0.1788},
		80:  {HP: 2960, Attack: 534, Defense: 122, AttackBonus: 0.1992},
		90:  {HP: 3280, Attack: 592, Defense: 135, AttackBonus: 0.2196},
		100: {HP: 3600, Attack: 650, Defense: 148, AttackBonus: 0.24},
	},
	Skills: map[string][]float64{
		"heavyCritPercent":   {heavyCritPercent},
		"heavyDamagePercent": {heavyDamagePercent},
	},
	New: func(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil },
}
