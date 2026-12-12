package yingtianerxing

import "maple/combat"

const (
	ID            = "yingtianerxing"
	name          = "应天而行"
	skillID       = 536009
	key           = "initial." + ID
	attackPercent = 20
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "处于任何天气状态时，自身攻击力提高20%，天气状态结束时移除该效果。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
	},
}
