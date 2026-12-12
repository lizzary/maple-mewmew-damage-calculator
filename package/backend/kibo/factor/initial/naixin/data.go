package naixin

import "maple/combat"

const (
	ID                  = "naixin"
	name                = "耐心"
	skillID             = 532100
	key                 = "initial." + ID
	healingBonusPercent = 5.3
	maxStacks           = 5
	durationMS          = 10_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身每施放1次技能，自身造成的治疗效果提高5.3%，至多可叠加5层，持续10秒。",
	Values: map[string]float64{
		"healingBonusPercent": healingBonusPercent,
		"maxStacks":           maxStacks,
		"durationMs":          durationMS,
	},
}
