package farmingtime

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() || sig.Kind != "action" || (sig.Action != combat.Entry && sig.Action != combat.Exit) {
		return
	}
	// 技能未标注护盾时限，木桩无受击消耗，同一携带者再次施放时刷新。
	ctx.Buff(combat.Buff{
		Key: "farmingtime.shield", Name: "耕种之时·护盾", Target: "team",
		Shield: ctx.MaxHP() * shieldPercent[c.grade] / 100,
	})
}
