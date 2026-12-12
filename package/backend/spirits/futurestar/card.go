package futurestar

import "maple/combat"

type card struct {
	grade   int
	stacks  int
	expires int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 公测星鸣技对应本项目 E，枫糖的两段旋风各算一次施放。
	if sig.Kind != "action" || sig.Action != combat.E || sig.Slot != ctx.Slot() {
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
