package timeline

import "maple/combat"

func (a *actor) Heal(h combat.Heal) {
	fromKibo := h.Kibo || h.Action == combat.Kibo
	outgoing := a.stats.HealingBonus
	if fromKibo {
		outgoing = 0
	}
	for _, effect := range a.buffs {
		if effect.affects(a, fromKibo) && (effect.Action == "" || effect.Action == h.Action) {
			outgoing += effect.HealingBonus
		}
	}
	for _, member := range a.actors {
		if h.TargetSlot != 0 && member.slot != h.TargetSlot {
			continue
		}
		var incoming, kiboIncoming float64
		for _, effect := range a.buffs {
			if effect.affects(member, false) {
				incoming += effect.HealingReceived
			}
			if h.IncludeKibo && effect.affects(member, true) {
				kiboIncoming += effect.HealingReceived
			}
		}
		// Each kibo has its own HP pool. No second character heal signal is emitted.
		if h.IncludeKibo && member.build.Kibo != nil {
			fraction := h.RecipientHPFraction
			if h.Amount > 0 {
				if hp := member.KiboStats().HP; hp > 0 {
					fraction += h.Amount / hp
				}
			}
			if fraction > 0 {
				member.SetKiboHPFraction(h.Name, member.kiboHP+fraction*(1+outgoing)*(1+kiboIncoming))
			}
		}
		amount := (h.Amount + member.MaxHP()*h.RecipientHPFraction) * (1 + outgoing) * (1 + incoming)
		if h.Amount == combat.Missing {
			amount = combat.Missing
		}
		a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: "heal", Name: h.Name, Slot: a.slot, TargetSlot: member.slot, Healing: amount, Kibo: fromKibo})
		a.broadcast(combat.Signal{Kind: "heal", Slot: a.slot, TargetSlot: member.slot, Action: h.Action, Name: h.Name, Kibo: fromKibo})
	}
}
