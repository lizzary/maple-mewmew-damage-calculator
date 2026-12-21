package wildflight

import "maple/combat"

type card struct{ grade, readyAt int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markGain" || !ctx.Active() || sig.Element != "fire" || sig.Count <= 0 || ctx.Now() < c.readyAt {
		return
	}
	c.readyAt = ctx.Now() + triggerIntervalMS
	ctx.Buff(combat.Buff{
		Key: "wildflight.overlimit", Name: "失控飞行", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 24000,
		Overlimit: overlimitPercent[c.grade] / 100,
	})
}
