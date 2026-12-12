package timeline

import (
	"fmt"
	"maple/characters/dummy"
	"maple/combat"
	item "maple/items/public"
	spirit "maple/spirits/public"
	"math"
)

// MaxActions caps one rotation, switches and kibo inputs included.
const MaxActions = 100

var (
	errTooManyActions = fmt.Errorf("排轴最多 %d 个操作", MaxActions)
	// actionLimit is MaxActions except in mechanism tests that need a longer clock.
	actionLimit = MaxActions
)

type Input struct {
	Action combat.Action `json:"action"`
	Slot   int           `json:"slot,omitempty"` // one-based, only for switch
}
type Request struct {
	WeatherMS int            `json:"weatherMs,omitempty"` // weather active from battle start; zero means clear
	Team      []combat.Build `json:"team"`
	Target    dummy.Config   `json:"target"`
	Actions   []Input        `json:"actions"`
}
type Event struct {
	KiboHPFraction float64 `json:"kiboHpFraction,omitempty"`
	TimeMS         int     `json:"timeMs"`
	Kind           string  `json:"kind"`
	Slot           int     `json:"slot"`
	Name           string  `json:"name"`
	Damage         float64 `json:"damage,omitempty"`
	BuffKey        string  `json:"buffKey,omitempty"`
	DurationMS     int     `json:"durationMs,omitempty"`
	Target         string  `json:"target,omitempty"`
	TargetSlot     int     `json:"targetSlot,omitempty"`
	Shield         float64 `json:"shield,omitempty"`  // shield HP granted to each recipient
	Healing        float64 `json:"healing,omitempty"` // nominal heal before the full-HP cap
	EffectID       int     `json:"effectId,omitempty"`
	Element        string  `json:"element,omitempty"`   // hit element or mark element
	Overlimit      bool    `json:"overlimit,omitempty"` // overlimit hit
	True           bool    `json:"true,omitempty"`      // true-damage hit
	Kibo           bool    `json:"kibo,omitempty"`      // hit dealt by the partner
	Count          int     `json:"count,omitempty"`     // marks held after a mark event
	Delta          int     `json:"delta,omitempty"`     // marks gained (positive) or spent (negative)
}
type Member struct {
	ID        string         `json:"id"`
	Energy    float64        `json:"energy"`
	Damage    float64        `json:"damage"`
	Cooldowns map[string]int `json:"cooldownsMs"`
}
type Result struct {
	DurationMS  int            `json:"durationMs"`
	TotalDamage float64        `json:"totalDamage"`
	DPS         float64        `json:"dps"`
	Events      []Event        `json:"events"`
	Team        []Member       `json:"team"`
	ActiveSlot  int            `json:"activeSlot"`
	Target      *dummy.Dummy   `json:"target"`
	Marks       map[string]int `json:"marks"`
	Warnings    []string       `json:"warnings"`
	// Replay records; see report.go.
	Steps   []Step         `json:"steps"`
	Casts   []Cast         `json:"casts"`
	Effects []EffectRecord `json:"effects"`
	Frames  []Frame        `json:"frames"`
}

type simulation struct {
	weatherMS   int
	dotUntil    int // last expiry of independent fire reaction ticks
	now, active int
	started     bool
	queue       eventQueue
	serial      int
	actors      []*actor
	marks       map[string]int
	reactionState
	buffs     []*effect
	result    Result
	recording bool // capture frames for replay
	stepIndex int  // input being executed
}
type actor struct {
	kiboEnergy, kiboMaxEnergy float64
	*simulation
	slot            int
	build           combat.Build
	def             combat.Character
	kiboSkill       string
	kiboCooldownMS  int
	kiboHP          float64 // fraction of the kibo's own max HP, independent of its missing base panel
	stats           combat.Stats
	card            combat.Card
	resolvingAction combat.Action // set only while applying direct hits
	attachments     []combat.Attachment
	cooldowns       map[string]int
	cooldownFrom    map[string]int // when the current cooldown window started, for replay
	warned          map[string]bool
	energy, damage  float64
}

// Run simulates the request and returns the summary with replay records.
// A failed input discards the partial result.
func Run(registry combat.Registry, req Request) (Result, error) {
	s, err := newSimulation(registry, req, true)
	if err != nil {
		return Result{}, err
	}
	if err := s.play(req.Actions); err != nil {
		return Result{}, err
	}
	return s.finish(), nil
}

