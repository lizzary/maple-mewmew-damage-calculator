package forestdance

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "action" && sig.Slot == ctx.Slot() && (sig.Action == combat.Entry || sig.Action == combat.Exit) {
		ctx.Buff(combat.Buff{Key: "forestdance.team", Name: "林间舞会", Target: "team", DurationMS: 24000, Damage: damagePercent[c.grade] / 100, Reduction: reductionPercent[c.grade] / 100})
	}
}
