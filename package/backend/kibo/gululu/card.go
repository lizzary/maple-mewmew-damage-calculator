package gululu

import "maple/combat"

type card struct{ vulnerability float64 }

func newCard(level int) combat.Attachment {
	return card{vulnerability: (baseDarkVulnerabilityPercent + extraDarkVulnerabilityCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "kibo" || sig.Slot != ctx.Slot() {
		return
	}
	ctx.Buff(combat.Buff{Key: "gululu.dark", Name: "菇噜噜噜", Target: "enemy", Element: "dark",
		Vulnerability: c.vulnerability, DurationMS: durationMS})
	ctx.Buff(combat.Buff{Key: "gululu.slow", Name: "菇噜噜噜·减速", Target: "enemy", MoveSpeed: -slowPercent / 100.0, DurationMS: slowDurationMS})
	ctx.Buff(combat.Buff{Key: "gululu.aura", Name: "幽暗氛围", Target: "self", Element: "dark",
		Damage: darkDamagePercent / 100.0, DurationMS: traitDurationMS})
}
