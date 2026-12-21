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

// Attributes 105, 228 and 227 are separate additive bonuses.
func (a *actor) energyRates(kibo bool) energyRates {
	base := &a.stats
	if kibo {
		base = &a.kiboStats
	}
	r := energyRates{
		general: base.EnergyRecharge,
		attack:  base.AttackEnergyRecharge,
		auto:    base.AutoEnergyRecharge,
	}
	if !kibo {
		// 疾风 750 的队伍标签 1001 仅复制给角色，751 提高星决蓄能效率。
		r.general += .004 * float64(a.Marks("wind"))
	}
	for _, e := range a.buffs {
		if e.Target == "enemy" || e.Action != "" || e.Element != "" || !e.affects(a, kibo) {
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
	const seconds = energyTickMS / 1000.0
	for _, a := range s.actors {
		// 按搭档主控状态选模板 110/226。后台 226 与角色相同，
		// 前台 110 按物种取值。两条能量槽独立判满。
		rate, kiboRate := reserveEnergyPerSecond, reserveEnergyPerSecond
		if a.Active() {
			rate, kiboRate = activeEnergyPerSecond, a.kiboStats.EnergyPerSecond
		}
		if a.energy < maxEnergy {
			a.RestoreFixedEnergy(rate * seconds * (1 + a.energyRates(false).auto))
		}
		if a.kiboHP > 0 && a.kiboEnergy < a.kiboMaxEnergy {
			// calculateCnSp(auto) 两次定点乘法，先按时间步，再乘自动增幅。
			step := spUnits(kiboRate) * spUnits(seconds) / spScale
			step = step * (spScale + spUnits(a.energyRates(true).auto)) / spScale
			a.creditKiboEnergy(float32(step) / spScale)
		}
	}
	s.scheduleEnergyTick()
}

// Only a hit by the current lead shares recoverSP. Each teammate receives
// half of the amplified amount before the attacker's cap, with no second
// multiplier. An off-field summon still credits its own caster.
func (a *actor) recoverOnHit(hit combat.Resource) {
	if hit.EnergyGain <= 0 { // includes combat.Missing
		return
	}
	r := a.energyRates(false)
	gain := hit.EnergyGain * (1 + r.general + r.attack)
	a.RestoreFixedEnergy(gain)
	if a.Active() {
		for _, member := range a.actors {
			if member != a {
				member.RestoreFixedEnergy(gain * hitShare)
			}
			// 《蓝原数据机制导论》7.1.1：主控命中给每只伴战奇波
			// 全额 petRecoverSP，各自读取 105、228，独立于角色增幅。
			member.recoverKiboOnHit(hit.KiboEnergyGain, hit.Hits)
		}
	}
}

// 公测 MyFloat 使用 Q16。数值来源见 cnCombatCalculations.js 的
// calculateCnSp、settleCnHitSp 和 verifiedCombatFormulaRuntime.js 的 qFromFloat。
const spScale = 1 << 16

func spUnits(v float64) int64 {
	return int64(float32(v) * spScale)
}

func (a *actor) recoverKiboOnHit(total float64, hits int) {
	if total <= 0 || a.kiboHP <= 0 || a.kiboEnergy >= a.kiboMaxEnergy {
		return
	}
	r := a.energyRates(true)
	hits = max(1, hits)
	// 资源表合并的是等量接触。单段先生成 float32，再按接触逐次写入，
	// 不能先量化增量或将整组合成一次入账。
	gain := float32(total/float64(hits)) * (1 + float32(r.general) + float32(r.attack))
	for range hits {
		a.creditKiboEnergy(gain)
	}
}

func (a *actor) RestoreKiboEnergy(points, maxFraction float64) {
	gain := float32(points+a.kiboMaxEnergy*maxFraction) * (1 + float32(a.energyRates(true).general))
	a.creditKiboEnergy(gain)
}

func (a *actor) RestoreFixedKiboEnergy(points, maxFraction float64) {
	a.creditKiboEnergy(float32(spUnits(points+a.kiboMaxEnergy*maxFraction)) / spScale)
}

func (a *actor) creditKiboEnergy(gain float32) {
	if gain <= 0 || a.kiboHP <= 0 || a.kiboEnergy >= a.kiboMaxEnergy {
		return
	}
	current := float32(spUnits(a.kiboEnergy)) / spScale
	next := min(current+gain, float32(a.kiboMaxEnergy))
	a.kiboEnergy = float64(int64(next*spScale)) / spScale
	if a.kiboEnergy == a.kiboMaxEnergy {
		a.result.Events = append(a.result.Events, Event{Kind: "kiboEnergyFull", TimeMS: a.now, Slot: a.slot, Kibo: true, Name: "奇波能量已满"})
		a.broadcast(combat.Signal{Kind: "kiboEnergyFull", Slot: a.slot, Kibo: true})
	}
}

func (a *actor) RestoreFixedTeamKiboEnergy(element string, points float64) {
	for _, member := range a.actors {
		if element == "" || member.kibo.KiboElement == element || member.kibo.KiboSecondary == element {
			member.RestoreFixedKiboEnergy(points, 0)
		}
	}
}

func (a *actor) RestoreFixedEnergy(points float64) {
	a.energy = cappedEnergy(a.energy+points, maxEnergy)
}

func cappedEnergy(value, limit float64) float64 {
	// Repeated fractional ticks can leave a mathematically full gauge a
	// few floating-point units short. Do not round ordinary gains per hit.
	if value >= limit-1e-10 {
		return limit
	}
	return max(0, value)
}

func (a *actor) RestoreEnergy(points float64) {
	if points > 0 {
		points *= 1 + a.energyRates(false).general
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
