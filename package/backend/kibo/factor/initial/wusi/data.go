package wusi

import "maple/combat"

const (
	ID                       = "wusi"
	name                     = "无私"
	skillID                  = 532067
	key                      = "initial." + ID
	critRatePercent          = -2
	overlimitCritRatePercent = -2
	breakEfficiencyPercent   = 6
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身暴击率及超限会心率降低2%，友方全体架势破坏效率提高6%。",
	Values: map[string]float64{
		"critRatePercent":          critRatePercent,
		"overlimitCritRatePercent": overlimitCritRatePercent,
		"breakEfficiencyPercent":   breakEfficiencyPercent,
	},
}
