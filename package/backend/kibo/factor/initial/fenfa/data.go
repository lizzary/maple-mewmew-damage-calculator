package fenfa

import "maple/combat"

const (
	ID            = "fenfa"
	name          = "奋发"
	skillID       = 532043
	key           = "initial." + ID
	attackPercent = 0.8
	maxStacks     = 20
	durationMS    = 16_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身造成伤害后，攻击力提高0.8%，至多提高16%，持续16秒。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
		"maxStacks":     maxStacks,
		"durationMs":    durationMS,
	},
}
