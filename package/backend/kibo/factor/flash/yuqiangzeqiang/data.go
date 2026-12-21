package yuqiangzeqiang

import "maple/combat"

const (
	ID            = "yuqiangzeqiang"
	name          = "遇强则强"
	key           = "flash." + ID
	damagePercent = 25
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "搭档角色对首领造成的伤害 +25%。",
	Values: map[string]float64{
		"damagePercent": damagePercent,
	},
}
