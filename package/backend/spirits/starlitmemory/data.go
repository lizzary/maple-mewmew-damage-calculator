package starlitmemory

import "maple/combat"

const (
	skillDamagePercent = 13.5
)

// Client 3217420, soul essence 10078, grade zero.
var Definition = combat.Gear{
	ID: "starlitmemory", Name: "星晚的追忆", Rarity: "紫色", Role: "猛攻",
	Levels: map[int]combat.Stats{
		1:   {Attack: 59, Defense: 13, HP: 322, Overlimit: 31},
		10:  {Attack: 98, Defense: 22, HP: 539, Overlimit: 48},
		20:  {Attack: 142, Defense: 31, HP: 779, Overlimit: 66},
		30:  {Attack: 186, Defense: 41, HP: 1019, Overlimit: 83},
		40:  {Attack: 229, Defense: 50, HP: 1259, Overlimit: 100},
		50:  {Attack: 273, Defense: 60, HP: 1499, Overlimit: 118},
		60:  {Attack: 317, Defense: 70, HP: 1739, Overlimit: 135},
		70:  {Attack: 361, Defense: 79, HP: 1980, Overlimit: 153},
		80:  {Attack: 404, Defense: 89, HP: 2220, Overlimit: 170},
		90:  {Attack: 448, Defense: 98, HP: 2460, Overlimit: 188},
		100: {Attack: 492, Defense: 108, HP: 2700, Overlimit: 205},
	},
	Skills: map[string][]float64{
		"skillDamagePercent": {skillDamagePercent},
	},
	New: newCard,
}
