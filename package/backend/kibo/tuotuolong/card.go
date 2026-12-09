package tuotuolong

import "maple/combat"

type card struct {
	attack float64
}

func newCard(skillLevel int) combat.Attachment {
	return card{attack: (baseAttackPercent + extraAttackCap[skillLevel-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		ctx.Buff(combat.Buff{
			Key: "tuotuolong.refractiveSkin", Name: "折光表皮", Target: "team",
			Element: "light", OverlimitDamage: lightOverlimitDamagePercent / 100.0,
		})
	case "kibo":
		ctx.AddMarks("light", 1)
		ctx.Buff(combat.Buff{
			Key: "tuotuolong.attack", Name: "震地回响", Target: "team",
			Attack: c.attack, DurationMS: durationMS,
		})
	}
}
