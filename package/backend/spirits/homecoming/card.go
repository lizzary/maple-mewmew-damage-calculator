package homecoming

import "maple/combat"

type card struct {
	stacks  int
	expires int
}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Damage <= 0 || sig.Overlimit || sig.Action != combat.Light {
		return
	}
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(c.stacks+1, 5)
	c.expires = ctx.Now() + 4000
	ctx.Buff(combat.Buff{
		Key: "homecoming.breakEfficiency", Name: "归来", Target: "self", DurationMS: 4000,
		Action: combat.Light, BreakEfficiency: float64(c.stacks) * breakEfficiencyPercentPerStack / 100.0,
	})
}
