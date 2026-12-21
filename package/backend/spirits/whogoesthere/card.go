package whogoesthere

import "maple/combat"

type card struct{ grade, readyAt int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != combat.BeforeHit || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Kibo || sig.True ||
		sig.Element != "ice" || ctx.Now() < c.readyAt {
		return
	}
	c.readyAt = ctx.Now() + triggerIntervalMS
	ctx.Buff(combat.Buff{
		Key: "whogoesthere.overlimit", Name: "来者何人", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 12000,
		Overlimit: overlimitPercent[c.grade] / 100,
	})
}
