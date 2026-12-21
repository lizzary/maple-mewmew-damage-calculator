package lianxue

import "maple/combat"

const (
	ID                      = "lianxue"
	name                    = "恋雪"
	key                     = "initial." + ID
	iceVulnerabilityPercent = 20
	durationMS              = 16_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "施放奇波特技命中敌方时，使敌方受到的冰属性伤害提高20%，持续16秒。同名效果不叠加，再次触发刷新持续时间。",
	Values: map[string]float64{
		"iceVulnerabilityPercent": iceVulnerabilityPercent,
		"durationMs":              durationMS,
	},
}
