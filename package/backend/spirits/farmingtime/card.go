package farmingtime

import "maple/combat"

type card struct{ grade, stacks int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "cast" || (sig.Action != combat.Entry && sig.Action != combat.Exit) {
		return
	}
	// 19007805 以公式 305 加盾，12 取 B=-1 无时限，263 取 C=10000 限制总盾量。
	// 木桩不扣盾，同一持有者至多叠 10 层。
	c.stacks = min(maxStacks, c.stacks+1)
	ctx.Buff(combat.Buff{
		Key: "farmingtime.shield", Name: "耕种之时·护盾", Target: "team",
		Shield: ctx.MaxHP() * min(1, float64(c.stacks)*shieldPercent[c.grade]/100),
	})
}
