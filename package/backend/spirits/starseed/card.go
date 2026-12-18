package starseed

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19007601、19007606 均监听施放结束，空奇波没有 KiboEnd。
	if sig.Slot == ctx.Slot() && (sig.Kind == combat.KiboEnd || sig.Kind == "action" && sig.Action == combat.E) {
		ctx.Buff(combat.Buff{Key: "starseed.fire", Name: "星之种", Target: "self", Element: "fire", Damage: fireDamagePercent[c.grade] / 100, DurationMS: 8000})
	}
}
