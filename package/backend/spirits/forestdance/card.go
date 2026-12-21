package forestdance

import "maple/combat"

type card struct {
	grade int
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19010801 监听事件 5（入场 22 或留场 8），本次星携技也能获得加成。
	if sig.Kind == "cast" && sig.Slot == ctx.Slot() && (sig.Action == combat.Entry || sig.Action == combat.Exit) {
		ctx.Buff(combat.Buff{Key: "forestdance.team", Name: "林间舞会", Target: "team", PartnerOnly: true, Unique: true, DurationMS: 24000, Damage: damagePercent[c.grade] / 100, Reduction: reductionPercent[c.grade] / 100})
	}
}
