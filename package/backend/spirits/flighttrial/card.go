package flighttrial

import (
	"maple/combat"
	"maple/spirits/public"
)

type card struct {
	grade        int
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
	ctx.Buff(combat.Buff{
		Key: "flighttrial.damage", Name: "飞行试验", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 12000,
		Element: "thunder", Damage: thunderDamagePercentPerStack[c.grade] / 100, MaxStacks: 5,
	})
}
