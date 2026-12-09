package windwish

import "maple/combat"

type card struct {
	stacks  int
	expires int
}

func newCard(combat.GearBuild) (combat.Attachment, error) { return &card{}, nil }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "cast" || sig.Slot != ctx.Slot() || sig.Action != combat.Heavy {
		return
	}
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(c.stacks+1, 4)
	c.expires = ctx.Now() + 6000
	ctx.Buff(combat.Buff{
		Key: "windwish.overlimit", Name: "风语之愿", Target: "self", DurationMS: 6000,
		Overlimit: float64(c.stacks) * overlimitPercentPerStack / 100.0,
	})
}
