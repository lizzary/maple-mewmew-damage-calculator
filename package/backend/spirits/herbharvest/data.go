package herbharvest

import "maple/combat"

const (
	critDamagePercent = 12
	maxHPHealPercent  = 6
)

// Client 3217420, soul essence 10107, grade zero.
var Definition = combat.Gear{
	ID: "herbharvest", Name: "药草大丰收", Rarity: "紫色", Role: "赋予",
	Levels: map[int]combat.Stats{
		1:   {Attack: 57, Defense: 13, HP: 335, HPBonus: 0.0338},
		10:  {Attack: 95, Defense: 22, HP: 560, HPBonus: 0.0529},
		20:  {Attack: 138, Defense: 31, HP: 810, HPBonus: 0.072},
		30:  {Attack: 180, Defense: 41, HP: 1060, HPBonus: 0.0911},
		40:  {Attack: 222, Defense: 50, HP: 1309, HPBonus: 0.1103},
		50:  {Attack: 265, Defense: 60, HP: 1559, HPBonus: 0.1294},
		60:  {Attack: 307, Defense: 70, HP: 1809, HPBonus: 0.1485},
		70:  {Attack: 350, Defense: 79, HP: 2059, HPBonus: 0.1676},
		80:  {Attack: 392, Defense: 89, HP: 2308, HPBonus: 0.1868},
		90:  {Attack: 435, Defense: 98, HP: 2558, HPBonus: 0.2059},
		100: {Attack: 477, Defense: 108, HP: 2808, HPBonus: 0.225},
	},
	Skills: map[string][]float64{
		"critDamagePercent": {critDamagePercent},
		"maxHPHealPercent":  {maxHPHealPercent},
	},
	New: newCard,
}
