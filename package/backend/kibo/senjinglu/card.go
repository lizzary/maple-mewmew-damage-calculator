package senjinglu

import "maple/combat"

type card struct{ attack float64 }

func newCard(level int) combat.Attachment {
	return card{attack: (baseAttackPercent + extraAttackCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 森林祝福监听全队实际获得的木印记，印记满时不刷新。
	if sig.Kind == "markGain" && sig.Element == "wood" {
		ctx.Buff(combat.Buff{Key: "senjinglu.blessing", Name: "森林祝福", Target: "team", OwnerElement: "wood",
			OverlimitCritRate: overlimitCritRatePercent / 100.0, DurationMS: blessingDurationMS})
		return
	}
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "senjinglu.bind", Name: "束缚", Target: "enemy", DurationMS: bindDurationMS})
	ctx.Buff(combat.Buff{Key: "senjinglu.attack", Name: "森境束缚", Target: "team", OwnerElement: "wood",
		Attack: c.attack, DurationMS: durationMS})
	ctx.AddMarks("wood", 1)
}
