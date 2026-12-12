package yanjingjia

import "maple/combat"

type card struct {
	overlimit       float64
	stacks, expires int
}

func newCard(level int) combat.Attachment {
	return &card{overlimit: (baseOverlimitPercent + extraOverlimitCapPercent[level-1]) / 100}
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "yanjingjia.overlimit", Name: "炎晶爆袭", Target: "team", OwnerElement: "fire",
		Overlimit: c.overlimit, DurationMS: durationMS})
	ctx.AddMarks("fire", 1)

	// 蓄能结晶由每只炎晶甲独立计层，重放刷新整组持续时间。
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(maxStacks, c.stacks+1)
	c.expires = ctx.Now() + crystalDurationMS
	ctx.Buff(combat.Buff{Key: "yanjingjia.crystal", Name: "蓄能结晶", Target: "team",
		Overlimit: float64(c.stacks) * overlimitPerStackPercent / 100, DurationMS: crystalDurationMS})
}
