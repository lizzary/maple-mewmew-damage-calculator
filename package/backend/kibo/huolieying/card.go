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
		// 50015802 第 25 帧的 540005 仅启用奇波轨 36，角色轨 37 已静音。
		ctx.Buff(combat.Buff{Key: "huolieying.attack", Name: "烈火龙卷", Target: "self", KiboOnly: true,
			Attack: attackPercent / 100.0, DurationMS: attackDurationMS})
		ctx.AddMarks("fire", fireMarks)
	}
}
