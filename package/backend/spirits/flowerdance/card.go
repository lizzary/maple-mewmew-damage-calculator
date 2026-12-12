package flowerdance

import "maple/combat"

type card struct {
	grade  int
	stacks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "hit":
		if sig.Damage > 0 && sig.Overlimit && (sig.Element == "wind" || sig.Element == "light") {
			ctx.Buff(combat.Buff{
				Key: "flowerdance.overlimit", Name: "花之舞·超限强度", Target: "self",
				DurationMS: overlimitDurationMS, Overlimit: overlimitPercent[c.grade] / 100,
			})
		}
	case "action":
		const key = "flowerdance.stacks"
		switch sig.Action {
		case combat.Light:
			if !ctx.HasBuff(key) {
				c.stacks = 0
			}
			c.stacks = min(maxStacks, c.stacks+1)
		case combat.E, combat.Q:
			c.stacks = maxStacks
		default:
			return
		}
		// Reapplying 花舞 refreshes the shared four-second stack timer.
		ctx.Buff(combat.Buff{
			Key: key, Name: "花舞", Target: "self", DurationMS: stackDurationMS,
			OverlimitCritRate: float64(c.stacks) * critPercentPerStack[c.grade] / 100,
		})
	}
}
