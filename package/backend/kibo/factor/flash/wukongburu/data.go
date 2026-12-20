package wukongburu

import "maple/combat"

const (
	ID                        = "wukongburu"
	name                      = "无孔不入"
	key                       = "flash." + ID
	defensePenetrationPercent = 21
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "自身防御穿透 +21%。",
	Values: map[string]float64{
		"defensePenetrationPercent": defensePenetrationPercent,
	},
}