// newSimulation validates the request and equips the team at time 0.
func newSimulation(registry combat.Registry, req Request, recording bool) (*simulation, error) {
	if len(req.Team) < 1 || len(req.Team) > 3 {
		return nil, fmt.Errorf("队伍需要 1 至 3 个角色")
	}
	if len(req.Actions) > actionLimit {
		return nil, errTooManyActions
	}
	if req.WeatherMS < 0 {
		return nil, fmt.Errorf("天气持续时间不能为负")
	}
	target, err := dummy.New(req.Target)
	if err != nil {
		return nil, err
	}
	s := &simulation{marks: map[string]int{}, recording: recording, result: Result{Target: target, Events: []Event{}, Warnings: []string{},
		Steps: []Step{}, Casts: []Cast{}, Effects: []EffectRecord{}, Frames: []Frame{}}}
	s.weatherMS = req.WeatherMS
	seen := map[string]bool{}
	for i, b := range req.Team {
		if seen[b.ID] {
			return nil, &TeamError{i + 1, fmt.Errorf("重复角色 %q", b.ID)}
		}
		seen[b.ID] = true
		if b.Level == 0 {
			b.Level = 1
		}
		b = registry.WithKiboDefaults(b)
		card, gear, err := registry.Load(b)
		if err != nil {
			return nil, &TeamError{i + 1, err}
		}
		d := registry.Characters[b.ID]
		stats := d.Levels[b.Level]
		a := &actor{simulation: s, slot: i + 1, build: b, def: d, stats: stats, card: card, attachments: gear,
			cooldowns: map[string]int{}, cooldownFrom: map[string]int{}, warned: map[string]bool{}, energy: 100}
		a.attachments = append(a.attachments, item.SetBonuses(registry.Items, b.Items)...)
		if b.Kibo != nil {
			a.kiboHP = 1
			def := registry.Kibo[b.Kibo.ID]
			a.kiboMaxEnergy = def.KiboMaxEnergy
			if a.kiboMaxEnergy <= 0 {
				a.kiboMaxEnergy = 100
			}
			a.kiboSkill = def.ActiveSkill
			a.kiboCooldownMS = def.EffectiveKiboCooldownMS()
		}
		s.actors = append(s.actors, a)
		a.resolveMissing()
		a.stats.HP += d.Favorability.HP
		a.stats.Attack += d.Favorability.Attack
		rank := d.Ascensions[b.Ascension]
		a.stats.HP += rank.HP
		a.stats.Attack += rank.Attack
		a.stats.Defense += rank.Defense
		a.stats.Overlimit += rank.Overlimit
		for i, node := range d.Tunings[:b.Tuning] {
			a.stats.HP += node.HP
			a.stats.Attack += node.Attack
			a.stats.Defense += node.Defense
			a.stats.Overlimit += node.Overlimit
			a.stats.BreakPower += node.BreakPower
			a.stats.CooldownReduction += node.CooldownReduction
			for j, bonus := range node.Bonuses {
				bonus.Key = fmt.Sprintf("%s.tuning.%d.%d", b.ID, i+1, j+1)
				bonus.Name, bonus.Target = node.Name, "self"
				a.Buff(bonus)
			}
		}
		if b.Spirit != nil {
			warnings := spirit.ApplyPanel(&a.stats, registry.Spirits[b.Spirit.ID], b.Spirit.EffectiveLevel())
			s.result.Warnings = append(s.result.Warnings, warnings...)
		}
		for _, build := range b.Items {
			item.ApplyMainPanel(&a.stats, registry.Items[build.ID], build)
		}
		if len(b.Items) > 0 {
			if extras := item.ApplyAffixes(&a.stats, b.Items, registry.Items); extras != nil {
				a.attachments = append(a.attachments, extras)
			}
		}
	}
	for _, a := range s.actors {
		a.notify(combat.Signal{Kind: "equip", Slot: a.slot, Build: a.build})
	}
	s.capture()
	return s, nil
}

// play executes inputs in order; steps already executed stay in the result.
func (s *simulation) play(inputs []Input) error {
	for _, input := range inputs {
		i := len(s.result.Steps)
		s.stepIndex = i
		start := s.now
		if err := s.step(input); err != nil {
			return &StepError{i, input.Action, err}
		}
		s.result.Steps = append(s.result.Steps, Step{Action: input.Action, Slot: input.Slot, Active: s.active + 1, StartMS: start, EndMS: s.now})
		s.capture()
	}
	return nil
}

