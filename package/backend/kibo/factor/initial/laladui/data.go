package laladui

import "maple/combat"

const (
	ID                       = "laladui"
	name                     = "啦啦队"
	skillID                  = 532085
	key                      = "initial." + ID
	overlimitPercent         = 5
	overlimitCritRatePercent = 6
	durationMS               = 10_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身施放奇波特技后，友方全体的超限强度提高5%，超限会心率提高6%，持续10秒，不可叠加。",
	Values: map[string]float64{
		"overlimitPercent":         overlimitPercent,
		"overlimitCritRatePercent": overlimitCritRatePercent,
		"durationMs":               durationMS,
	},
}
