package liyahu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "liyahu.crit", Name: "冰牙横扫", Target: "self", KiboOnly: true, CritRate: critPercent / 100.0, DurationMS: 16000})
	}
	// 獠牙仅在奇波攻击破韧目标时提高该次暴击伤害。
}
