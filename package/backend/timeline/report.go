package timeline

import (
	"fmt"
	"maps"
	"reflect"

	"maple/combat"
)

// The records in this file describe a finished run for clients that replay it.
// They observe the simulation and never feed back into damage resolution.

// StepError identifies the input that stopped a run.
type StepError struct {
	Index  int // zero-based position in Request.Actions
	Action combat.Action
	Err    error
}

func (e *StepError) Error() string {
	return fmt.Sprintf("第 %d 个操作 (%s): %v", e.Index+1, e.Action, e.Err)
}
func (e *StepError) Unwrap() error { return e.Err }

// TeamError identifies the team member whose build failed to load.
type TeamError struct {
	Slot int // one-based
	Err  error
}

func (e *TeamError) Error() string { return fmt.Sprintf("队伍位置 %d: %v", e.Slot, e.Err) }
func (e *TeamError) Unwrap() error { return e.Err }

// Step is the time span of one input. Active is the lead after the input.
type Step struct {
	Action  combat.Action `json:"action"`
	Slot    int           `json:"slot,omitempty"`
	Active  int           `json:"active"`
	StartMS int           `json:"startMs"`
	EndMS   int           `json:"endMs"`
}

// Cast is one named action or kibo skill, including entry and exit skills a switch triggers.
type Cast struct {
	Step    int           `json:"step"`
	Slot    int           `json:"slot"`
	Input   combat.Action `json:"input"`
	Action  combat.Action `json:"action"`
	Name    string        `json:"name"`
	StartMS int           `json:"startMs"`
	EndMS   int           `json:"endMs"`
}

// EffectRecord is one buff instance. EndMS stays nil while it outlives the run.
type EffectRecord struct {
	ID           int                `json:"id"`
	Key          string             `json:"key"`
	Name         string             `json:"name"`
	Slot         int                `json:"slot"`
	Target       string             `json:"target"`
	TargetSlot   int                `json:"targetSlot,omitempty"`
	Linger       bool               `json:"linger,omitempty"`
	StartMS      int                `json:"startMs"`
	EndMS        *int               `json:"endMs"`
	End          string             `json:"end,omitempty"` // expire, remove or replace
	DurationMS   int                `json:"durationMs,omitempty"`
	Element      string             `json:"element,omitempty"`
	OwnerElement string             `json:"ownerElement,omitempty"`
	ActionFilter combat.Action      `json:"actionFilter,omitempty"`
	KiboOnly     bool               `json:"kiboOnly,omitempty"`
	Shield       float64            `json:"shield,omitempty"`
	Modifiers    map[string]float64 `json:"modifiers,omitempty"`
}

// Frame is the observable state after everything scheduled at TimeMS resolved.
type Frame struct {
	TimeMS    int            `json:"timeMs"`
	Active    int            `json:"active"`
	HP        float64        `json:"hp"`
	Toughness float64        `json:"toughness"`
	Pursuit   int            `json:"pursuit,omitempty"`
	Marks     map[string]int `json:"marks"`
	Enemy     []int          `json:"enemy"` // effect ids on the target
	Team      []MemberFrame  `json:"team"`
}

// Cooldown holds absolute times so a client can derive the remaining time at any moment.
type Cooldown struct {
	FromMS  int `json:"fromMs"`
	UntilMS int `json:"untilMs"`
}

type MemberFrame struct {
	Energy    float64             `json:"energy"`
	Damage    float64             `json:"damage"`
	Cooldowns map[string]Cooldown `json:"cooldowns"`
	Panel     Panel               `json:"panel"`
	Effects   []int               `json:"effects"`
}

