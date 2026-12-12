package xingdongpai

import "maple/combat"

const (
	ID            = "xingdongpai"
	name          = "行动派"
	skillID       = 532061
	key           = "initial." + ID
	hits          = 10
	attackPercent = 17.5
	durationMS    = 8_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "每造成10次伤害，自身攻击力提高17.5%，持续8秒，不可叠加。",
	Values: map[string]float64{
		"hits":          hits,
		"attackPercent": attackPercent,
		"durationMs":    durationMS,
	},
}
