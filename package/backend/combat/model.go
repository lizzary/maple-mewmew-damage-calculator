// Package combat defines the boundary between immutable catalog data, per-run
// card state, and the timeline. Durations and timestamps are in milliseconds.
package combat

const Missing = -1

type Action string

const (
	Light  Action = "light"
	Heavy  Action = "heavy"
	E      Action = "e"
	Q      Action = "q"
	Entry  Action = "entry"
	Exit   Action = "exit"
	Kibo   Action = "kibo"
	Switch Action = "switch"
)

type Stats struct {
	HealingBonus      float64 `json:"healingBonus,omitempty"` // outgoing healing, before recipient bonuses
	CooldownReduction float64 `json:"cooldownReduction,omitempty"`
	EnergyRecharge    float64 `json:"energyRecharge,omitempty"`
	HP                float64 `json:"hp"`
	HPBonus           float64 `json:"hpBonus,omitempty"` // fraction of base HP from character and spirit
	Attack            float64 `json:"attack"`
	AttackFlat        float64 `json:"attackFlat,omitempty"`  // added after percentage ATK bonuses
	AttackBonus       float64 `json:"attackBonus,omitempty"` // fraction of character and spirit base ATK
	BreakPower        float64 `json:"breakPower,omitempty"`  // additional flat break power
	Defense           float64 `json:"defense"`
	DefenseBonus      float64 `json:"defenseBonus,omitempty"`
	Overlimit         float64 `json:"overlimit"`
	OverlimitCritRate float64 `json:"overlimitCritRate,omitempty"`
	CritRate          float64 `json:"critRate"`
	CritDamage        float64 `json:"critDamage"`
}

// Skill tables store display percentages (100 means 100%). The card
// converts them into multipliers when it calls Hit.
type Character struct {
	ID         string               `json:"id"`
	Name       string               `json:"name"`
	Role       string               `json:"role"`
	Element    string               `json:"element"`
	Elements   []string             `json:"elements"`
	Levels     map[int]Stats        `json:"levels"`
	Ascensions []Ascension          `json:"ascensions"` // indexed by rank, including the unascended build
	Skills     map[string][]float64 `json:"skills"`
	Resources  map[string]Resource  `json:"resources"`
	BreakPower float64              `json:"breakPower"`
	New        func(Build) Card     `json:"-"`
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
	ID           string         `json:"id"`
	Level        int            `json:"level"`
	Tuning       int            `json:"tuning"`
	Ascension    int            `json:"ascension,omitempty"`
	LegacySkills map[string]int `json:"skills,omitempty"` // accepted only to load older teams; ignored
	Kibo         *GearBuild     `json:"kibo,omitempty"`
	Spirit       *GearBuild     `json:"spirit,omitempty"`
	Items        []GearBuild    `json:"items,omitempty"`
}
type GearBuild struct {
	Quality     string `json:"quality,omitempty"` // equipment craftsmanship; omitted defaults to 传奇
	ID          string `json:"id"`
	Level       int    `json:"level"`
	Tuning      int    `json:"tuning"`
	Stars       int    `json:"stars,omitempty"`
	SourceLevel int    `json:"sourceLevel,omitempty"`
	SkillLevel  int    `json:"skillLevel,omitempty"`
}
type Card interface {
	// Plan checks start-time eligibility. Apply runs at the end of the action.
	// An unavailable entry or exit returns a zero Plan and nil error.
	Plan(Context, Action) (Plan, error)
}
type Plan struct {
	Name        string
	Healing     bool   // this cast includes an immediate or delayed character heal
	Action      Action // optional actual action, e.g. a heavy attack derived from a light input
	ResourceKey string
	DurationMS  int
	Apply       func(Context)
}
type Hit struct {
	Name      string
	Kibo      bool // damage dealt by the equipped partner
	Overlimit bool
	Ratio     float64 // multiplier of attack
	Flat      float64
	Element   string // empty uses owner's element
	True      bool
	Toughness float64
	Bonus     float64 // additive damage bonus, 0.1 means 10%
}
type Resource struct {
	EnergyGain     float64 `json:"energyGain"`
	ToughnessRatio float64 `json:"toughnessRatio"`
}
type Buff struct {
	Key, Name                                string
	Target                                   string // self, team, active, or enemy
	TargetSlot                               int    // when set, only this team member receives the effect
	KiboOnly                                 bool
	HealingBonus, HealingReceived            float64 // outgoing and incoming healing modifiers
	EnergyRecharge                           float64 // positive energy gains
	Action                                   Action  // restrict damage and toughness bonuses to a direct action
	Element                                  string  // optional filter on damage element
	OwnerElement                             string  // optional filter on character affinity
	DurationMS                               int
	Damage, Attack, Vulnerability, Overlimit float64 // additive fractions
	OverlimitFlat                            float64 // flat strength added before percentage modifiers
	AttackFlat, Defense, HeavyDamage         float64 // fixed ATK, fractional DEF and heavy damage bonus
	Reduction                                float64 // incoming damage reduction
	OverlimitCritRate                        float64 // additive chance for an overlimit hit to crit
	OverlimitDamage                          float64 // additive general damage bonus for overlimit hits of the matching element
	FinalOverlimitDamage                     float64 // multiplier applied after the overlimit damage formula
	CritRate, CritDamage                     float64 // ordinary critical chance and critical damage
	DefensePenetration, DefenseReduction     float64 // attacker penetration and target defense reduction
	ElementalDamage                          float64 // added to the elemental damage multiplier
	BreakEfficiency, BreakTaken              float64 // outgoing / incoming toughness reduction bonuses
	BrokenVulnerability                      float64 // extra damage received while the target is broken
	Shield                                   float64 // shield HP per recipient
	LingerMS                                 int     // active-target buff retained after leaving the field
}
type Context interface {
	Now() int
	Active() bool
	Slot() int
	HasElement(element string) bool
	RestoreTeamEnergy(element string, points float64)
	Heal(Heal)
	MaxHP() float64
	BaseHP() float64
	BaseOverlimit() float64
	Defense() float64
	ReduceTeamSkillCooldown(ms int)
	RestoreEnergy(points float64)
	TargetState() TargetState
	Hit(Hit)
	ApplyResource(key string) // apply the owner's energy and toughness table for an extra hit
	Buff(Buff)
	HasBuff(key string) bool
	RemoveBuff(key string) // remove this source's effect
	After(ms int, callback func(Context))
	AtExpiry(ms int, callback func(Context)) // process effect expiry before hits scheduled at the same time
	Marks(element string) int
	LastMark() string // most recent mark actually gained by the party
	AddMarks(element string, count int)
	ConsumeMarks(element string, count int) int
	Burst(element string, count int)
	BurstOnce(element string, marks int) // one reaction hit scaled by the number of marks consumed
	Pursuit(stacks int)                  // shared 趁胜追击 stacks clear when toughness refills
	Cooldown(key string) int             // ms remaining for this card
	SetCooldown(key string, ms int)
	Log(name string)
}

type TargetState struct {
	HP, MaxHP, Toughness, MaxToughness float64
	Broken                             bool
}

// Heal describes nominal healing in the full-HP training encounter. A zero
// TargetSlot heals the party. Delayed heals retain their originating Action.
type Heal struct {
	Name                        string
	Action                      Action
	TargetSlot                  int
	Amount, RecipientHPFraction float64
}