// finish summarizes the run at the current time.
func (s *simulation) finish() Result {
	s.result.DurationMS = s.now
	if s.now > 0 {
		s.result.DPS = s.result.TotalDamage * 1000 / float64(s.now)
	}
	s.result.ActiveSlot = s.active + 1
	s.result.Marks = s.marks
	for _, a := range s.actors {
		cd := map[string]int{}
		for key := range a.cooldowns {
			if left := a.Cooldown(key); left > 0 {
				cd[key] = left
			}
		}
		s.result.Team = append(s.result.Team, Member{a.build.ID, a.energy, a.damage, cd})
	}
	return s.result
}
func (s *simulation) step(input Input) error {
	a := s.actors[s.active]
	if input.Action == combat.Switch {
		if input.Slot < 1 || input.Slot > len(s.actors) {
			return fmt.Errorf("无效位置 %d", input.Slot)
		}
		if a.slot == input.Slot {
			return nil
		}
		if s.started {
			if err := a.perform(combat.Exit); err != nil {
				return err
			}
			s.leaveField(a)
		}
		s.active = input.Slot - 1
		b := s.actors[s.active]
		b.event("switch", "切换主控", 0)
		s.broadcast(combat.Signal{Kind: "switch", Slot: b.slot})
		if s.started {
			// Active-target shields follow the new lead even when their entry skill is on cooldown.
			for _, e := range s.buffs {
				if e.grantsShield() && e.Target == "active" && e.applies(b) {
					s.broadcast(combat.Signal{Kind: "shield", Slot: e.source.slot, TargetSlot: b.slot})
				}
			}
			s.broadcast(combat.Signal{Kind: "enterField", Slot: b.slot})
			return b.perform(combat.Entry)
		}
		return nil
	}
	if input.Slot != 0 {
		return fmt.Errorf("仅 switch 操作接受 slot")
	}
	if !s.started {
		s.started = true
		s.broadcast(combat.Signal{Kind: "battleStart", Slot: a.slot})
		if s.weatherMS > 0 {
			s.broadcast(combat.Signal{Kind: "weatherStart"})
			s.schedule(s.weatherMS, 0, func() { s.broadcast(combat.Signal{Kind: "weatherEnd"}) })
		}
	}
	switch input.Action {
	case combat.Kibo:
		name := a.kiboSkill
		if name == "" {
			name = "奇波技能"
		}
		if a.build.Kibo != nil {
			if ms := a.Cooldown("kibo"); ms > 0 {
				return fmt.Errorf("%s冷却中，还需 %d 毫秒", name, ms)
			}
			a.SetCooldown("kibo", a.kiboCooldownMS)
		}
		a.event("kibo", name, 0)
		a.cast(combat.Kibo, combat.Kibo, name, a.now)
		a.resolvingAction = combat.Kibo
		sig := combat.Signal{Kind: "kibo", Slot: a.slot, Action: combat.Kibo, Name: name, Build: a.build}
		s.broadcast(sig)
		if a.build.Kibo != nil {
			sig.Kind = combat.KiboEnd
			a.notify(sig)
		}
		a.resolvingAction = ""
		return nil
	case combat.Light, combat.Heavy, combat.E, combat.Q:
		return a.perform(input.Action)
	default:
		return fmt.Errorf("未知操作")
	}
}
func (a *actor) perform(action combat.Action) error {
	if action == combat.Q && a.energy < 100 {
		return fmt.Errorf("星决能量不足（%g/100）", a.energy)
	}
	p, err := a.card.Plan(a, action)
	if err != nil {
		return err
	}
	if p.Apply == nil && p.Name == "" {
		return nil
	}
	start := a.now
	if p.During != nil && p.DurationMS > 0 {
		b := *p.During
		b.DurationMS = p.DurationMS
		a.Buff(b)
	}
	a.advance(a.now + p.DurationMS)
	if action == combat.Q {
		a.energy -= 100
	}
	if p.Name != "" {
		a.event("action", p.Name, 0)
	}
	actual := action
	if p.Action != "" {
		actual = p.Action
	}
	a.resolvingAction = actual
	if p.Name != "" {
		a.broadcast(combat.Signal{Kind: "cast", Slot: a.slot, Action: actual, Name: p.Name})
		if p.Healing {
			a.broadcast(combat.Signal{Kind: "healingCast", Slot: a.slot, Action: actual, Name: p.Name})
		}
	}
	if p.Apply != nil {
		p.Apply(a)
	}
	if p.Name == "" {
		a.resolvingAction = ""
		return nil
	}
	key := p.ResourceKey
	if key == "" {
		key = string(action)
	}
	a.ApplyResource(key)
	a.resolvingAction = ""
	a.broadcast(combat.Signal{Kind: "action", Slot: a.slot, Action: actual, Name: p.Name})
	a.cast(action, actual, p.Name, start)
	return nil
}
func (s *simulation) broadcast(sig combat.Signal) {
	for _, a := range s.actors {
		a.notify(sig)
	}
}
func (a *actor) notify(sig combat.Signal) {
	if listener, ok := a.card.(combat.Attachment); ok {
		listener.OnEvent(a, sig)
	}
	for _, g := range a.attachments {
		g.OnEvent(a, sig)
	}
}
func (a *actor) resolveMissing() {
	fields := []struct {
		name     string
		v        *float64
		fallback float64
	}{
		{"attack", &a.stats.Attack, 0}, {"hp", &a.stats.HP, 0}, {"defense", &a.stats.Defense, 0}, {"overlimit", &a.stats.Overlimit, 0},
		{"critRate", &a.stats.CritRate, 0.05}, {"critDamage", &a.stats.CritDamage, 1.5},
	}
	for _, f := range fields {
		if *f.v == combat.Missing {
			*f.v = f.fallback
			a.result.Warnings = append(a.result.Warnings, fmt.Sprintf("%s 等级 %d 缺少 %s，按 %g 计算", a.def.Name, a.build.Level, f.name, f.fallback))
		}
	}
}
func (a *actor) ActiveMember() combat.Context       { return a.actors[a.active] }
func (a *actor) TeamSize() int                      { return len(a.actors) }
func (a *actor) Now() int                           { return a.now }
func (a *actor) Slot() int                          { return a.slot }
func (a *actor) Active() bool                       { return a.active+1 == a.slot }
func (a *actor) MaxHP() float64                     { return a.stats.HP*(1+a.stats.HPBonus) + a.stats.HPFlat }
func (a *actor) BaseHP() float64                    { return a.MaxHP() }
func (a *actor) RestoreEnergy(points float64)       { a.gainEnergy(points) }
func (a *actor) RestoreActiveEnergy(points float64) { a.actors[a.active].gainEnergy(points) }
func (a *actor) event(kind, name string, damage float64) {
	a.result.Events = append(a.result.Events, Event{TimeMS: a.now, Kind: kind, Slot: a.slot, Name: name, Damage: damage})
}
func (a *actor) Log(name string)         { a.event("state", name, 0) }
func (a *actor) Cooldown(key string) int { return max(0, a.cooldowns[key]-a.now) }
func (a *actor) SetCooldown(key string, ms int) {
	if key == "e" {
		ms = a.SkillCooldownMS(ms)
	} else if key == "kibo" || key == combat.KiboSkill {
		// Attribute 115 is a negative cooldown modifier, not an energy rate.
		ms = int(math.Round(float64(ms) * max(0, 1-a.kiboPanel().CooldownReduction)))
	}
	a.cooldowns[key] = a.now + ms
	a.cooldownFrom[key] = a.now
}
func (a *actor) SetRemainingSkillCooldown(ms int) {
	// A refund keeps the window's start; a later deadline begins a new window.
	if a.now+ms > a.cooldowns["e"] {
		a.cooldownFrom["e"] = a.now
	}
	a.cooldowns["e"] = a.now + ms
}
func (a *actor) SkillCooldownMS(ms int) int {
	return int(math.Round(float64(ms) * max(0, 1-a.stats.CooldownReduction)))
}
func (a *actor) ReduceTeamSkillCooldown(ms int) {
	for _, member := range a.actors {
		if left := member.Cooldown("e"); left > 0 {
			member.SetRemainingSkillCooldown(max(0, left-ms))
		}
		// Charged skills also track when their reserve charge returns.
		if card, ok := member.card.(interface{ ReduceRecharge(int) }); ok {
			card.ReduceRecharge(ms)
		}
	}
}
func (a *actor) gainEnergy(points float64) {
	if points > 0 {
		recharge := a.stats.EnergyRecharge + 0.004*float64(a.Marks("wind"))
		for _, effect := range a.buffs {
			if !effect.KiboOnly && effect.applies(a) {
				recharge += effect.EnergyRecharge
			}
		}
		points *= 1 + recharge
	}
	a.addEnergy(points)
}

func (a *actor) addEnergy(points float64) {
	a.energy = min(100, max(0, a.energy+points))
}
func (a *actor) RestoreTeamEnergy(element string, points float64) {
	for _, member := range a.actors {
		if element == "" || member.HasElement(element) {
			member.gainEnergy(points)
		}
	}
}
func (a *actor) TargetState() combat.TargetState {
	d := a.result.Target
	t := combat.TargetState{HP: d.HP, MaxHP: d.MaxHP, Toughness: d.Toughness, MaxToughness: d.MaxToughness,
		Broken: d.ToughnessMode == dummy.Broken, Boss: d.Boss, Attack: d.Attack, Defense: d.Defense}
	for _, e := range a.buffs {
		if e.Target == "enemy" && e.applies(a) {
			t.Attack += e.AttackFlat
			t.Defense += e.DefenseFlat
		}
	}
	t.Attack, t.Defense = max(0, t.Attack), max(0, t.Defense)
	return t
}
