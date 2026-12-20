package fengjianying

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "fengjianying.eagleEye", Name: "鹰眼", Target: "self", KiboOnly: true,
			CritRate: eagleEyeCritPercent / 100.0, BreakEfficiency: eagleEyeBreakPercent / 100.0})
	case "kibo":
		ctx.Buff(combat.Buff{Key: "fengjianying.break", Name: "风锐翼展", Target: "self", KiboOnly: true,
			BreakEfficiency: breakEfficiencyPercent / 100.0, DurationMS: durationMS})
		ctx.AddMarks("wind", 1)
	}
}
