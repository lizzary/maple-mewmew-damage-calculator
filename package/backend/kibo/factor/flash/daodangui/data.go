package daodangui

import "maple/combat"

const (
	ID                            = "daodangui"
	name                          = "捣蛋鬼"
	skillID                       = 533802
	key                           = "flash." + ID
	intervalMS                    = 10_000
	durationMS                    = 16_000
	defenseFlat                   = -480
	attackFlat                    = -260
	elementalVulnerabilityPercent = 10
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "每 10 秒随机降低敌人 480 点防御、降低 260 点攻击或使其受到的全属性伤害提高 10%，持续 16 秒。",
	Values: map[string]float64{
		"intervalMs":                    intervalMS,
		"durationMs":                    durationMS,
		"defenseFlat":                   defenseFlat,
		"attackFlat":                    attackFlat,
		"elementalVulnerabilityPercent": elementalVulnerabilityPercent,
	},
}
