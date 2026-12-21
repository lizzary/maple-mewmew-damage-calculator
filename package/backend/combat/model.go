// Package combat defines the boundary between immutable catalog data, per-run
// card state, and the timeline. Durations and timestamps are in milliseconds.
package combat

const Missing = -1

type Action string

const (
	Light       Action = "light"
	Heavy       Action = "heavy"
	E           Action = "e"
	Q           Action = "q"
	Entry       Action = "entry"
	Exit        Action = "exit"
	Kibo        Action = "kibo"
	JointStrike Action = "jointStrike"
	Switch      Action = "switch"
)

type Stats struct {
	EnergyPerSecond      float64 `json:"energyPerSecond,omitempty"` // 110: 奇波搭档为主控时的每秒基础回复
	HealingBonus         float64 `json:"healingBonus,omitempty"`    // outgoing healing, before recipient bonuses
	CooldownReduction    float64 `json:"cooldownReduction,omitempty"`
	EnergyRecharge       float64 `json:"energyRecharge,omitempty"`
	AttackEnergyRecharge float64 `json:"attackEnergyRecharge,omitempty"`
	AutoEnergyRecharge   float64 `json:"autoEnergyRecharge,omitempty"`
	HP                   float64 `json:"hp"`
	HPBonus              float64 `json:"hpBonus,omitempty"` // fraction of base HP from character and spirit
	HPFlat               float64 `json:"hpFlat,omitempty"`  // equipment HP, outside base HP scaling
	Attack               float64 `json:"attack"`
	AttackFlat           float64 `json:"attackFlat,omitempty"`  // added after percentage ATK bonuses
	AttackBonus          float64 `json:"attackBonus,omitempty"` // fraction of character and spirit base ATK
	BreakPower           float64 `json:"breakPower,omitempty"`  // additional flat break power
	Defense              float64 `json:"defense"`
	DefenseBonus         float64 `json:"defenseBonus,omitempty"`
	DefenseFlat          float64 `json:"defenseFlat,omitempty"` // equipment DEF, outside base DEF scaling
	Overlimit            float64 `json:"overlimit"`
	OverlimitCritRate    float64 `json:"overlimitCritRate,omitempty"`
	CritRate             float64 `json:"critRate"`
	CritDamage           float64 `json:"critDamage"`
}

// Skill tables store display percentages (100 means 100%). The card
// converts them into multipliers when it calls Hit.
type Character struct {
	JointStrike JointStrikeHit `json:"jointStrike,omitzero"`

	ID           string               `json:"id"`
	Name         string               `json:"name"`
	Role         string               `json:"role"`
	Element      string               `json:"element"`
	Elements     []string             `json:"elements"`
	Levels       map[int]Stats        `json:"levels"`
	Favorability FavorabilityBonus    `json:"favorability"`
	Ascensions   []Ascension          `json:"ascensions"`        // indexed by rank, including the unascended build
	Tunings      []Tuning             `json:"tunings,omitempty"` // one entry per unlock, starting at 1
	Skills       map[string][]float64 `json:"skills"`
	Resources    map[string]Resource  `json:"resources"`
	BreakPower   float64              `json:"breakPower"`
	New          func(Build) Card     `json:"-"`
}

// JointStrikeHit is the lead's slot 208 hit. Level follows E, but E-only
// modifiers do not apply. AttackFrames is the first normal attack window.
type JointStrikeHit struct {
	KiboEnergyGain float64 `json:"kiboEnergyGain"`
	NoElementTag   bool    `json:"noElementTag,omitempty"`
	BasePercent    float64 `json:"basePercent"`
	EnergyGain     float64 `json:"energyGain"`
	AttackFrames   int     `json:"attackFrames"`
	Element        string  `json:"element,omitempty"` // empty uses the lead's element
}

// FavorabilityBonus holds the character's cumulative base stat gains at max favorability.
type FavorabilityBonus struct {
	HP     float64 `json:"hp"`
	Attack float64 `json:"attack"`
}

// Tuning is an incremental unlock. Flat stats join the base panel; permanent
// bonuses use the same filters as timed effects. The card handles triggers.
type Tuning struct {
	Name              string  `json:"name"`
	Description       string  `json:"description"`
	HP                float64 `json:"hp,omitempty"`
	Attack            float64 `json:"attack,omitempty"`
	Defense           float64 `json:"defense,omitempty"`
	Overlimit         float64 `json:"overlimit,omitempty"`
	BreakPower        float64 `json:"breakPower,omitempty"`
	CooldownReduction float64 `json:"cooldownReduction,omitempty"`
	Bonuses           []Buff  `json:"-"`
}

