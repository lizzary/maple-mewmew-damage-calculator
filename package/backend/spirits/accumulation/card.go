package accumulation

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "equip" {
		return
	}
	// The entire rotation is one encounter for all three party members.
	for stacks := 1; stacks <= 5; stacks++ {
		ctx.After(stacks*1000, func(ctx combat.Context) {
			ctx.Buff(combat.Buff{Key: "accumulation.attack", Name: "点滴积累·积累", Target: "self", Attack: float64(stacks) * attackPercentPerStack[c.grade] / 100})
		})
	}
}
