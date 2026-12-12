package fengyishijiu

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{}

func newCard(int) combat.Attachment { return card{} }
func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	// 羽毛爆发的短暂延迟按奇波瞬发处理。
	public.BuffPair(ctx, combat.Buff{Key: "fengyishijiu.crit", Name: "疾风圣羽", CritRate: critPercent / 100.0, DurationMS: 16000})
	ctx.Buff(combat.Buff{Key: "fengyishijiu.windPressure", Name: "风压", Target: "self", Element: "wind", Damage: windDamagePercent / 100.0, DurationMS: 8000})
	ctx.Buff(combat.Buff{Key: "fengyishijiu.skyLord", Name: "天空领主", Target: "self", KiboOnly: true, DefensePenetration: selfPenetrationPercent / 100.0, DurationMS: 16000})
}
