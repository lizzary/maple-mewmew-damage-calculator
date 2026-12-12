package dianyinhua

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ thunderDamage float64 }

func newCard(level int) combat.Attachment {
	return card{thunderDamage: (baseThunderDamagePercent + extraThunderDamageCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.FlowerSpirit(ctx, "dianyinhua")
	case "kibo":
		// “自身外友方”包括搭档，仅排除这只电音花。
		for slot := 1; slot <= ctx.TeamSize(); slot++ {
			ctx.Buff(combat.Buff{Key: "dianyinhua.thunder", Name: "雷音乐章", Target: "team", TargetSlot: slot,
				PartnerOnly: slot == ctx.Slot(), Element: "thunder", Damage: c.thunderDamage, DurationMS: durationMS})
		}
		ctx.AddMarks("thunder", 1)
	}
}
