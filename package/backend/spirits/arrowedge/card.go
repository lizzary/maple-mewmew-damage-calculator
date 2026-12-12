package arrowedge

import "maple/combat"

type card struct {
	grade int
	marks map[combat.Action]bool
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "cast" {
		return
	}
	switch sig.Action {
	case combat.Light, combat.Heavy, combat.E, combat.Q:
		if c.marks == nil {
			c.marks = make(map[combat.Action]bool, 4)
		}
		c.marks[sig.Action] = true
		if len(c.marks) == 4 {
			clear(c.marks)
			ctx.Buff(combat.Buff{Key: "arrowedge.damage", Name: "利箭锋芒·伤害", Target: "self", Damage: damagePercent[c.grade] / 100, DurationMS: 24000})
		}
	}
}
