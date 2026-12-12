package tufaqixiang

import "maple/combat"

const (
	ID            = "tufaqixiang"
	name          = "突发奇想"
	skillID       = 533810
	key           = "flash." + ID
	attackPercent = 11
	chancePercent = 100
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "自身攻击力 +11%；特技施放后必定刷新自身奇波技能冷却。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
		"chancePercent": chancePercent,
	},
}
