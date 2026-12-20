// Package factor implements shared kibo factor event handling.
package factor

import "maple/combat"

// Only unconditional stats of the equipped kibo belong to its loadout.
// Team auras and partner bonuses participate in the combat calculation.
func grantPassive(ctx combat.Context, b combat.Buff) {
	b.Loadout = b.KiboOnly && b.Target == "self" && b.DurationMS == 0 &&
		b.Action == "" && !b.BossOnly && b.Requires == ""
	ctx.Buff(b)
}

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
		grantPassive(ctx, b)
	}
}
