package yanzongbazhu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		// 特技视为命中唯一木桩。引火体质要求奇波自身造成伤害，本版没有该触发事件。
		ctx.Buff(combat.Buff{Key: "yanzongbazhu.breakTaken", Name: "架势被破坏效率提高·大", Target: "enemy", BreakTaken: breakTakenPercent / 100.0, DurationMS: durationMS})
	}
}
