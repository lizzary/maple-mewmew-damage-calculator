package senfufu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "battleStart", "enterField":
		ctx.Buff(combat.Buff{Key: "senfufu.entry", Name: "机灵可爱", Target: "self", KiboOnly: true,
			Attack: entryPercent / 100.0, BreakEfficiency: entryPercent / 100.0, DurationMS: durationMS})
	case "kibo":
		// 起手耗印提高自身暴伤，不引爆木超限。
		if ctx.ConsumeMarks("wood", woodMarksConsumed) > 0 {
			ctx.Buff(combat.Buff{Key: "senfufu.critDamage", Name: "荆棘领域", Target: "self", KiboOnly: true,
				CritDamage: critDamagePercent / 100.0, DurationMS: durationMS})
		}
	}
}
