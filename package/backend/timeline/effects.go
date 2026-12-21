package timeline

import (
	"maple/combat"
	"slices"
)

// A lingering copy targets one slot. The source field identifies the caster
// even for a lingering copy owned by a different character.
type effect struct {
	combat.Buff
	source     *actor
	periodic   *periodicState
	lingerSlot int
	id         int // EffectRecord.ID in the run report
}

func (a *actor) Buff(b combat.Buff) {
	a.grantBuff(b, combat.EffectClock)
}

func (a *actor) grantBuff(b combat.Buff, clock combat.Clock) {
	e := a.putEffect(b, 0, clock, nil)
	if e.grantsShield() {
		for _, member := range a.actors {
			if e.affects(member, false) {
				a.broadcast(combat.Signal{Kind: "shield", Slot: a.slot, TargetSlot: member.slot, Action: a.resolvingAction})
			}
		}
	}
}

// A kibo can grant a shield even when its HP panel (and thus the shield amount) is unknown.
func (e *effect) grantsShield() bool {
	return e.Shield > 0 || e.Shield == combat.Missing
}
func (a *actor) RemoveBuff(key string) {
	a.buffs = slices.DeleteFunc(a.buffs, func(e *effect) bool {
		if e.source != a || e.Key != key {
			return false
		}
		e.cancelPeriodic()
		a.endRecord(e, "remove")
		e.emit("buffEnd")
		return true
	})
}
func (a *actor) putEffect(b combat.Buff, lingerSlot int, clock combat.Clock, periodic *periodicState) *effect {
	s := a.simulation
	source := a
	var previous combat.Buff
	if i := a.replaceIndex(b, lingerSlot); i >= 0 {
		e := s.buffs[i]
		if b.Unique && b.MaxStacks == 0 && b.DurationMS == 0 && e.DurationMS == 0 {
			return e
		}
		if b.MaxStacks > 0 && !b.Coexist {
			previous, source = e.Buff, e.source
		}
		if e.periodic != periodic {
			e.cancelPeriodic()
		}
		s.endRecord(e, "replace")
		s.buffs = slices.Delete(s.buffs, i, i+1)
	}
	b = b.StackOn(previous)
	e := &effect{Buff: b, source: source, lingerSlot: lingerSlot, periodic: periodic}
	s.startRecord(e)
	s.buffs = append(s.buffs, e)
	e.emit("buffStart")
	if b.DurationMS > 0 {
		s.schedule(clock, b.DurationMS, expiry, func() {
			i := slices.Index(s.buffs, e)
			if i < 0 {
				return
			} // replaced before this expiry
			s.buffs = slices.Delete(s.buffs, i, i+1)
			s.endRecord(e, "expire")
			e.emit("buffEnd")
			if e.LingerMS > 0 && e.Target == "active" {
				e.linger(s.active + 1)
			}
		})
	}
	return e
}

func (a *actor) replaceIndex(b combat.Buff, lingerSlot int) int {
	if b.Coexist && b.MaxStacks == 0 {
		return -1
	}
	oldest, count := -1, 0
	for i, e := range a.buffs {
		if e.Key != b.Key || e.lingerSlot != lingerSlot || e.TargetSlot != b.TargetSlot {
			continue
		}
		if e.source != a && !(b.Unique && e.Unique) {
			continue
		}
		if !b.Coexist {
			return i
		}
		if oldest < 0 {
			oldest = i
		}
		count++
		if count >= b.MaxStacks {
			return oldest
		}
	}
	return -1
}
func (e *effect) emit(kind string) {
	a := e.source
	a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: kind, Slot: a.slot, Name: e.Name,
		BuffKey: e.Key, DurationMS: e.DurationMS, Target: e.Target, TargetSlot: max(e.lingerSlot, e.TargetSlot), Shield: e.Shield, EffectID: e.id})
}
func (e *effect) linger(slot int) {
	b := e.Buff
	b.DurationMS = b.LingerMS
	b.LingerMS = 0
	e.source.putEffect(b, slot, combat.EffectClock, nil)
}
func (s *simulation) leaveField(outgoing *actor) {
	for _, e := range slices.Clone(s.buffs) {
		if e.LingerMS > 0 && e.Target == "active" {
			e.linger(outgoing.slot)
		}
	}
}
func (a *actor) HasElement(element string) bool {
	return slices.Contains(a.def.Elements, element)
}
func (a *actor) BaseDefense() float64 {
	return a.stats.Defense*(1+a.stats.DefenseBonus) + a.stats.DefenseFlat
}

