package timeline

import "maple/combat"

// Ordinary combat, template_value attributes 110 and 226. All current
// characters share these rates. The backline rate is not exactly half.
const (
	maxEnergy              = 100
	energyTickMS           = 100
	activeEnergyPerSecond  = .4170
	reserveEnergyPerSecond = .2084
	hitShare               = .5
)

type energyRates struct{ general, attack, auto float64 }

// Attributes 105, 228 and 227 are separate additive bonuses. Wind marks
// (751) modify only 105. Replay and settlement use the same live values.
func (a *actor) energyRates() energyRates {
	r := energyRates{
		general: a.stats.EnergyRecharge + .004*float64(a.Marks("wind")),
		attack:  a.stats.AttackEnergyRecharge,
		auto:    a.stats.AutoEnergyRecharge,
	}
	for _, e := range a.buffs {
		if e.Target == "enemy" || !e.affects(a, false) {
			continue
		}
		r.general += e.EnergyRecharge
		r.attack += e.AttackEnergyRecharge
		r.auto += e.AutoEnergyRecharge
	}
	r.general, r.attack, r.auto = max(0, r.general), max(0, r.attack), max(0, r.auto)
	return r
}

// One battle clock for the whole party. Switching neither restarts the
// 100 ms period nor grants a free tick.
func (s *simulation) scheduleEnergyTick() {
	s.schedule(combat.BattleClock, energyTickMS, tick, s.regenerateEnergy)
}

func (s *simulation) regenerateEnergy() {
	for _, a := range s.actors {
		if a.energy >= maxEnergy {
			continue
		}
		rate := reserveEnergyPerSecond
		if a.Active() {
			rate = activeEnergyPerSecond
		}
		a.RestoreFixedEnergy(rate * (energyTickMS / 1000.0) * (1 + a.energyRates().auto))
	}
	s.scheduleEnergyTick()
}

// Only a hit by the current lead shares recoverSP. Each teammate receives
// half of the amplified amount before the attacker's cap, with no second
// multiplier. An off-field summon still credits its own caster.
func (a *actor) recoverOnHit(base float64) {
	if base <= 0 { // includes combat.Missing
		return
	}
	r := a.energyRates()
	gain := base * (1 + r.general + r.attack)
	a.RestoreFixedEnergy(gain)
	if a.Active() {
		for _, member := range a.actors {
			if member != a {
				member.RestoreFixedEnergy(gain * hitShare)
			}
		}
	}
}

func (a *actor) RestoreFixedEnergy(points float64) {
	// Repeated fractional ticks can leave a mathematically full gauge a
	// few floating-point units short. Do not round ordinary gains per hit.
	a.energy = max(0, a.energy+points)
	if a.energy >= maxEnergy-1e-10 {
		a.energy = maxEnergy
	}
}

func (a *actor) RestoreEnergy(points float64) {
	if points > 0 {
		points *= 1 + a.energyRates().general
	}
	a.RestoreFixedEnergy(points)
}

func (a *actor) RestoreActiveEnergy(points float64) {
	a.actors[a.active].RestoreEnergy(points)
}

func (a *actor) RestoreTeamEnergy(element string, points float64) {
	a.grantTeamEnergy(element, points, (*actor).RestoreEnergy)
}

func (a *actor) RestoreFixedTeamEnergy(element string, points float64) {
	a.grantTeamEnergy(element, points, (*actor).RestoreFixedEnergy)
}

func (a *actor) grantTeamEnergy(element string, points float64, grant func(*actor, float64)) {
	for _, member := range a.actors {
		if element == "" || member.HasElement(element) {
			grant(member, points)
		}
	}
}
