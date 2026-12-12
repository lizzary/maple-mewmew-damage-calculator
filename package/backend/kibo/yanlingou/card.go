package yanlingou

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ fireDamage float64 }

func newCard(level int) combat.Attachment {
	return card{fireDamage: (baseFireDamagePercent + extraFireDamageCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.EnergyBody(ctx)
	case "kibo":
		ctx.Buff(combat.Buff{Key: "yanlingou.fire", Name: "灼焰火环", Target: "team", Element: "fire",
			Damage: c.fireDamage, DurationMS: durationMS})
	}
}
