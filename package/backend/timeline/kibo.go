package timeline

import (
	"fmt"

	"maple/combat"
)

func (a *actor) performKibo() error {
	if a.build.Kibo == nil {
		a.event("kibo", "奇波技能", 0)
		a.cast(combat.Kibo, combat.Kibo, "奇波技能", a.now)
		return nil
	}
	p, err := a.kiboCard.Plan(a, combat.Kibo)
	if err != nil {
		return err
	}
	if ms := a.Cooldown("kibo"); ms > 0 {
		return fmt.Errorf("%s冷却中，还需 %d 毫秒", p.Name, ms)
	}
	if a.kiboEnergy < a.kiboMaxEnergy {
		return fmt.Errorf("%s奇波能量不足（%g/%g）", p.Name, a.kiboEnergy, a.kiboMaxEnergy)
	}
	if err := a.beginCast(p.DurationMS, p.TimeStop); err != nil {
		return fmt.Errorf("%s: %w", p.Name, err)
	}
	a.interruptOrdinary(a.now+p.DurationMS, a.now)
	// 施放信号可能立即授印并触发回能，须在广播前扣空。
	a.kiboEnergy = 0
	a.SetCooldown("kibo", a.kibo.EffectiveKiboCooldownMS())
	end := a.now + p.DurationMS
	a.pendingUntil = max(a.pendingUntil, end)
	a.result.Casts = append(a.result.Casts, Cast{Step: a.stepIndex, Slot: a.slot, Input: combat.Kibo, Action: combat.Kibo, Name: p.Name,
		Span: Span{StartMS: a.now, EndMS: end, DungeonStartMS: a.TimeMS(combat.DungeonClock), DungeonEndMS: a.timers[combat.DungeonClock].stops.At(end)}})
	a.result.Events = append(a.result.Events, Event{Kind: "kibo", Action: combat.Kibo, Name: p.Name, TimeMS: a.now, Slot: a.slot, Kibo: true, DurationMS: p.DurationMS})
	sig := combat.Signal{Kind: "kibo", Slot: a.slot, Action: combat.Kibo, Name: p.Name, Build: a.build, Kibo: true}
	// Cast effects and the cooldown start on input. The companion finishes
	// independently, even if its partner leaves the field before impact.
	a.resolvingAction = combat.Kibo
	a.broadcast(sig)
	a.resolvingAction = ""
	a.AfterOn(combat.GlobalClock, p.DurationMS, func(ctx combat.Context) {
		a.resolvingAction = combat.Kibo
		p.Apply(ctx)
		sig.Kind = combat.KiboEnd
		a.notify(sig)
		a.resolvingAction = ""
	})
	return nil
}

// Attribute conversions use the loadout before in-battle modifiers. In
// particular, an attack buff cannot amplify its own next refresh.
func (a *actor) KiboBaseStats() combat.Stats {
	b := a.kiboStats
	for _, e := range a.buffs {
		if a.kiboLoadout(e) {
			addKiboLoadout(&b, e.Buff)
		}
	}
	return combat.Stats{
		Attack: b.Attack*(1+b.AttackBonus) + b.AttackFlat, HP: b.HP*(1+b.HPBonus) + b.HPFlat,
		Defense: b.Defense*(1+b.DefenseBonus) + b.DefenseFlat, CritRate: b.CritRate, CritDamage: b.CritDamage,
		BreakPower: b.BreakPower, Overlimit: b.Overlimit, OverlimitCritRate: b.OverlimitCritRate,
		EnergyPerSecond: b.EnergyPerSecond, EnergyRecharge: b.EnergyRecharge,
		AttackEnergyRecharge: b.AttackEnergyRecharge, AutoEnergyRecharge: b.AutoEnergyRecharge,
	}
}

// kiboLoadout says whether an effect is part of the kibo's loadout: a static bonus
// to its base panel, such as a factor's unconditional attack, before any battle.
func (a *actor) kiboLoadout(e *effect) bool {
	return e.Loadout && e.affects(a, true) && e.Action == "" && e.Element == ""
}

// addKiboLoadout adds a loadout effect to the base panel it modifies.
func addKiboLoadout(b *combat.Stats, e combat.Buff) {
	b.AttackBonus += e.Attack
	b.AttackFlat += e.AttackFlat
	b.HPBonus += e.HPBonus
	b.DefenseBonus += e.Defense
	b.DefenseFlat += e.DefenseFlat
	b.CritRate += e.CritRate
	b.CritDamage += e.CritDamage
	b.OverlimitCritRate += e.OverlimitCritRate
	b.Overlimit += e.OverlimitFlat
	b.EnergyRecharge += e.EnergyRecharge
	b.AttackEnergyRecharge += e.AttackEnergyRecharge
	b.AutoEnergyRecharge += e.AutoEnergyRecharge
}

func (a *actor) kiboSheet() Panel {
	p := a.hitPanel(combat.Hit{Kibo: true, Element: a.kibo.KiboElement}, "")
	b := a.KiboBaseStats()
	var hp, def, flat float64
	for _, e := range a.buffs {
		if e.Loadout || e.Target == "enemy" || !e.affects(a, true) || e.Action != "" || e.Element != "" {
			continue
		}
		hp += e.HPBonus
		def += e.Defense
		flat += e.DefenseFlat
		if e.Shield > 0 {
			p.Shield += e.Shield
		}
	}
	p.MaxHP = b.HP * (1 + hp)
	p.Defense = max(0, b.Defense*(1+def)+flat)
	rates := a.energyRates(true)
	p.EnergyRecharge, p.AttackEnergyRecharge, p.AutoEnergyRecharge = rates.general, rates.attack, rates.auto
	return p
}

