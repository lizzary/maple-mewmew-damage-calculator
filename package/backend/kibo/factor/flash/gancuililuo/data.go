package gancuililuo

import "maple/combat"

const (
	ID                       = "gancuililuo"
	name                     = "干脆利落"
	skillID                  = 533809
	key                      = "flash." + ID
	cooldownReductionPercent = 10
	energyRechargePercent    = 11
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身技能冷却效率 +10%、能量恢复效率 +11%。回能加成不适用于奇波对决。",
	Values: map[string]float64{
		"cooldownReductionPercent": cooldownReductionPercent,
		"energyRechargePercent":    energyRechargePercent,
	},
}
