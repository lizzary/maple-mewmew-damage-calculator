package flighttrial

import (
	"maple/combat"
	"maple/spirits/public"
)

type card struct {
	grade        int
	stacks       int
	expires      int
	enabledUntil int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "equip" {
		public.WatchThunderMarks(ctx, func(ctx combat.Context, duration int) {
			c.enabledUntil = ctx.Now() + duration
		})
		return
	}
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Overlimit || sig.True || sig.Kibo ||
		sig.Action != combat.Heavy || ctx.Now() >= c.enabledUntil {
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
