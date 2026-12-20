package huolieying

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "huolieying.eagleEye", Name: "鹰眼", Target: "self", KiboOnly: true,
			CritRate: eagleEyeCritPercent / 100.0, BreakEfficiency: eagleEyeBreakPercent / 100.0})
	case "kibo":
		ctx.AddMarks("fire", fireMarks)
	}
}
