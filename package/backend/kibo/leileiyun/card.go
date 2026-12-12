package leileiyun

import "maple/combat"

type card struct{ vulnerability float64 }

func newCard(level int) combat.Attachment {
	return card{vulnerability: (baseThunderVulnerabilityPercent + extraThunderVulnerabilityCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "leileiyun.thunder", Name: "雷云种子", Target: "enemy", Element: "thunder",
		Vulnerability: c.vulnerability, DurationMS: durationMS})
	ctx.Buff(combat.Buff{Key: "leileiyun.cell", Name: "蓄变电芯", Target: "team", OwnerElement: "thunder",
		CritDamage: critDamagePercent / 100.0, DurationMS: durationMS})
}
