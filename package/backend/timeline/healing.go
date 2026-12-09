package timeline

import "maple/combat"

func (a *actor) Heal(h combat.Heal) {
	outgoing := a.stats.HealingBonus
	for _, effect := range a.buffs {
		if effect.applies(a) {
			outgoing += effect.HealingBonus
		}
	}
	for _, member := range a.actors {
		if h.TargetSlot != 0 && member.slot != h.TargetSlot {
			continue
		}
		var incoming float64
		for _, effect := range a.buffs {
			if effect.applies(member) {
				incoming += effect.HealingReceived
			}
		}
		amount := (h.Amount + member.MaxHP()*h.RecipientHPFraction) * (1 + outgoing) * (1 + incoming)
		if h.Amount == combat.Missing {
			amount = combat.Missing
		}
		a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: "heal", Name: h.Name, Slot: a.slot, TargetSlot: member.slot, Healing: amount})
		a.broadcast(combat.Signal{Kind: "heal", Slot: a.slot, TargetSlot: member.slot, Action: h.Action, Name: h.Name})
	}
}
