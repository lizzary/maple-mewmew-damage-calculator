package rongyishu

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	// 温暖绒毛限定普通奇波技能，特技与合击不享受该加成。
	if sig.Slot != ctx.Slot() || sig.Kind != "hit" || !sig.Kibo || sig.Action != combat.Kibo {
		return
	}
	switch sig.KiboContact {
	case dischargeStart:
		ctx.KiboBurstOnce("thunder", ctx.ConsumeMarks("thunder", thunderMarksConsumed))
	case vulnerabilityContact:
		ctx.Buff(combat.Buff{Key: "rongyishu.vulnerability", Name: "过载放电", Target: "enemy", Unique: true,
			Element: "thunder", Vulnerability: thunderVulnerabilityPercent / 100.0, DurationMS: vulnerabilityDurationMS})
	}
}
