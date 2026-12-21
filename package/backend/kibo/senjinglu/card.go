package senjinglu

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 森林祝福监听全队实际获得的木印记，印记满时不刷新。
	if sig.Kind == "markGain" && sig.Element == "wood" {
		ctx.Buff(combat.Buff{Key: "senjinglu.blessing", Name: "森林祝福", Target: "team", Unique: true, OwnerElement: "wood",
			OverlimitCritRate: overlimitCritRatePercent / 100.0, DurationMS: blessingDurationMS})
		return
	}
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "kibo":
		attack := combat.ScalePercent(baseAttackPercent, extraAttackPer100AttackPercent[c.tier], extraAttackCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
		ctx.Buff(combat.Buff{Key: "senjinglu.attack", Name: "森境束缚", Target: "team", Unique: true, OwnerElement: "wood",
			Attack: attack, DurationMS: durationMS})
		ctx.AddMarks("wood", woodMarks)
	case "hit":
		// 束缚来自第二段藤蔓弹体。
		if sig.Kibo && sig.Action == combat.Kibo && sig.KiboContact == hitCount && sig.Damage > 0 {
			ctx.Buff(combat.Buff{Key: "senjinglu.bind", Name: "束缚", Target: "enemy", Unique: true, DurationMS: bindDurationMS})
		}
	}
}
