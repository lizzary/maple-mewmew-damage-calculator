package zhuanzhu

import "maple/combat"

const (
	ID               = "zhuanzhu"
	name             = "专注"
	skillID          = 532055
	key              = "initial." + ID
	overlimitPercent = 31.2
	durationMS       = 15_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "获得印记后，自身的超限强度提高31.2%，持续15秒，不可叠加。",
	Values: map[string]float64{
		"overlimitPercent": overlimitPercent,
		"durationMs":       durationMS,
	},
}
