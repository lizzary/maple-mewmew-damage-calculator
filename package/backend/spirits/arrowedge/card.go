package arrowedge

import "maple/combat"

type card struct {
	grade, nextTrigger int
	marks              map[combat.Action]bool
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19011301–04 的触发事件均为 6，第四种动作结算完才获得增伤。
	if sig.Slot != ctx.Slot() || sig.Kind != "action" {
		return
	}
	switch sig.Action {
	case combat.Light, combat.Heavy, combat.E, combat.Q:
		if c.marks == nil {
			c.marks = make(map[combat.Action]bool, 4)
		}
		c.marks[sig.Action] = true
		if len(c.marks) == 4 && ctx.Now() >= c.nextTrigger {
			clear(c.marks)
			c.nextTrigger = ctx.Now() + triggerIntervalMS
			ctx.Buff(combat.Buff{Key: "arrowedge.damage", Name: "利箭锋芒·伤害", Target: "self", Damage: damagePercent[c.grade] / 100, DurationMS: 24000})
		}
	}
}
