package nightowl

import "maple/combat"

type card struct {
	grade  int
	stacks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	switch sig.Kind {
	case "markGain":
		if ctx.Active() {
			c.stacks = min(5, c.stacks+1)
		}
	case "cast":
		if sig.Slot == ctx.Slot() && sig.Action == combat.Q && c.stacks > 0 {
			ctx.Buff(combat.Buff{Key: "nightowl.intuition", Name: "夜栖鸮语·直觉", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 24000, OverlimitCritRate: float64(c.stacks) * critPercentPerStack[c.grade] / 100})
			c.stacks = 0
		}
	}
}
