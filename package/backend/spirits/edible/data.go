package edible

import "maple/combat"

const (
	breakEfficiencyPercent = 15
)

// Client 3217420, soul essence 10008, grade zero.
var Definition = combat.Gear{
	ID: "edible", Name: "可以吃吗", Rarity: "紫色", Role: "破坏",
	Levels: map[int]combat.Stats{
		1:   {Attack: 57, Defense: 13, HP: 335, BreakPower: 20},
		10:  {Attack: 95, Defense: 22, HP: 560, BreakPower: 32},
		20:  {Attack: 138, Defense: 31, HP: 810, BreakPower: 43},
		30:  {Attack: 180, Defense: 41, HP: 1060, BreakPower: 55},
		40:  {Attack: 222, Defense: 50, HP: 1309, BreakPower: 66},
		50:  {Attack: 265, Defense: 60, HP: 1559, BreakPower: 78},
		60:  {Attack: 307, Defense: 70, HP: 1809, BreakPower: 89},
		70:  {Attack: 350, Defense: 79, HP: 2059, BreakPower: 101},
		80:  {Attack: 392, Defense: 89, HP: 2308, BreakPower: 112},
		90:  {Attack: 435, Defense: 98, HP: 2558, BreakPower: 124},
		100: {Attack: 477, Defense: 108, HP: 2808, BreakPower: 135},
	},
	Skills: map[string][]float64{
		"breakEfficiencyPercent": {breakEfficiencyPercent},
	},
	New: newCard,
}