func (a *actor) KiboStats() combat.Stats {
	p := a.kiboSheet()
	return combat.Stats{
		HP: p.MaxHP, Defense: p.Defense, Attack: p.Attack, BreakPower: a.kiboStats.BreakPower,
		CritRate: p.CritRate, CritDamage: p.CritDamage, Overlimit: p.Overlimit, OverlimitCritRate: p.OverlimitCritRate,
		EnergyPerSecond: a.kiboStats.EnergyPerSecond, EnergyRecharge: p.EnergyRecharge,
		AttackEnergyRecharge: p.AttackEnergyRecharge, AutoEnergyRecharge: p.AutoEnergyRecharge,
	}
}

// Keep the per-modifier breakdown alongside the actual stats.
type KiboPanel struct {
	Panel                 *Panel  `json:"panel,omitempty"`
	BreakPower            float64 `json:"breakPower,omitempty"`
	Energy                float64 `json:"energy"`
	MaxEnergy             float64 `json:"maxEnergy"`
	Defense               float64 `json:"defense,omitempty"`
	OverlimitCritRate     float64 `json:"overlimitCritRate,omitempty"`
	OverlimitDamage       float64 `json:"overlimitDamage,omitempty"`
	HealingBonus          float64 `json:"healingBonus,omitempty"`
	SignatureAttack       float64 `json:"signatureAttack,omitempty"`
	SignatureCritRate     float64 `json:"signatureCritRate,omitempty"`
	SignatureCritDamage   float64 `json:"signatureCritDamage,omitempty"`
	SignatureHealingBonus float64 `json:"signatureHealingBonus,omitempty"`
	HPFraction            float64 `json:"hpFraction"`
	HPBonus               float64 `json:"hpBonus,omitempty"`
	Attack                float64 `json:"attack,omitempty"`
	DefenseFlat           float64 `json:"defenseFlat,omitempty"`
	MoveSpeed             float64 `json:"moveSpeed,omitempty"`
	CooldownReduction     float64 `json:"cooldownReduction,omitempty"`
	EnergyRecharge        float64 `json:"energyRecharge,omitempty"`
	CritRate              float64 `json:"critRate,omitempty"`
	CritDamage            float64 `json:"critDamage,omitempty"`
	Overlimit             float64 `json:"overlimit,omitempty"`
	OverlimitFlat         float64 `json:"overlimitFlat,omitempty"`
	Damage                float64 `json:"damage,omitempty"`
	SignatureDamage       float64 `json:"signatureDamage,omitempty"`
	ElementalDamage       float64 `json:"elementalDamage,omitempty"`
	Reduction             float64 `json:"reduction,omitempty"`
	DefensePenetration    float64 `json:"defensePenetration,omitempty"`
	BreakEfficiency       float64 `json:"breakEfficiency,omitempty"`
}

func (a *actor) kiboPanel() KiboPanel {
	p := KiboPanel{HPFraction: a.kiboHP, Energy: a.kiboEnergy, MaxEnergy: a.kiboMaxEnergy}
	p.CooldownReduction = a.cooldownReduction(true)
	for _, e := range a.buffs {
		if !e.KiboOnly || !e.applies(a) || e.Element != "" {
			continue
		}
		if e.Action == combat.Kibo {
			p.SignatureAttack += e.Attack
			p.SignatureDamage += e.Damage
			p.SignatureCritRate += e.CritRate
			p.SignatureCritDamage += e.CritDamage
			p.SignatureHealingBonus += e.HealingBonus
			continue
		}
		if e.Action != "" {
			continue
		}
		p.HPBonus += e.HPBonus
		p.Defense += e.Defense
		p.OverlimitCritRate += e.OverlimitCritRate
		p.OverlimitDamage += e.OverlimitDamage
		p.HealingBonus += e.HealingBonus
		p.Attack += e.Attack
		p.DefenseFlat += e.DefenseFlat
		p.MoveSpeed += e.MoveSpeed
		p.EnergyRecharge += e.EnergyRecharge
		p.CritRate += e.CritRate
		p.CritDamage += e.CritDamage
		p.Overlimit += e.Overlimit
		p.OverlimitFlat += e.OverlimitFlat
		p.Damage += e.Damage
		p.ElementalDamage += e.ElementalDamage
		p.Reduction += e.Reduction
		p.DefensePenetration += e.DefensePenetration
		p.BreakEfficiency += e.BreakEfficiency
	}
	if a.kibo.Levels != nil {
		sheet := a.kiboSheet()
		p.BreakPower = a.kiboStats.BreakPower
		sheet.CooldownReduction, sheet.HealingBonus = p.CooldownReduction, p.HealingBonus
		eff, taken, elemental := a.toughnessBonuses(true, a.kibo.KiboElement, "")
		sheet.BreakEfficiency = eff
		sheet.BreakTaken = taken + elemental + taken*elemental
		p.Panel = &sheet
	}
	return p
}

func (a *actor) KiboHPFraction() float64 { return a.kiboHP }

func (a *actor) SetKiboHPFraction(name string, fraction float64) {
	if a.build.Kibo == nil {
		return
	}
	a.kiboHP = max(0, min(1, fraction))
	a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: "kiboHP", Slot: a.slot, Name: name, Kibo: true, KiboHPFraction: a.kiboHP})
	a.broadcast(combat.Signal{Kind: "kiboHP", Slot: a.slot, Name: name, Kibo: true})
}
