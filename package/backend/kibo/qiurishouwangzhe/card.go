package qiurishouwangzhe

import "maple/combat"

type card struct{}

func newCard(int) combat.Attachment { return card{} }

func (card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{Key: "qiurishouwangzhe.mind", Name: "心眼", Target: "self", KiboOnly: true,
			CritDamage: kiboCritDamagePercent / 100.0})
	case "hit":
		if !sig.Kibo || sig.Action != combat.Kibo || sig.KiboContact != 1 || sig.Damage <= 0 {
			return
		}
		ctx.Buff(combat.Buff{Key: "qiurishouwangzhe.earth", Name: "镰舞风暴", Target: "enemy", Unique: true, Element: "earth",
			Vulnerability: earthVulnerabilityPercent / 100.0, DurationMS: durationMS})
	}
}
