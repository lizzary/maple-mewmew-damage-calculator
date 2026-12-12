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
	Description: "自身造成伤害后，敌方受到的全属性伤害 +25%，持续 10 秒。",
	Values: map[string]float64{
		"elementalVulnerabilityPercent": elementalVulnerabilityPercent,
		"durationMs":                    durationMS,
	},
}
