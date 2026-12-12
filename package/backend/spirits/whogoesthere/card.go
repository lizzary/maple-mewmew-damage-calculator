package whogoesthere

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Element != "ice" {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "whogoesthere.overlimit", Name: "来者何人", Target: "team", DurationMS: 12000,
		Overlimit: overlimitPercent[c.grade] / 100,
	})
}
