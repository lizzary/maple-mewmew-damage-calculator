package wovenwarmth

import "maple/combat"

const (
	defensePercent         = 6
	healingReceivedPercent = 5
)

// Client 3217420, soul essence 10217, grade zero.
var Definition = combat.Gear{
	ID: "wovenwarmth", Name: "编织温暖", Rarity: "紫色",
	Levels: map[int]combat.Stats{
		1:   {Attack: 53, Defense: 13, HP: 301, DefenseBonus: 0.0252},
		10:  {Attack: 89, Defense: 22, HP: 503, DefenseBonus: 0.0395},
		20:  {Attack: 128, Defense: 32, HP: 727, DefenseBonus: 0.0538},
		30:  {Attack: 168, Defense: 42, HP: 951, DefenseBonus: 0.068},
		40:  {Attack: 208, Defense: 52, HP: 1175, DefenseBonus: 0.0823},
		50:  {Attack: 247, Defense: 62, HP: 1399, DefenseBonus: 0.0966},
		60:  {Attack: 287, Defense: 72, HP: 1623, DefenseBonus: 0.1109},
		70:  {Attack: 326, Defense: 82, HP: 1848, DefenseBonus: 0.1252},
		80:  {Attack: 366, Defense: 92, HP: 2072, DefenseBonus: 0.1394},
		90:  {Attack: 405, Defense: 102, HP: 2296, DefenseBonus: 0.1537},
		100: {Attack: 445, Defense: 112, HP: 2520, DefenseBonus: 0.168},
	},
	Skills: map[string][]float64{
		"defensePercent":         {defensePercent},
		"healingReceivedPercent": {healingReceivedPercent},
	},
	New: newCard,
}
