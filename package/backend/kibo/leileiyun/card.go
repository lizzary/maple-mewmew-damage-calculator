package leileiyun

import "maple/combat"

type card struct{ tier int }

func newCard(level int) combat.Attachment {
	return card{tier: level - 1}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "kibo":
		ctx.Buff(combat.Buff{Key: "leileiyun.cell", Name: "蓄变电芯", Target: "team", Unique: true, OwnerElement: "thunder",
			CritDamage: critDamagePercent / 100.0, DurationMS: durationMS})
	case "hit":
		if !sig.Kibo || sig.Action != combat.Kibo || sig.KiboContact != 1 || sig.Damage <= 0 {
			return
		}
		vulnerability := combat.ScalePercent(baseThunderVulnerabilityPercent, extraThunderVulnerabilityPer100AttackPercent[c.tier], extraThunderVulnerabilityCapPercent[c.tier], ctx.KiboBaseStats().Attack/100)
		ctx.Buff(combat.Buff{Key: "leileiyun.thunder", Name: "雷云种子", Target: "enemy", Unique: true, Element: "thunder",
			Vulnerability: vulnerability, DurationMS: durationMS})
	}
}
