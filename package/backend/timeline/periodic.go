package timeline

import "maple/combat"

type periodicState struct {
	stacks, expires int
}

// Removal and replacement invalidate queued ticks. Natural expiry leaves
// the final tick at the deadline intact.
func (e *effect) cancelPeriodic() {
	if e.periodic != nil {
		e.periodic.expires = -1
	}
}

func (a *actor) ApplyPeriodic(d combat.PeriodicDamage) {
	if d.IntervalMS <= 0 || d.DurationMS <= 0 {
		return
	}
	add, limit := max(1, d.StacksPerApply), max(1, d.MaxStacks)
	expires := a.Now() + d.DurationMS
	for _, e := range a.buffs {
		if e.periodic == nil || e.Key != d.Key {
			continue
		}
		if d.BlockReapply {
			return
		}
		if limit > 1 {
			// 14003 and the two poison assets keep the first source and
			// tick cadence, even if a different slot supplies the next stack.
			state := e.periodic
			state.stacks = min(limit, state.stacks+add)
			state.expires = expires
			b := e.Buff
			b.DurationMS = d.DurationMS
			e.source.putEffect(b, 0, combat.EffectClock, state)
			return
		}
		break // 14002 replaces the old source, snapshot and cadence.
	}

	state := &periodicState{stacks: min(limit, add), expires: expires}
	b := combat.Buff{Key: d.Key, Name: d.Name, Target: "enemy", Status: d.Status, Unique: true, DurationMS: d.DurationMS}
	a.putEffect(b, 0, combat.EffectClock, state)
	hit := d.Hit
	hit.Name, hit.Periodic = d.Name, true
	// These statuses all have snapshot=true. Capture only the attacker,
	// without the direct action's modifiers. Enemy effects stay live.
	source, _ := a.attackPanel(hit, "", true)
	var tick func(combat.Context)
	tick = func(ctx combat.Context) {
		if ctx.Now() > state.expires {
			return
		}
		h := hit
		h.Ratio *= float64(state.stacks)
		a.hit(h, &source)
		if ctx.Now() < state.expires {
			ctx.After(d.IntervalMS, tick)
		} else if d.FinalRatio > 0 {
			h.Ratio = d.FinalRatio
			a.hit(h, &source)
		}
	}
	a.After(d.IntervalMS, tick)
}
