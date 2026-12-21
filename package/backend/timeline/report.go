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

// Timing preserves the global axis and supplies a projection for any point
// a client may need between recorded events.
type Timing struct {
	DurationMS        int       `json:"durationMs"`
	DungeonDurationMS int       `json:"dungeonDurationMs"`
	TimeStops         TimeStops `json:"timeStops"`
}

func (s *simulation) timing() Timing {
	stops := s.timers[combat.DungeonClock].stops
	if stops == nil {
		stops = TimeStops{}
	}
	end := max(s.now, s.pendingUntil)
	return Timing{DurationMS: end, DungeonDurationMS: stops.At(end), TimeStops: stops}
}

// Span projects both endpoints independently, including zero-length casts.
type Span struct {
	StartMS        int `json:"startMs"`
	EndMS          int `json:"endMs"`
	DungeonStartMS int `json:"dungeonStartMs"`
	DungeonEndMS   int `json:"dungeonEndMs"`
}

func (s *simulation) span(start int) Span {
	stops := s.timers[combat.DungeonClock].stops
	return Span{StartMS: start, EndMS: s.now, DungeonStartMS: stops.At(start), DungeonEndMS: stops.At(s.now)}
}

// Step is the time span of one input. Active is the lead after the input.
type Step struct {
	Action combat.Action `json:"action"`
	Slot   int           `json:"slot,omitempty"`
	Active int           `json:"active"`
	Span
}

// Cast is one named action or kibo skill, including entry and exit skills a switch triggers.
type Cast struct {
	Step   int           `json:"step"`
	Slot   int           `json:"slot"`
	Input  combat.Action `json:"input"`
	Action combat.Action `json:"action"`
	Name   string        `json:"name"`
	Span
}

// EffectRecord is one buff instance. EndMS stays nil while it outlives the run.
type EffectRecord struct {
	Requires              combat.TargetCondition `json:"requires,omitempty"`
	Status                combat.TargetCondition `json:"status,omitempty"`
	ID                    int                    `json:"id"`
	Key                   string                 `json:"key"`
	Name                  string                 `json:"name"`
	Slot                  int                    `json:"slot"`
	Target                string                 `json:"target"`
	TargetSlot            int                    `json:"targetSlot,omitempty"`
	Linger                bool                   `json:"linger,omitempty"`
	StartMS               int                    `json:"startMs"`
	EndMS                 *int                   `json:"endMs"`
	DungeonStartMS        int                    `json:"dungeonStartMs"`
	DungeonEndMS          *int                   `json:"dungeonEndMs"`
	End                   string                 `json:"end,omitempty"` // expire, remove or replace
	DurationMS            int                    `json:"durationMs,omitempty"`
	Element               string                 `json:"element,omitempty"`
	RequireElementTag     bool                   `json:"requireElementTag,omitempty"`
	OwnerElement          string                 `json:"ownerElement,omitempty"`
	AlternateOwnerElement string                 `json:"alternateOwnerElement,omitempty"`
	ActionFilter          combat.Action          `json:"actionFilter,omitempty"`
	KiboOnly              bool                   `json:"kiboOnly,omitempty"`
	PartnerOnly           bool                   `json:"partnerOnly,omitempty"`
	Shield                float64                `json:"shield,omitempty"`
	Modifiers             map[string]float64     `json:"modifiers,omitempty"`
}

// Frame is the observable state after everything scheduled at TimeMS resolved.
type Frame struct {
	DamageTotals
	JointStrikeReady bool           `json:"jointStrikeReady"`
	TimeMS           int            `json:"timeMs"`
	DungeonTimeMS    int            `json:"dungeonTimeMs"`
	Active           int            `json:"active"`
	HP               float64        `json:"hp"`
	Toughness        float64        `json:"toughness"`
	Broken           bool           `json:"broken"`
	Pursuit          int            `json:"pursuit,omitempty"`
	Marks            map[string]int `json:"marks"`
	Enemy            []int          `json:"enemy"` // effect ids on the target
	Team             []MemberFrame  `json:"team"`
}

// Later actions can add pauses inside a companion's cast.
func (s *simulation) projectCasts() {
	stops := s.timers[combat.DungeonClock].stops
	for i := range s.result.Casts {
		c := &s.result.Casts[i]
		c.DungeonEndMS = stops.At(c.EndMS)
	}
}

// Project after global-frame deduplication. Several different global frames
// can legitimately share a single dungeon timestamp.
func (r *Result) projectReplay() {
	for i := range r.Events {
		e := &r.Events[i]
		e.DungeonTimeMS = r.TimeStops.At(e.TimeMS)
	}
	for i := range r.Frames {
		f := &r.Frames[i]
		f.DungeonTimeMS = r.TimeStops.At(f.TimeMS)
	}
	for i := range r.Effects {
		e := &r.Effects[i]
		e.DungeonStartMS = r.TimeStops.At(e.StartMS)
		if e.EndMS != nil {
			end := r.TimeStops.At(*e.EndMS)
			e.DungeonEndMS = &end
		}
	}
}

type MemberFrame struct {
	DamageTotals
	Kibo      *KiboPanel          `json:"kibo,omitempty"`
	Energy    float64             `json:"energy"`
	Damage    float64             `json:"damage"`
	Cooldowns map[string]Cooldown `json:"cooldowns"`
	Panel     Panel               `json:"panel"`
	Effects   []int               `json:"effects"`
}

