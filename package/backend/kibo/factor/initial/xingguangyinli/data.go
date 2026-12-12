package xingguangyinli

import "maple/combat"

const (
	ID                    = "xingguangyinli"
	name                  = "星光引力"
	skillID               = 536001
	key                   = "initial." + ID
	energyRechargePercent = 19
	durationMS            = 16_000
)

var Definition = combat.Factor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "施放奇波特技后，使自身能量恢复速度提高19%，持续16秒。",
	Values: map[string]float64{
		"energyRechargePercent": energyRechargePercent,
		"durationMs":            durationMS,
	},
}
