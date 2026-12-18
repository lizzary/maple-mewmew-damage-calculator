package calmseas

import "maple/combat"

type card struct {
	grade       int
	attackUntil int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19012801 与 19012803 都是触发器 5，E、Q 各自的直击均可吃到加成。
	if sig.Slot != ctx.Slot() || sig.Kind != "cast" {
		return
	}
	if sig.Action == combat.E {
		c.attackUntil = ctx.Now() + 15000
		ctx.Buff(combat.Buff{Key: "calmseas.attack", Name: "今日风平浪静·攻击", Target: "team", Attack: attackPercent[c.grade] / 100, DurationMS: 15000})
	}
	if sig.Action == combat.Q && ctx.Now() < c.attackUntil {
		ctx.Buff(combat.Buff{Key: "calmseas.damage", Name: "今日风平浪静·伤害", Target: "team", Damage: damagePercent[c.grade] / 100, DurationMS: 15000})
	}
}
