package wude

import "maple/combat"

const (
	ID                       = "wude"
	name                     = "武德"
	key                      = "initial." + ID
	cooldownReductionPercent = 7.5
	critRatePercent          = 7.5
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身技能冷却效率与暴击率提高7.5%。",
	Values: map[string]float64{
		"cooldownReductionPercent": cooldownReductionPercent,
		"critRatePercent":          critRatePercent,
	},
}
