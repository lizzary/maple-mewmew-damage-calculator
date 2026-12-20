package lingqiaoconghui

import "maple/combat"

const (
	ID   = "lingqiaoconghui"
	name = "灵巧聪慧"
	key  = "flash." + ID
	// skillsub_ele_value 中各属性抗性均降低 1500 基点，技能详述的 25% 与战斗配置不符。
	elementalVulnerabilityPercent = 15
	durationMS                    = 10_000
)

var Definition = combat.FlashFactor{
	ID: ID, Name: name, New: newCard,
	Description: "自身造成伤害时，使敌方受到的全属性伤害 +15%，持续 10 秒。全队同名效果不叠加，再次触发刷新持续时间。",
	Values: map[string]float64{
		"elementalVulnerabilityPercent": elementalVulnerabilityPercent,
		"durationMs":                    durationMS,
	},
}
