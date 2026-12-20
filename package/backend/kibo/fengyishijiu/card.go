package fengyishijiu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	if sig.Kind == combat.BeforeHit && sig.Kibo && sig.Name == blastName && !ctx.HasBuff("fengyishijiu.crit") {
		combat.BuffPair(ctx, combat.Buff{Key: "fengyishijiu.crit", Name: "疾风圣羽", CritRate: critPercent / 100.0, DurationMS: buffDurationMS})
	}
	if sig.Kind != "kibo" {
		return
	}
	combat.BuffPair(ctx, combat.Buff{Key: "fengyishijiu.windPressure", Name: "风压", Target: "self", Element: "wind", Damage: windDamagePercent / 100.0, DurationMS: windDurationMS})
	ctx.Buff(combat.Buff{Key: "fengyishijiu.skyLord", Name: "天空领主", Target: "self", KiboOnly: true, DefensePenetration: selfPenetrationPercent / 100.0, DurationMS: buffDurationMS})
}
