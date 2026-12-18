package accumulation

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "battleStart" {
		return
	}
	// 19011001 首帧不执行，开战后一秒开始叠层；单场不脱战，满层后持续刷新。
	for stacks := 1; stacks <= 5; stacks++ {
		ctx.After(stacks*1000, func(ctx combat.Context) {
			ctx.Buff(combat.Buff{Key: "accumulation.attack", Name: "点滴积累·积累", Target: "self", Attack: float64(stacks) * attackPercentPerStack[c.grade] / 100})
		})
	}
}
