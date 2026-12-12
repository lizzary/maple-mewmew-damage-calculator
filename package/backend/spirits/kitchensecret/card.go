package kitchensecret

import "maple/combat"

type card struct {
	grade  int
	stacks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "cast" || sig.Action != combat.E {
		return
	}
	const key = "kitchensecret.overlimit"
	if !ctx.HasBuff(key) {
		c.stacks = 0
	}
	c.stacks = min(3, c.stacks+1)
	ctx.Buff(combat.Buff{
		Key: key, Name: "厨房的秘密·超限强度", Target: "self", DurationMS: 20000,
		Overlimit: float64(c.stacks) * overlimitPercentPerStack[c.grade] / 100,
	})
}