// Ascension holds cumulative additions to base stats and the resulting skill
// levels. Stars counts the active nodes of this rank.
type Ascension struct {
	Stars       int            `json:"stars"`
	HP          float64        `json:"hp"`
	Attack      float64        `json:"attack"`
	Defense     float64        `json:"defense"`
	Overlimit   float64        `json:"overlimit"`
	SkillLevels map[string]int `json:"skillLevels"`
}

// NewAscension maps the game's four skill groups to the calculator's actions.
func NewAscension(stars int, hp, attack, defense, overlimit float64, normal, e, q, swap int) Ascension {
	return Ascension{
		Stars: stars, HP: hp, Attack: attack, Defense: defense, Overlimit: overlimit,
		SkillLevels: map[string]int{
			"light": normal, "heavy": normal, "e": e, "q": q, "entry": swap, "exit": swap,
		},
	}
}

type Build struct {
	InitialEnergy *float64       `json:"initialEnergy,omitempty"` // nil starts full, explicit 0 starts empty
	ID            string         `json:"id"`
	Level         int            `json:"level"`
	Tuning        int            `json:"tuning"`
	Ascension     int            `json:"ascension,omitempty"`
	LegacySkills  map[string]int `json:"skills,omitempty"` // accepted only to load older teams; ignored
	Kibo          *GearBuild     `json:"kibo,omitempty"`
	Spirit        *GearBuild     `json:"spirit,omitempty"`
	Items         []GearBuild    `json:"items,omitempty"`
}
type GearBuild struct {
	InitialEnergy *float64      `json:"initialEnergy,omitempty"` // kibo only, omitted starts full
	Regular       []string      `json:"regular,omitempty"`       // optional ordinary kibo factors
	Potential     KiboPotential `json:"potential,omitzero"`
	Initial       string        `json:"initial,omitempty"` // kibo only; defaults to its first configured candidate
	Flash         string        `json:"flash,omitempty"`   // optional flash factor ID; kibo only
	Quality       string        `json:"quality,omitempty"` // equipment craftsmanship; omitted defaults to 传奇
	ID            string        `json:"id"`
	Level         int           `json:"level"`
	Tuning        int           `json:"tuning"`
	Stars         int           `json:"stars,omitempty"`
	SourceLevel   int           `json:"sourceLevel,omitempty"`
	SkillLevel    int           `json:"skillLevel,omitempty"`
}
type Card interface {
	// Plan checks start-time eligibility. Apply runs at the end of the action.
	// An unavailable entry or exit returns a zero Plan and nil error.
	Plan(Context, Action) (Plan, error)
}

// ManualResource marks a plan that settles all its resources in Apply, e.g.
// between successive contacts or once the consumed marks are known.
const ManualResource = "manual"

type Plan struct {
	KiboResponseFrame int // 轻击、E 通知搭档的起始帧，0 为起手，Missing 为无通知
	KiboRepeatFrame   int // 同一动作内再次通知搭档的帧，0 为无重复
	Name              string
	Healing           bool   // this cast includes an immediate or delayed character heal
	Action            Action // optional actual action, e.g. a heavy attack derived from a light input
	ResourceKey       string
	DurationMS        int
	TimeStop          TimeStop // optional, relative to the start of this particular move
	During            *Buff    // spans the action, expires before impact
	Apply             func(Context)
}
type Hit struct {
	Periodic           bool    // ongoing status damage, independent of a direct contact
	ToughnessRatio     float64 // per-contact multiplier of the attacker’s break power
	BreakRemaining     bool    // final joint strike clears the gauge after this hit's damage
	Name               string
	Kibo               bool // damage dealt by the equipped partner
	KiboContact        int  // one-based position in a kibo attack sequence, zero for indirect hits
	Overlimit          bool
	SecondaryOverlimit bool    // follow-up damage such as 平和 and 烈焰 ticks
	Ratio              float64 // multiplier of attack
	Flat               float64
	Element            string // empty uses owner's element
	NoElementTag       bool   // damage element is set but its matching property tag is absent
	True               bool
	Toughness          float64
	Bonus              float64 // additive damage bonus, 0.1 means 10%
	DefensePenetration float64 // this hit only, 1 ignores all defense
}
type Resource struct {
	KiboEnergyGain float64 `json:"kiboEnergyGain,omitempty"` // 同一批有效接触的 petRecoverSP 合计
	EnergyGain     float64 `json:"energyGain"`               // total recoverSP across eligible hits, excluding direct grants
	ToughnessRatio float64 `json:"toughnessRatio"`           // total across the contacts represented by this key
	Hits           int     `json:"hits,omitempty"`           // equal contacts, default one
	Element        string  `json:"element,omitempty"`        // empty uses owner's main element
	Action         Action  `json:"action,omitempty"`         // explicit native tag, e.g. delayed or derived attacks
	Untagged       bool    `json:"untagged,omitempty"`       // independent proc, no action-specific efficiency
}

