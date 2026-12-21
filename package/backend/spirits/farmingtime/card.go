package farmingtime

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "cast" || (sig.Action != combat.Entry && sig.Action != combat.Exit) {
		return
	}
	// 19007805 注入 Player（100）。盾随主控转移，公式 305、263 均取首位施盾者。
	ctx.Buff(combat.Buff{
		Key: "farmingtime.shield", Name: "耕种之时·护盾", Target: "active", Unique: true, MaxStacks: maxStacks,
		Shield: ctx.MaxHP() * shieldPercent[c.grade] / 100, ShieldCap: ctx.MaxHP(),
	})
}
