package bustling

import "maple/combat"

type card struct{}

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "markGain" {
		return
	}
	ctx.Buff(combat.Buff{Key: "bustling." + sig.Element, Name: "热火朝天·全队攻击", Target: "team", DurationMS: 24000, Attack: attackPercentPerElement / 100.0})
}
