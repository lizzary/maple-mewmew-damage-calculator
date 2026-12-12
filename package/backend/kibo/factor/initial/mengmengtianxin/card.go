package mengmengtianxin

import (
	"maple/combat"
	"maple/kibo/factor"
)

type card struct{ stacks factor.Stacks }

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		stacks := c.stacks.Add(ctx.Now(), maxStacks, durationMS)
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, CritRate: stacks * critRatePercent / 100, DurationMS: durationMS})
	}
}
