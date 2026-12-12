package lingqiaoconghui

import "maple/combat"

const (
	ID                            = "lingqiaoconghui"
	name                          = "灵巧聪慧"
	skillID                       = 533817
	key                           = "flash." + ID
	elementalVulnerabilityPercent = 25
	durationMS                    = 10_000
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "施放奇波技时，立即使敌方受到的全属性伤害 +25%，持续 10 秒。",
	Values: map[string]float64{
		"elementalVulnerabilityPercent": elementalVulnerabilityPercent,
		"durationMs":                    durationMS,
	},
}
