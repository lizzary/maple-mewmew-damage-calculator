package prankprelude

import "maple/combat"

type card struct {
	grade   int
	stacks  int
	expires int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Overlimit || sig.True || sig.Kibo || sig.Action != combat.Light {
		return
	}
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(c.stacks+1, 5)
	c.expires = ctx.Now() + 5000
	ctx.Buff(combat.Buff{
		Key: "prankprelude.damage", Name: "恶作剧前奏", Target: "self", DurationMS: 5000,
		Element: "fire", Damage: float64(c.stacks) * fireDamagePercentPerStack[c.grade] / 100,
	})
}
