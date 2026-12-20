package yukuai

import "maple/combat"

const (
	ID               = "yukuai"
	name             = "愉快"
	key              = "initial." + ID
	overlimitPercent = 100
)

var Definition = combat.Factor{
	ID: ID, Name: name, New: newCard,
	Description: "命中破韧状态下的敌方时，自身超限强度提高100%。",
	Values: map[string]float64{
		"overlimitDamagePercent": overlimitPercent, // 保留旧目录键，532046001 修正属性 229。
	},
}
