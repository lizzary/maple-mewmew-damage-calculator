package impatience

import "maple/combat"

type card struct {
	grade     int
	remainder int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19011101 仅累计携带者自己的消耗，同槽奇波消耗共享印记也不会累计。
	if sig.Kind != "markConsume" || sig.Slot != ctx.Slot() || sig.Kibo || sig.Action == combat.Kibo {
		return
	}
	c.remainder += sig.Count
	if c.remainder >= 2 {
		c.remainder %= 2
		ctx.Buff(combat.Buff{Key: "impatience.overlimit", Name: "迫不及待·超限强度", Target: "self", DurationMS: 15000, Overlimit: overlimitPercent[c.grade] / 100})
	}
}
