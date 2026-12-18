package futurestar

import "maple/combat"

type card struct {
	grade   int
	stacks  int
	expires int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19009601 的触发器 5 在施放时生效，枫糖两段 E 各叠一层。
	if sig.Kind != "cast" || sig.Action != combat.E || sig.Slot != ctx.Slot() {
		return
	}
	// 文案未注明各层独立计时，按再次触发时刷新整组持续时间处理。
	if ctx.Now() >= c.expires {
		c.stacks = 0
	}
	c.stacks = min(c.stacks+1, maxStacks)
	c.expires = ctx.Now() + durationMS
	ctx.Buff(combat.Buff{
		Key: "futurestar.attack", Name: "未来之星", Target: "team",
		Attack: float64(c.stacks) * attackPercent[c.grade] / 100, DurationMS: durationMS,
	})
}
