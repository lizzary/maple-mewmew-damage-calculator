package xietiao

import "maple/combat"

const (
	ID               = "xietiao"
	name             = "协调"
	key              = "initial." + ID
	overlimitPercent = 4
	maxStacks        = 3
	durationMS       = 30_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "自身施放奇波特技后，友方全体角色和奇波的超限强度提高4%，持续30秒。全队共享3层上限，至多提高12%，再次触发刷新持续时间。",
	Values: map[string]float64{
		"overlimitPercent": overlimitPercent,
		"maxStacks":        maxStacks,
		"durationMs":       durationMS,
	},
}
