package dreamvows

import "maple/combat"

type card struct{ grade, nextTrigger int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19010001 要求暗伤标签 39，借用主控元素的连击真伤没有此标签。
	if sig.Kind != "hit" || sig.Slot != ctx.Slot() || sig.Kibo || sig.True || sig.Element != "dark" || sig.Damage <= 0 || ctx.Now() < c.nextTrigger {
		return
	}
	c.nextTrigger = ctx.Now() + intervalMS
	ctx.Buff(combat.Buff{
		Key: "dreamvows.attack", Name: "一梦千约·全队攻击", Target: "team", PartnerOnly: true, Unique: true,
		DurationMS: durationMS, Attack: attackPercentPerStack[c.grade] / 100, MaxStacks: maxStacks,
	})
}
