package tidalwave

import "maple/combat"

type card struct {
	grade  int
	stacks combat.CritStacks
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Kibo || sig.Damage <= 0 || sig.CritChance <= 0 {
		return
	}
	c.stacks.Add(ctx, sig.CritChance, 3, 15000, func(ctx combat.Context, stacks float64) {
		if stacks == 0 {
			ctx.RemoveBuff("tidalwave.damage")
			return
		}
		ctx.Buff(combat.Buff{Key: "tidalwave.damage", Name: "碧水激浪·期望增伤", Target: "self", Damage: stacks * damagePercentPerStack[c.grade] / 100})
	})
}