// TargetCondition distinguishes actual enemy statuses from marks or damage elements.
type TargetCondition string

const (
	BrokenTarget    TargetCondition = "broken"
	FrozenTarget    TargetCondition = "frozen"
	ParalyzedTarget TargetCondition = "paralyzed"
	DOTTarget       TargetCondition = "dot"
	WoundTarget     TargetCondition = "wound" // also counts as a damage-over-time status
)

type Buff struct {
	Unique                                   bool    // sources share the same instance or coexistence limit
	Coexist                                  bool    // each application expires independently, even from the same source
	Stacks                                   int     // current count, or incoming layers (default 1) with MaxStacks
	MaxStacks                                int     // engine-managed cap for per-layer modifiers or coexisting instances
	ShieldCap                                float64 // shared shield limit from the initial caster
	Requires                                 TargetCondition
	Status                                   TargetCondition // enemy status supplied while this effect is active
	Key, Name                                string
	Loadout                                  bool   // static equipment modifiers applied before in-combat percentages
	Target                                   string // self, team, active, or enemy
	TargetSlot                               int    // when set, only this team member receives the effect
	KiboOnly                                 bool
	BossOnly                                 bool
	PartnerOnly                              bool    // characters only, including when Target is team
	HPBonus, MoveSpeed, CooldownReduction    float64 // fractions
	DefenseFlat                              float64 // flat defense change on the recipient
	ElementalVulnerability                   float64 // all-element resistance loss, not general vulnerability
	HealingBonus, HealingReceived            float64 // outgoing and incoming healing modifiers
	EnergyRecharge                           float64 // 105: hits and enhanceable direct grants
	AttackEnergyRecharge                     float64 // 228: hits only
	AutoEnergyRecharge                       float64 // 227: in-combat regeneration only
	Action                                   Action  // restrict damage and toughness bonuses to a direct action
	Element                                  string  // optional filter on damage element
	RequireElementTag                        bool    // also require the corresponding native hit tag (31–39)
	OwnerElement                             string  // optional filter on character affinity
	AlternateOwnerElement                    string  // optional second affinity; a dual match still receives only one effect
	DurationMS                               int
	Damage, Attack, Vulnerability, Overlimit float64 // additive fractions
	OverlimitFlat                            float64 // static if Loadout, otherwise added after combat percentages
	AttackFlat, Defense, HeavyDamage         float64 // fixed ATK, fractional DEF and heavy damage bonus
	Reduction                                float64 // incoming damage reduction
	Poise                                    float64 // interruption resistance in levels, not target toughness
	OverlimitCritRate                        float64 // additive chance for an overlimit hit to crit
	OverlimitDamage                          float64 // additive general damage bonus for overlimit hits of the matching element
	FinalOverlimitDamage                     float64 // legacy label for additive overlimit damage (attribute 21)
	CritRate, CritDamage                     float64 // ordinary critical chance and critical damage
	DefensePenetration, DefenseReduction     float64 // attacker penetration and target defense reduction
	ElementalDamage                          float64 // added to the elemental damage multiplier
	BreakEfficiency, BreakTaken              float64 // outgoing / incoming toughness reduction bonuses
	BrokenVulnerability                      float64 // extra damage received while the target is broken
	BrokenDamage                             float64 // outgoing bonus against a broken target
	SummonMaxHP                              float64 // summoned unit only, not the owner's HP or shield
	Shield                                   float64 // shield HP per recipient
	LingerMS                                 int     // active-target buff retained after leaving the field
}

