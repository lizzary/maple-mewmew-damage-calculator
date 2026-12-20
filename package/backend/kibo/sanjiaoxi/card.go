package sanjiaoxi

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }
func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "equip" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "sanjiaoxi.hunter", Name: "资深猎手", Target: "self", KiboOnly: true, Requires: combat.BrokenTarget, Attack: hunterAttackPercent / 100.0})
	}
}
