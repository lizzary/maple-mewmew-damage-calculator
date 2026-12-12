package yangmianhanlang

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	// 裂伤可触发针对持续伤害目标的增益；撕裂之爪不产生角色伤害。
	ctx.Buff(combat.Buff{Key: "yangmianhanlang.wound", Name: "裂伤", Target: "enemy", Status: combat.WoundTarget, DurationMS: woundDurationMS})
	ctx.AddMarks("earth", earthMarks)
}
