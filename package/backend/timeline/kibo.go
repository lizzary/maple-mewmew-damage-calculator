package timeline

import (
	"fmt"

	"maple/combat"
)

func (a *actor) performKibo() error {
	name := a.kibo.ActiveSkill
	if name == "" {
		name = "奇波技能"
	}
	start := a.now
	if a.build.Kibo != nil {
		if ms := a.Cooldown("kibo"); ms > 0 {
			return fmt.Errorf("%s冷却中，还需 %d 毫秒", name, ms)
		}
		if err := a.beginCast(a.kibo.CastDurationMS, a.kibo.TimeStop); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		a.SetCooldown("kibo", a.kibo.EffectiveKiboCooldownMS())
		if a.kibo.CastDurationMS > 0 {
			a.advance(start + a.kibo.CastDurationMS)
		}
	}
	a.event("kibo", name, 0)
	a.cast(combat.Kibo, combat.Kibo, name, start)
	a.resolvingAction = combat.Kibo
	sig := combat.Signal{Kind: "kibo", Slot: a.slot, Action: combat.Kibo, Name: name, Build: a.build}
	a.broadcast(sig)
	if a.build.Kibo != nil {
		sig.Kind = combat.KiboEnd
		a.notify(sig)
	}
	a.resolvingAction = ""
	return nil
}

// KiboPanel reports the partner's own modifiers, not the character's base stats.
// HP is relative to the modified maximum until kibo base panels are available.
type KiboPanel struct {
	Energy                float64 `json:"energy,omitempty"`
	Defense               float64 `json:"defense,omitempty"`
	OverlimitCritRate     float64 `json:"overlimitCritRate,omitempty"`
	OverlimitDamage       float64 `json:"overlimitDamage,omitempty"`
	HealingBonus          float64 `json:"healingBonus,omitempty"`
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
	p := KiboPanel{HPFraction: a.kiboHP, Energy: a.kiboEnergy}
	for _, e := range a.buffs {
		if !e.KiboOnly || !e.applies(a) || e.Element != "" {
			continue
		}
		if e.Action == combat.Kibo {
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
		p.CooldownReduction += e.CooldownReduction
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
	return p
}

func (a *actor) RestoreKiboEnergy(points, maxFraction float64) {
	gain := (points + a.kiboMaxEnergy*maxFraction) * (1 + a.kiboPanel().EnergyRecharge)
	a.kiboEnergy = min(a.kiboMaxEnergy, a.kiboEnergy+max(0, gain))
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
