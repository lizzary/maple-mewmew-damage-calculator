package mengmengtianxin

import "maple/combat"

const (
	ID              = "mengmengtianxin"
	name            = "萌萌甜心"
	skillID         = 536005
	key             = "initial." + ID
	critRatePercent = 3.8
	maxStacks       = 5
	durationMS      = 30_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身施放奇波特技时，使暴击率提高3.8%，至多可叠加5层，持续30秒。",
	Values: map[string]float64{
		"critRatePercent": critRatePercent,
		"maxStacks":       maxStacks,
		"durationMs":      durationMS,
	},
}
