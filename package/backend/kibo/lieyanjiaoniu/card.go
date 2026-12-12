package lieyanjiaoniu

import (
	"maple/combat"
	"maple/kibo/public"
)

type card struct{ attack float64 }

func newCard(level int) combat.Attachment {
	return card{attack: (baseAttackPercent + extraAttackCapPercent[level-1]) / 100}
}

func (c card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Slot != ctx.Slot() {
		return
	}
	switch sig.Kind {
	case "equip":
		public.ElementalHorn(ctx)
	case "kibo":
		public.BuffPair(ctx, combat.Buff{Key: "lieyanjiaoniu.attack", Name: "烈焰冲击", Attack: c.attack, DurationMS: durationMS})
	}
}
