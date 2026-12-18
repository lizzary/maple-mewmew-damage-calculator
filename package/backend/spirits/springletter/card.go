package springletter

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19005900 仅响应风引爆标签 796。
	if sig.Kind != combat.BeforeHit || sig.Slot != ctx.Slot() || sig.Kibo || sig.Damage <= 0 ||
		!sig.Overlimit || sig.SecondaryOverlimit || sig.Element != "wind" {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "springletter.damage", Name: "桃芳春笺", Target: "self", DurationMS: 12000,
		Element: "wind", Damage: windDamagePercent[c.grade] / 100,
	})
}
