package wonderbazaar

import "maple/combat"

type card struct {
	grade, stacks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 一次普攻施放只叠一层，本次的多段命中及鬼手协同均享受加成。
	if sig.Kind != "cast" || sig.Slot != ctx.Slot() || sig.Action != combat.Light {
		return
	}
	const key = "wonderbazaar.crit"
	if !ctx.HasBuff(key) {
		c.stacks = 0
	}
	c.stacks = min(5, c.stacks+1)
	ctx.Buff(combat.Buff{
		Key: key, Name: "不思议集市", Target: "self", DurationMS: 3000,
		CritRate: float64(c.stacks) * critPercentPerStack[c.grade] / 100,
	})
}
