package bluesky

import "maple/combat"

type card struct {
	grade  int
	stacks int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	const key = "bluesky.might"
	switch sig.Kind {
	case "cast":
		if sig.Action != combat.Light {
			return
		}
		if !ctx.HasBuff(key) {
			c.stacks = 0
		}
		c.stacks = min(2, c.stacks+1)
		ctx.Buff(combat.Buff{
			Key: key, Name: "碧空之下·威势", Target: "self", DurationMS: 3000,
			BreakEfficiency: float64(c.stacks) * breakEfficiencyPercentPerStack[c.grade] / 100,
		})
	case "markConsume":
		if sig.Element != "wind" || c.stacks != 2 || !ctx.HasBuff(key) {
			return
		}
		c.stacks = 0
		ctx.RemoveBuff(key)
		ctx.Buff(combat.Buff{
			Key: "bluesky.attack", Name: "碧空之下·全队攻击", Target: "team",
			Attack: teamAttackPercent[c.grade] / 100, DurationMS: 24000,
		})
	}
}
