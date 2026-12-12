package thrift

import "maple/combat"

type card struct {
	grade  int
	stacks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "cast" || sig.Slot != ctx.Slot() || sig.Action != combat.Heavy {
		return
	}
	const key = "thrift.earth"
	if !ctx.HasBuff(key) {
		c.stacks = 0
	}
	c.stacks = min(4, c.stacks+1)
	ctx.Buff(combat.Buff{Key: key, Name: "精打细算", Target: "self", Element: "earth", Damage: float64(c.stacks) * earthDamagePerStack[c.grade] / 100, DurationMS: 5000})
}
