package bluesky

import "maple/combat"

type card struct {
	grade, stacks int
	nextStack     int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	const key = "bluesky.might"
	switch sig.Kind {
	case "cast":
		if sig.Action != combat.Light || ctx.Now() < c.nextStack {
			return
		}
		c.nextStack = ctx.Now() + stackIntervalMS
		if !ctx.HasBuff(key) {
			c.stacks = 0
		}
		c.stacks = min(2, c.stacks+1)
		ctx.Buff(combat.Buff{
			Key: key, Name: "碧空之下·威势", Target: "self", DurationMS: 3000,
			BreakEfficiency: float64(c.stacks) * breakEfficiencyPercentPerStack[c.grade] / 100,
		})
	case "hit":
		// 19001901 在风超限（796，标签 43 和 32）结算后检查威势层数。
		// 条件 14,2 与夜栖鸮语、攀高的幼崽相同，推定要求携带者在场。
		// 耗尽两层后，重新获得两层所需时间已覆盖 19001901 的 100 毫秒间隔。
		if sig.Kibo || sig.Damage <= 0 || !sig.Overlimit || sig.Element != "wind" ||
			c.stacks != 2 || !ctx.HasBuff(key) || !ctx.Active() {
			return
		}
		c.stacks = 0
		ctx.RemoveBuff(key)
		ctx.Buff(combat.Buff{
			Key: "bluesky.attack", Name: "碧空之下·全队攻击", Target: "team", PartnerOnly: true, Unique: true,
			Attack: teamAttackPercent[c.grade] / 100, DurationMS: 24000,
		})
	}
}
