// Package factor implements shared kibo factor event handling.
package factor

import "maple/combat"

// OnEquip applies permanent kibo bonuses. A team aura with the same key is
// shared across sources, but signature-only and general bonuses have distinct keys.
type OnEquip []combat.Buff

func (effects OnEquip) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "equip" || sig.Slot != ctx.Slot() {
		return
	}
	for _, b := range effects {
		if b.BossOnly && !ctx.TargetState().Boss {
			continue
		}
		if b.Target == "team" && ctx.HasBuff(b.Key) {
			continue
		}
		b.KiboOnly = true
		ctx.Buff(b)
	}
}