// Panel is a member's general sheet for a direct hit of its main element. It
// mirrors the sums in Hit and leaves out action-restricted and kibo-only effects.
type Panel struct {
	MaxHP                float64 `json:"maxHp"`
	Shield               float64 `json:"shield"`
	BaseAttack           float64 `json:"baseAttack"`
	Attack               float64 `json:"attack"`
	Defense              float64 `json:"defense"`
	Overlimit            float64 `json:"overlimit"`
	CritRate             float64 `json:"critRate"`
	CritDamage           float64 `json:"critDamage"`
	OverlimitCritRate    float64 `json:"overlimitCritRate"`
	DamageBonus          float64 `json:"damageBonus"`
	ElementalBonus       float64 `json:"elementalBonus"`
	Vulnerability        float64 `json:"vulnerability"`
	Penetration          float64 `json:"penetration"`
	DefenseReduction     float64 `json:"defenseReduction"`
	EnergyRecharge       float64 `json:"energyRecharge"`
	AttackEnergyRecharge float64 `json:"attackEnergyRecharge,omitempty"`
	AutoEnergyRecharge   float64 `json:"autoEnergyRecharge,omitempty"`
	HealingBonus         float64 `json:"healingBonus"`
	BreakEfficiency      float64 `json:"breakEfficiency"`
	BreakTaken           float64 `json:"breakTaken"`
	CooldownReduction    float64 `json:"cooldownReduction"`
}

func (a *actor) panel() Panel {
	p := a.hitPanel(combat.Hit{Element: a.def.Element}, "")
	p.MaxHP = a.MaxHP()
	p.Defense = a.Defense()
	rates := a.energyRates(false)
	p.EnergyRecharge, p.AttackEnergyRecharge, p.AutoEnergyRecharge = rates.general, rates.attack, rates.auto
	p.HealingBonus = a.stats.HealingBonus
	efficiency, taken, elemental := a.toughnessBonuses(false, a.def.Element, "")
	p.BreakEfficiency = efficiency
	p.BreakTaken = taken + elemental + taken*elemental
	p.CooldownReduction = a.cooldownReduction(false)
	for _, e := range a.buffs {
		if !e.affects(a, false) {
			continue
		}
		// The replay panel reports toughness for the main element, as for damage.
		p.HealingBonus += e.HealingBonus
		if e.Shield > 0 {
			p.Shield += e.Shield
		}
	}
	return p
}

func (s *simulation) startRecord(e *effect) {
	b := e.Buff
	record := EffectRecord{
		Requires: b.Requires, Status: b.Status,
		ID: len(s.result.Effects) + 1, Key: b.Key, Name: b.Name, Slot: e.source.slot, Target: b.Target,
		TargetSlot: max(e.lingerSlot, b.TargetSlot), Linger: e.lingerSlot != 0, StartMS: s.now, DurationMS: b.DurationMS,
		Element: b.Element, RequireElementTag: b.RequireElementTag, OwnerElement: b.OwnerElement, AlternateOwnerElement: b.AlternateOwnerElement,
		ActionFilter: b.Action, KiboOnly: b.KiboOnly, PartnerOnly: b.PartnerOnly, Modifiers: modifiers(b),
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
		"hpBonus": b.HPBonus, "moveSpeed": b.MoveSpeed, "cooldownReduction": b.CooldownReduction,
		"defenseFlat": b.DefenseFlat, "elementalVulnerability": b.ElementalVulnerability,
		"healingBonus": b.HealingBonus, "healingReceived": b.HealingReceived, "energyRecharge": b.EnergyRecharge,
		"attackEnergyRecharge": b.AttackEnergyRecharge, "autoEnergyRecharge": b.AutoEnergyRecharge,
		"damage": b.Damage, "attack": b.Attack, "vulnerability": b.Vulnerability, "overlimit": b.Overlimit,
		"overlimitFlat": b.OverlimitFlat, "attackFlat": b.AttackFlat, "defense": b.Defense, "heavyDamage": b.HeavyDamage,
		"reduction": b.Reduction, "poise": b.Poise, "overlimitCritRate": b.OverlimitCritRate, "overlimitDamage": b.OverlimitDamage,
		"finalOverlimitDamage": b.FinalOverlimitDamage, "critRate": b.CritRate, "critDamage": b.CritDamage,
		"defensePenetration": b.DefensePenetration, "defenseReduction": b.DefenseReduction,
		"elementalDamage": b.ElementalDamage, "breakEfficiency": b.BreakEfficiency, "breakTaken": b.BreakTaken,
		"brokenVulnerability": b.BrokenVulnerability,
		"brokenDamage":        b.BrokenDamage, "summonMaxHp": b.SummonMaxHP,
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
	f := Frame{DamageTotals: s.result.DamageTotals, TimeMS: s.now, Active: s.active + 1, HP: d.HP, Toughness: d.Toughness, Broken: d.Broken, Pursuit: s.pursuitStacks,
		JointStrikeReady: s.actors[s.active].jointStrikeReady(),
		Marks:            maps.Clone(s.marks), Enemy: []int{}}
	maps.DeleteFunc(f.Marks, func(_ string, n int) bool { return n == 0 })
	for _, e := range s.buffs {
		if e.Target == "enemy" && e.lingerSlot == 0 {
			f.Enemy = append(f.Enemy, e.id)
		}
	}
	for _, a := range s.actors {
		m := MemberFrame{DamageTotals: a.DamageTotals, Energy: a.energy, Damage: a.damage, Cooldowns: a.cooldownWindows(), Panel: a.panel(), Effects: []int{}}
		if a.build.Kibo != nil {
			p := a.kiboPanel()
			m.Kibo = &p
		}
		for _, e := range s.buffs {
			if e.Target != "enemy" && (e.applies(a) || a.build.Kibo != nil && e.affects(a, true)) {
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
	a.result.Casts = append(a.result.Casts, Cast{Step: a.stepIndex, Slot: a.slot, Input: input, Action: actual, Name: name, Span: a.span(start)})
}
