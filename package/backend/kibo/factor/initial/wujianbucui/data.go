package wujianbucui

import "maple/combat"

const (
	ID                     = "wujianbucui"
	name                   = "无坚不摧"
	key                    = "initial." + ID
	breakEfficiencyPercent = 3
	maxStacks              = 5
	durationMS             = 10_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身每造成1次伤害，额外提高3%架势破坏效率，至多可叠加5层，持续10秒。",
	Values: map[string]float64{
		"breakEfficiencyPercent": breakEfficiencyPercent,
		"maxStacks":              maxStacks,
		"durationMs":             durationMS,
	},
}
