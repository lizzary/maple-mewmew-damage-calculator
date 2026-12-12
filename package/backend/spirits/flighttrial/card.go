package flighttrial

import "maple/combat"

type card struct {
	grade   int
	stacks  int
	expires int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Overlimit || sig.Action != combat.Heavy || ctx.Marks("thunder") < 2 {
		return
	}
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(c.stacks+1, 5)
	c.expires = ctx.Now() + 12000
	ctx.Buff(combat.Buff{
		Key: "flighttrial.damage", Name: "飞行试验", Target: "team", DurationMS: 12000,
		Element: "thunder", Damage: float64(c.stacks) * thunderDamagePercentPerStack[c.grade] / 100,
	})
}
