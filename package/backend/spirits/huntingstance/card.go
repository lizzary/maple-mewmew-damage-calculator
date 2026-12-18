package huntingstance

import "maple/combat"

type card struct{ grade int }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 19005500 限定引爆标签 196、796，火持续伤害 195 不刷新。
	if sig.Kind != combat.BeforeHit || sig.Slot != ctx.Slot() || sig.Kibo || sig.Damage <= 0 ||
		!sig.Overlimit || sig.SecondaryOverlimit || (sig.Element != "fire" && sig.Element != "wind") {
		return
	}
	ctx.Buff(combat.Buff{
		Key: "huntingstance.damage", Name: "狩猎姿态", Target: "self", DurationMS: 16000,
		Element: "fire", Damage: fireDamagePercent[c.grade] / 100,
	})
}
