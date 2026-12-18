package dreamvows

import "maple/combat"

type card struct {
	grade                int
	stacks               int
	nextTrigger, expires int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19010001 要求暗伤标签 39，借用主控元素的连击真伤没有此标签。
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Kibo || sig.True || sig.Element != "dark" || sig.Damage <= 0 || ctx.Now() < c.nextTrigger {
		return
	}
	now := ctx.Now()
	if now >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(maxStacks, c.stacks+1)
	c.nextTrigger, c.expires = now+intervalMS, now+durationMS
	ctx.Buff(combat.Buff{
		Key: "dreamvows.attack", Name: "一梦千约·全队攻击", Target: "team",
		DurationMS: durationMS, Attack: float64(c.stacks) * attackPercentPerStack[c.grade] / 100,
	})
}
