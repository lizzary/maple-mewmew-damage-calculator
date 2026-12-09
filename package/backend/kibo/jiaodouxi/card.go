package jiaodouxi

import "maple/combat"

type card struct {
	attack float64
}

func newCard(level int) combat.Attachment {
	return card{attack: (baseAttackPercent + extraAttackCap[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 角斗者与资深猎手只影响奇波自己的攻击。
	if sig.Kind == "kibo" && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: "jiaodouxi.attack", Name: "角斗重锤", Target: "self", KiboOnly: !ctx.HasElement("earth"), Attack: c.attack, DurationMS: durationMS})
	}
}
