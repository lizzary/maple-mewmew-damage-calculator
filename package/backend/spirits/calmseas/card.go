package calmseas

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19012801 与 19012803 都是触发器 5，E、Q 各自的直击均可吃到加成。
	if sig.Slot != ctx.Slot() || sig.Kind != "cast" {
		return
	}
	if sig.Action == combat.E {
		ctx.Buff(combat.Buff{Key: "calmseas.attack", Name: "今日风平浪静·攻击", Target: "team", PartnerOnly: true, Unique: true, Attack: attackPercent[c.grade] / 100, DurationMS: 15000})
	}
	// 19012803 的公式 1007 检查身上的 19012802，包括队友已授予的效果。
	if sig.Action == combat.Q && ctx.HasBuff("calmseas.attack") {
		ctx.Buff(combat.Buff{Key: "calmseas.damage", Name: "今日风平浪静·伤害", Target: "team", PartnerOnly: true, Unique: true, Damage: damagePercent[c.grade] / 100, DurationMS: 15000})
	}
}