// Panel is a member's general sheet for a direct hit of its main element. It
// mirrors the sums in Hit and leaves out action-restricted and kibo-only effects.
type Panel struct {
	MaxHP             float64 `json:"maxHp"`
	Shield            float64 `json:"shield"`
	BaseAttack        float64 `json:"baseAttack"`
	Attack            float64 `json:"attack"`
	Defense           float64 `json:"defense"`
	Overlimit         float64 `json:"overlimit"`
	CritRate          float64 `json:"critRate"`
	CritDamage        float64 `json:"critDamage"`
	OverlimitCritRate float64 `json:"overlimitCritRate"`
	DamageBonus       float64 `json:"damageBonus"`
	ElementalBonus    float64 `json:"elementalBonus"`
	Vulnerability     float64 `json:"vulnerability"`
	Penetration       float64 `json:"penetration"`
	DefenseReduction  float64 `json:"defenseReduction"`
	EnergyRecharge    float64 `json:"energyRecharge"`
	HealingBonus      float64 `json:"healingBonus"`
	BreakEfficiency   float64 `json:"breakEfficiency"`
	BreakTaken        float64 `json:"breakTaken"`
	CooldownReduction float64 `json:"cooldownReduction"`
}

func (a *actor) panel() Panel {
	thunder := float64(a.Marks("thunder"))
	p := Panel{
		MaxHP:             a.MaxHP(),
		BaseAttack:        a.stats.Attack,
		Defense:           a.Defense(),
		Overlimit:         a.overlimit(),
		CritRate:          a.stats.CritRate + 0.002*thunder,
		CritDamage:        a.stats.CritDamage + 0.004*thunder,
		OverlimitCritRate: a.stats.OverlimitCritRate + 0.002*float64(a.Marks("wood")),
		DamageBonus:       0.004 * float64(a.Marks("water")),
		ElementalBonus:    0.004 * float64(a.Marks("dark")),
		Penetration:       0.003 * float64(a.Marks("ice")),
		EnergyRecharge:    a.stats.EnergyRecharge + 0.004*float64(a.Marks("wind")),
		HealingBonus:      a.stats.HealingBonus,
		BreakEfficiency:   0.006 * float64(a.Marks("earth")),
		CooldownReduction: a.stats.CooldownReduction,
	}
	attack := a.stats.AttackBonus + 0.005*float64(a.Marks("fire"))
	flatAttack := a.stats.AttackFlat
	broken := a.TargetState().Broken
	for _, e := range a.buffs {
		if !e.applies(a) {
			continue
		}
		// Recovery, healing and toughness sums in the engine do not filter by element.
		p.EnergyRecharge += e.EnergyRecharge
		p.HealingBonus += e.HealingBonus
		if e.Shield > 0 {
			p.Shield += e.Shield
		}
		if e.KiboOnly || e.Action != "" {
			continue
		}
		p.BreakEfficiency += e.BreakEfficiency
		p.BreakTaken += e.BreakTaken
		if e.Element != "" && e.Element != a.def.Element {
			continue
		}
		attack += e.Attack
		flatAttack += e.AttackFlat
		p.CritRate += e.CritRate
		p.CritDamage += e.CritDamage
		p.Penetration += e.DefensePenetration
		p.DefenseReduction += e.DefenseReduction
		p.ElementalBonus += e.ElementalDamage
		p.Vulnerability += e.Vulnerability
		if broken {
			p.Vulnerability += e.BrokenVulnerability
		}
		p.OverlimitCritRate += e.OverlimitCritRate
		if e.Element == "" {
			p.DamageBonus += e.Damage
		} else {
			p.ElementalBonus += e.Damage
		}
	}
	p.Attack = a.stats.Attack*(1+attack) + flatAttack
	return p
}

func (s *simulation) startRecord(e *effect) {
	b := e.Buff
	record := EffectRecord{
		ID: len(s.result.Effects) + 1, Key: b.Key, Name: b.Name, Slot: e.source.slot, Target: b.Target,
		TargetSlot: max(e.lingerSlot, b.TargetSlot), Linger: e.lingerSlot != 0, StartMS: s.now, DurationMS: b.DurationMS,
		Element: b.Element, OwnerElement: b.OwnerElement, ActionFilter: b.Action, KiboOnly: b.KiboOnly, Modifiers: modifiers(b),
	}
	if e.grantsShield() {
		record.Shield = b.Shield
	}
	s.result.Effects = append(s.result.Effects, record)
	e.id = record.ID
}