// StackOn merges a per-layer grant with an existing aggregate. The first
// application supplies the per-layer values even when a different caster
// or grade contributes the next layer. Callers pass a zero Buff on expiry.
func (b Buff) StackOn(previous Buff) Buff {
	if b.MaxStacks <= 0 || b.Coexist {
		return b
	}
	count := min(b.MaxStacks, previous.Stacks+max(1, b.Stacks))
	scale := float64(count)
	if previous.Stacks > 0 {
		scale /= float64(previous.Stacks)
		previous.DurationMS = b.DurationMS
		b = previous
	}
	b.Stacks = count
	b.Attack *= scale
	b.Damage *= scale
	b.Overlimit *= scale
	b.Vulnerability *= scale
	b.DefenseReduction *= scale
	b.BreakEfficiency *= scale
	b.Shield *= scale
	if b.ShieldCap > 0 {
		b.Shield = min(b.ShieldCap, b.Shield)
	}
	return b
}

type Context interface {
	Now() int // effect time, the same clock as Buff, After and AtExpiry
	TimeMS(Clock) int
	Active() bool
	ActiveMember() Context // current lead, including when this source is off field
	TeamSize() int
	Slot() int
	HasElement(element string) bool
	// Direct grants never trigger hit sharing. Fixed grants also bypass attribute 105.
	RestoreEnergy(points float64)
	RestoreFixedEnergy(points float64)
	RestoreTeamEnergy(element string, points float64)
	RestoreFixedTeamEnergy(element string, points float64)
	RestoreActiveEnergy(points float64) // resolve the active member at the time of the effect
	Heal(Heal)
	KiboBaseStats() Stats // level, potential, source and permanent attributes
	KiboStats() Stats     // live panel of the equipped kibo
	KiboHPFraction() float64
	SetKiboHPFraction(name string, fraction float64)
	RestoreKiboEnergy(points, maxFraction float64)
	RestoreFixedKiboEnergy(points, maxFraction float64)
	RestoreFixedTeamKiboEnergy(element string, points float64)
	TrackKiboSkillEnds(listener Attachment) // 仅为回能监听者推算普通技能收招
	MaxHP() float64
	BaseHP() float64
	BaseAttack() float64 // loadout ATK for attribute conversions
	Attack() float64     // live ATK for attack-based healing
	BaseOverlimit() float64
	BaseDefense() float64 // loadout DEF for attribute conversions
	Defense() float64     // live DEF for damage and shields
	ReduceTeamSkillCooldown(ms int)
	TargetState() TargetState
	Hit(Hit)
	ApplyPeriodic(PeriodicDamage) // target status with a snapshotted damage source
	ApplyResource(key string)     // apply the owner's energy and toughness table for an extra hit
	Buff(Buff)
	HasBuff(key string) bool
	BuffStacks(key string) int     // recorded layers of an applicable effect, zero when absent
	HasActiveBuff(key string) bool // includes effects inherited by the current lead
	RemoveBuff(key string)         // remove this source's effect
	After(ms int, callback func(Context))
	AfterOn(clock Clock, ms int, callback func(Context))
	AtExpiry(ms int, callback func(Context)) // process effect expiry before hits scheduled at the same time
	Marks(element string) int
	LastMark() string // most recent mark actually gained by the party
	AddMarks(element string, count int)
	ConsumeMarks(element string, count int) int
	Burst(element string, count int)
	BurstOnce(element string, marks int)     // one reaction hit scaled by the number of marks consumed
	KiboBurstOnce(element string, marks int) // use the companion's stats for the reaction and its follow-ups
	Pursuit(stacks int)                      // shared 趁胜追击 stacks clear when toughness refills
	Cooldown(key string) int                 // ms remaining for this card
	SetCooldown(key string, ms int)
	Log(name string)
}

type TargetState struct {
	Boss                               bool
	Attack, Defense                    float64 // including flat enemy modifiers
	HP, MaxHP, Toughness, MaxToughness float64
	Broken                             bool
}

// Heal describes nominal healing in the full-HP training encounter. A zero
// TargetSlot heals the party. Delayed heals retain their originating Action.
type Heal struct {
	Kibo                        bool // passive kibo healing; signature heals use Action == Kibo
	IncludeKibo                 bool // also heal the recipients' companions
	Name                        string
	Action                      Action
	TargetSlot                  int
	Amount, RecipientHPFraction float64
}
