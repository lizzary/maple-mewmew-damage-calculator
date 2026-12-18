package homecoming

import "maple/combat"

type card struct {
	grade   int
	stacks  int
	expires int
	readyAt int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Overlimit || sig.True || sig.Kibo ||
		sig.Action != combat.Light || ctx.Now() < c.readyAt {
		return
	}
	c.readyAt = ctx.Now() + triggerIntervalMS
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(c.stacks+1, 5)
	c.expires = ctx.Now() + 4000
	ctx.Buff(combat.Buff{
		Key: "homecoming.breakEfficiency", Name: "归来", Target: "self", DurationMS: 4000,
		Action: combat.Light, BreakEfficiency: float64(c.stacks) * breakEfficiencyPercentPerStack[c.grade] / 100,
	})
}
