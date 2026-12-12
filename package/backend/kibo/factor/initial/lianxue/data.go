package lianxue

import "maple/combat"

const (
	ID                      = "lianxue"
	name                    = "恋雪"
	skillID                 = 536014
	key                     = "initial." + ID
	iceVulnerabilityPercent = 20
	durationMS              = 16_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "施放奇波特技命中敌方时，使敌方受到的冰属性伤害提高20%，持续16秒。",
	Values: map[string]float64{
		"iceVulnerabilityPercent": iceVulnerabilityPercent,
		"durationMs":              durationMS,
	},
}