func (a *actor) Defense() float64 {
	var bonus float64
	for _, e := range a.buffs {
		if !e.KiboOnly && e.applies(a) {
			bonus += e.Defense
		}
	}
	return a.BaseDefense() * (1 + bonus)
}
func (e *effect) affects(a *actor, kibo bool) bool {
	if !kibo {
		return !e.KiboOnly && e.applies(a)
	}
	// Personal character effects, including loadout bonuses, stay with
	// the character. Explicit kibo, team and enemy effects can affect pets.
	if e.PartnerOnly || (!e.KiboOnly && e.Target != "team" && e.Target != "enemy") {
		return false
	}
	return e.appliesTo(a, true)
}

func (s *simulation) hasTargetCondition(cond combat.TargetCondition) bool {
	if cond == combat.BrokenTarget {
		return s.result.Target.Broken
	}
	if cond == combat.DOTTarget && s.TimeMS(combat.EffectClock) < s.dotUntil {
		return true
	}
	for _, e := range s.buffs {
		if e.Target == "enemy" && (e.Status == cond || cond == combat.DOTTarget && e.Status == combat.WoundTarget) {
			return true
		}
	}
	return false
}

func (e *effect) applies(a *actor) bool { return e.appliesTo(a, e.KiboOnly) }
func (e *effect) appliesTo(a *actor, kibo bool) bool {
	if e.Requires != "" && !a.hasTargetCondition(e.Requires) {
		return false
	}
	if e.KiboOnly && a.build.Kibo == nil {
		return false
	}
	if e.TargetSlot != 0 && e.TargetSlot != a.slot {
		return false
	}
	hasElement := a.HasElement
	if kibo {
		hasElement = func(element string) bool { return a.kibo.KiboElement == element || a.kibo.KiboSecondary == element }
	}
	if e.OwnerElement != "" && !hasElement(e.OwnerElement) && (e.AlternateOwnerElement == "" || !hasElement(e.AlternateOwnerElement)) {
		return false
	}
	if e.lingerSlot != 0 {
		if e.lingerSlot != a.slot {
			return false
		}
		// Returning to a field reactivates its main buff without double counting.
		if a.Active() {
			for _, other := range a.buffs {
				if other.source == e.source && other.Key == e.Key && other.lingerSlot == 0 {
					return false
				}
			}
		}
		return true
	}
	switch e.Target {
	case "team", "enemy":
		return true
	case "active":
		return a.Active()
	default:
		return e.source == a
	}
}
func (a *actor) HasActiveBuff(key string) bool {
	return a.actors[a.active].HasBuff(key)
}

func (a *actor) HasBuff(key string) bool {
	return a.activeEffect(key) != nil
}

func (a *actor) BuffStacks(key string) int {
	if e := a.activeEffect(key); e != nil {
		return e.Stacks
	}
	return 0
}

func (a *actor) activeEffect(key string) *effect {
	for _, e := range a.buffs {
		if e.Key == key && e.applies(a) {
			return e
		}
	}
	return nil
}
func (a *actor) BaseOverlimit() float64 {
	base := a.stats.Overlimit
	for _, e := range a.buffs {
		if e.Loadout && e.OverlimitFlat != 0 && e.affects(a, false) {
			base += e.OverlimitFlat
		}
	}
	return base
}