func (s *simulation) endRecord(e *effect, reason string) {
	record := &s.result.Effects[e.id-1]
	if record.EndMS == nil {
		end := s.now
		record.EndMS, record.End = &end, reason
	}
}

// modifiers lists the non-zero numeric fields of a buff by their JSON-style names.
func modifiers(b combat.Buff) map[string]float64 {
	fields := map[string]float64{
		"healingBonus": b.HealingBonus, "healingReceived": b.HealingReceived, "energyRecharge": b.EnergyRecharge,
		"damage": b.Damage, "attack": b.Attack, "vulnerability": b.Vulnerability, "overlimit": b.Overlimit,
		"overlimitFlat": b.OverlimitFlat, "attackFlat": b.AttackFlat, "defense": b.Defense, "heavyDamage": b.HeavyDamage,
		"reduction": b.Reduction, "overlimitCritRate": b.OverlimitCritRate, "overlimitDamage": b.OverlimitDamage,
		"finalOverlimitDamage": b.FinalOverlimitDamage, "critRate": b.CritRate, "critDamage": b.CritDamage,
		"defensePenetration": b.DefensePenetration, "defenseReduction": b.DefenseReduction,
		"elementalDamage": b.ElementalDamage, "breakEfficiency": b.BreakEfficiency, "breakTaken": b.BreakTaken,
		"brokenVulnerability": b.BrokenVulnerability,
	}
	maps.DeleteFunc(fields, func(_ string, v float64) bool { return v == 0 })
	if len(fields) == 0 {
		return nil
	}
	return fields
}

// capture records the state at the current millisecond. A later capture in the
// same millisecond replaces the earlier one; an unchanged state is skipped.
func (s *simulation) capture() {
	if !s.recording {
		return
	}
	d := s.result.Target
	f := Frame{TimeMS: s.now, Active: s.active + 1, HP: d.HP, Toughness: d.Toughness, Pursuit: s.pursuitStacks,
		Marks: maps.Clone(s.marks), Enemy: []int{}}
	maps.DeleteFunc(f.Marks, func(_ string, n int) bool { return n == 0 })
	for _, e := range s.buffs {
		if e.Target == "enemy" && e.lingerSlot == 0 {
			f.Enemy = append(f.Enemy, e.id)
		}
	}
	for _, a := range s.actors {
		m := MemberFrame{Energy: a.energy, Damage: a.damage, Cooldowns: map[string]Cooldown{}, Panel: a.panel(), Effects: []int{}}
		for key, until := range a.cooldowns {
			if until > s.now {
				m.Cooldowns[key] = Cooldown{a.cooldownFrom[key], until}
			}
		}
		for _, e := range s.buffs {
			if e.Target != "enemy" && e.applies(a) {
				m.Effects = append(m.Effects, e.id)
			}
		}
		f.Team = append(f.Team, m)
	}
	frames := s.result.Frames
	if n := len(frames); n > 0 {
		last := frames[n-1]
		if last.TimeMS == f.TimeMS {
			frames = frames[:n-1]
			n--
		}
		if n > 0 {
			previous := frames[n-1]
			previous.TimeMS = f.TimeMS
			if reflect.DeepEqual(previous, f) {
				s.result.Frames = frames
				return
			}
		}
	}
	s.result.Frames = append(frames, f)
}

// cast records one named action so clients can draw its span on the owner's lane.
func (a *actor) cast(input, actual combat.Action, name string, start int) {
	a.result.Casts = append(a.result.Casts, Cast{Step: a.stepIndex, Slot: a.slot, Input: input, Action: actual, Name: name, StartMS: start, EndMS: a.now})
}
