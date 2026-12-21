package tufaqixiang

import "maple/combat"

const (
	ID            = "tufaqixiang"
	name          = "突发奇想"
	key           = "flash." + ID
	attackPercent = 11
	// 533810001 执行公式 200001，Z=0，整数 0 不通过 RANDOM > Z。
	rollRange     = 10_000
	chancePercent = (rollRange - 1) * 100.0 / rollRange
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "自身攻击力 +11%。特技结束时有 99.99% 概率刷新自身普通奇波技能冷却。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
		"chancePercent": chancePercent,
	},
}
