package starseed

import "maple/combat"

const (
	fireDamagePercent = 7
)

// Client 3217420, soul essence 10198, grade zero.
var Definition = combat.Gear{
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
		"fireDamagePercent": {fireDamagePercent},
	},
	New: newCard,
}
