package timeline

import (
	"math"

	"maple/combat"
)

// Cooldown holds absolute battle times, even when the dungeon timer stops.
type Cooldown struct {
	FromMS  int `json:"fromMs"`
	UntilMS int `json:"untilMs"`
}

func (a *actor) cooldownWindows() map[string]Cooldown {
	windows := map[string]Cooldown{}
	now := a.TimeMS(combat.BattleClock)
	for key, cd := range a.cooldowns {
		if cd.UntilMS > now {
			windows[key] = cd
		}
	}
	return windows
}

func (a *actor) Cooldown(key string) int {
	return max(0, a.cooldowns[key].UntilMS-a.TimeMS(combat.BattleClock))
}

func (a *actor) SetCooldown(key string, ms int) {
	if key == combat.KiboSkill && ms == 0 && a.ordinary != nil {
		clear(a.ordinary.ready)
		a.scheduleOrdinaryAI(a.now)
	}
	switch key {
	case "e":
		ms = a.SkillCooldownMS(ms)
	case "kibo", combat.KiboSkill, string(combat.JointStrike):
		// Attribute 115 is a negative cooldown modifier, not an energy rate.
		ms = a.kiboCooldownMS(ms)
	}
	now := a.TimeMS(combat.BattleClock)
	a.cooldowns[key] = Cooldown{FromMS: now, UntilMS: now + ms}
}

func (a *actor) kiboCooldownMS(ms int) int {
	return int(math.Round(float64(ms) * max(0, 1-a.cooldownReduction(true))))
}

func (a *actor) cooldownReduction(kibo bool) float64 {
	var rate float64
	if !kibo {
		rate = a.stats.CooldownReduction
	}
	for _, e := range a.buffs {
		if e.CooldownReduction != 0 && e.Target != "enemy" && e.Action == "" && e.Element == "" && e.affects(a, kibo) {
			rate += e.CooldownReduction
		}
	}
	return rate
}

func (a *actor) SetRemainingSkillCooldown(ms int) {
	// A refund keeps the window's start; a later deadline begins a new window.
	now := a.TimeMS(combat.BattleClock)
	cd := a.cooldowns["e"]
	if now+ms > cd.UntilMS {
		cd.FromMS = now
	}
	cd.UntilMS = now + ms
	a.cooldowns["e"] = cd
}

func (a *actor) SkillCooldownMS(ms int) int {
	return int(math.Round(float64(ms) * max(0, 1-a.cooldownReduction(false))))
}

func (a *actor) ReduceTeamSkillCooldown(ms int) {
	for _, member := range a.actors {
		if left := member.Cooldown("e"); left > 0 {
			member.SetRemainingSkillCooldown(max(0, left-ms))
		}
		member.reduceRecharge(ms)
	}
}

func (a *actor) reduceRecharge(ms int) {
	if card, ok := a.card.(interface{ ReduceRecharge(int) }); ok {
		card.ReduceRecharge(ms)
	}
}

// Reserve-charge cards store deadlines relative to Context.Now(). Keep
// them on battle time without reducing the engine's cooldown a second time.
func (s *simulation) advanceReserveCharges(to int) {
	elapsed := func(clock combat.Clock) int {
		return s.timers[clock].stops.At(to) - s.TimeMS(clock)
	}
	if extra := elapsed(combat.BattleClock) - elapsed(combat.EffectClock); extra > 0 {
		for _, member := range s.actors {
			member.reduceRecharge(extra)
		}
	}
}
