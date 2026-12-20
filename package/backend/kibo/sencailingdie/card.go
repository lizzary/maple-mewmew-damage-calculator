package sencailingdie

import "maple/combat"

type card struct {
	tier   int
	stacks int
}

func newCard(level int) combat.Attachment { return &card{tier: level - 1} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "battleStart", "enterField":
		ctx.Buff(combat.Buff{
			Key: "sencailingdie.entry", Name: "机灵可爱", Target: "self", KiboOnly: true,
			Attack: entryBonusPercent / 100.0, BreakEfficiency: entryBonusPercent / 100.0, DurationMS: entryDurationMS,
		})
		return
	case "kibo":
		ctx.AddMarks("wind", 1)
	default:
		return
	}
	if ctx.HasElement("wind") {
		ctx.Buff(combat.Buff{
			Key: "sencailingdie.overlimit", Name: "幻惑之风", Target: "self", PartnerOnly: true,
			Overlimit: combat.ScalePercent(baseOverlimitPercent, perUnit[c.tier], extraOverlimitCap[c.tier], ctx.KiboBaseStats().Overlimit/100), DurationMS: overlimitDurationMS,
		})
	}
	const key = "sencailingdie.attack"
	if !ctx.HasBuff(key) {
		c.stacks = 0
	}
	// 活性磷粉的各层按同一计时处理，再次施放时一起刷新。
	c.stacks = min(c.stacks+1, maxStacks)
	combat.BuffPair(ctx, combat.Buff{
		Key: key, Name: "活性磷粉",
		Attack: float64(c.stacks) * attackPerStack / 100, DurationMS: attackDurationMS,
	})
}
