package dalishi

import "maple/combat"

const (
	ID            = "dalishi"
	name          = "大力士"
	key           = "flash." + ID
	attackPercent = 10
	overlimitFlat = 170
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "自身攻击力 +10%、超限强度 +170 点。",
	Values: map[string]float64{
		"attackPercent": attackPercent,
		"overlimitFlat": overlimitFlat,
	},
}
