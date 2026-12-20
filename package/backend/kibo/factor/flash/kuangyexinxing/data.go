package kuangyexinxing

import "maple/combat"

const (
	ID                     = "kuangyexinxing"
	name                   = "狂野心性"
	key                    = "flash." + ID
	signatureDamagePercent = 37.5
	currentHPCostPercent   = 4
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "自身特技伤害 +37.5%，施放特技时消耗自身当前生命值的 4%。",
	Values: map[string]float64{
		"signatureDamagePercent": signatureDamagePercent,
		"currentHPCostPercent":   currentHPCostPercent,
	},
}
