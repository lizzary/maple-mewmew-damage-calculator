package xingguangyinli

import "maple/combat"

type card struct{}

func newCard() combat.Attachment { return &card{} }

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 536001001 监听事件 6（停技）且要求标签 14，计时从特技收招开始。
	if sig.Kind == combat.KiboEnd && sig.Slot == ctx.Slot() {
		ctx.Buff(combat.Buff{Key: key, Name: name, Target: "self", KiboOnly: true, EnergyRecharge: energyRechargePercent / 100.0, DurationMS: durationMS})
	}
}
