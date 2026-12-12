package lingxiufengfan

import "maple/combat"

const (
	ID            = "lingxiufengfan"
	name          = "领袖风范"
	skillID       = 533808
	key           = "flash." + ID
	attackPercent = 9
	damagePercent = 12.5
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, SkillID: skillID, New: newCard,
	Description: "友方奇波攻击力 +9%、伤害 +12.5%，同名不叠加。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
		"damagePercent": damagePercent,
	},
}
