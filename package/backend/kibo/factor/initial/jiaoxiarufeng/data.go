package jiaoxiarufeng

import "maple/combat"

const (
	ID                      = "jiaoxiarufeng"
	name                    = "狡黠如风"
	skillID                 = 536003
	key                     = "initial." + ID
	chancePercent           = 5
	defenseReductionPercent = 17
	durationMS              = 10_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身造成伤害时，有5%概率使敌方防御力降低17%，持续10秒。",
	Values: map[string]float64{
		"chancePercent":           chancePercent,
		"defenseReductionPercent": defenseReductionPercent,
		"durationMs":              durationMS,
	},
}
