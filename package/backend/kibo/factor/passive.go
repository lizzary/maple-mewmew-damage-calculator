package factor

import "maple/combat"

// Passive retains each bonus's scope: kibo, kibo and partner, or the party.
type Passive []combat.Buff

func (buffs Passive) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind != "equip" || sig.Slot != ctx.Slot() {
		return
	}
	for _, b := range buffs {
		grantPassive(ctx, b)
	}
}

// Stacks refreshes a whole group. Separate sources keep their own expiry.
type Stacks struct{ count, expires int }

func (s *Stacks) Add(now, limit, duration int) float64 {
	if now >= s.expires {
		s.count = 0
	}
	s.count = min(s.count+1, limit)
	s.expires = now + duration
	return float64(s.count)
}

func OwnDamage(ctx combat.Context, sig combat.Signal) bool {
	return sig.Kind == "hit" && sig.Kibo && sig.Slot == ctx.Slot() && sig.Damage > 0
}
