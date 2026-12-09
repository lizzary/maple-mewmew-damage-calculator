package spiritcall

import "maple/combat"

const (
	maxHPHealPercent  = 13
	teamAttackPercent = 13
)

// Level tiers and grade-zero skill values from client soul essence 10032.
var Definition = combat.Gear{
	ID: "spiritcall", Name: "唤灵", Role: "赋予", Rarity: "金色",
	Levels: map[int]combat.Stats{
		1:   {HP: 443, Attack: 76, Defense: 18, HPBonus: 0.045},
		10:  {HP: 740, Attack: 127, Defense: 30, HPBonus: 0.0705},
		20:  {HP: 1069, Attack: 183, Defense: 43, HPBonus: 0.096},
		30:  {HP: 1399, Attack: 240, Defense: 56, HPBonus: 0.1215},
		40:  {HP: 1729, Attack: 296, Defense: 69, HPBonus: 0.147},
		50:  {HP: 2059, Attack: 353, Defense: 82, HPBonus: 0.1725},
		60:  {HP: 2389, Attack: 409, Defense: 95, HPBonus: 0.198},
		70:  {HP: 2719, Attack: 466, Defense: 109, HPBonus: 0.2235},
		80:  {HP: 3048, Attack: 522, Defense: 122, HPBonus: 0.249},
		90:  {HP: 3378, Attack: 579, Defense: 135, HPBonus: 0.2745},
		100: {HP: 3708, Attack: 635, Defense: 148, HPBonus: 0.3},
	},
	Skills: map[string][]float64{
		"maxHPHealPercent":  {maxHPHealPercent},
		"teamAttackPercent": {teamAttackPercent},
	},
	New: func(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil },
}
