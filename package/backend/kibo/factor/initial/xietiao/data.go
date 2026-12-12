package xietiao

import "maple/combat"

const (
	ID               = "xietiao"
	name             = "协调"
	skillID          = 532076
	key              = "initial." + ID
	overlimitPercent = 4
	maxStacks        = 3
	durationMS       = 30_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身施放奇波特技后，友方全体的超限强度提高4%，至多提高12%，持续30秒。",
	Values: map[string]float64{
		"overlimitPercent": overlimitPercent,
		"maxStacks":        maxStacks,
		"durationMs":       durationMS,
	},
}
