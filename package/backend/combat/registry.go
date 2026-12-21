package combat

import (
	"fmt"
	"slices"
)

// Registry is assembled once from Go definitions. Factories allocate isolated
// per-simulation state, including for two builds using the same equipment.
type Registry struct {
	Characters     map[string]Character   `json:"characters"`
	Kibo           map[string]Gear        `json:"kibo"`
	FlashFactors   map[string]FlashFactor `json:"flashFactors"`
	InitialFactors map[string]Factor      `json:"initialFactors"`
	RegularFactors map[string]Factor      `json:"regularFactors"`
	Items          map[string]Gear        `json:"items"`
	Spirits        map[string]Gear        `json:"spirits"`
}

// Factor is a single-tier kibo passive. Values use display percentages and milliseconds.
type Factor struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Rarity      string             `json:"rarity,omitempty"` // innate tier: 卓越, 优良 or 普通; empty for flash factors
	Values      map[string]float64 `json:"values"`
	New         func() Attachment  `json:"-"`
}

type FlashFactor = Factor

// KiboJointStrike is the partner's slot 601, independent of its signature.
// TimeStop offsets include the approach and are relative to the F input.
type KiboJointStrike struct {
	Hits          []KiboHit `json:"hits,omitempty"`
	Name          string    `json:"name"`
	PreparationMS int       `json:"preparationMs"`
	TimeStop      TimeStop  `json:"timeStopWindowsMs"`
	CooldownMS    int       `json:"cooldownMs"`
}

type Gear struct {
	OrdinarySkills    []KiboSkillTiming `json:"-"`
	JointStrikeFrames int               `json:"-"` // 响应型奇波的合击完整占用帧数
	SignatureGroup    int               `json:"-"` // 与普通技能共用的 selfCDGroup
	KiboSecondary     string            `json:"kiboSecondary,omitempty"`
	KiboElement       string            `json:"kiboElement,omitempty"`
	Signature         []KiboHit         `json:"signature,omitempty"`
	SourceBonuses     []Stats           `json:"sourceBonuses,omitempty"`
	JointStrike       KiboJointStrike   `json:"jointStrike,omitzero"`

	KiboMaxEnergy      float64                             `json:"kiboMaxEnergy,omitempty"`     // zero defaults to 100
	InitialCandidates  []string                            `json:"initialCandidates,omitempty"` // first is the species default
	FlashCandidates    []string                            `json:"flashCandidates,omitempty"`   // omitted means none, not the whole catalog
	Slot               string                              `json:"slot,omitempty"`              // weapon, upper, lower, earring, ring
	ItemElement        string                              `json:"itemElement,omitempty"`
	ItemElementBonus   float64                             `json:"itemElementBonus,omitempty"`
	MaxStars           int                                 `json:"maxStars,omitempty"`
	ItemAffixes        map[string][7]int                   `json:"itemAffixes,omitempty"` // affix levels at stars 0 through 6
	ID                 string                              `json:"id"`
	Name               string                              `json:"name"`
	Rarity             string                              `json:"rarity"`
	Role               string                              `json:"role,omitempty"` // profession required for the passive skill
	Set                string                              `json:"set,omitempty"`
	Levels             map[int]Stats                       `json:"levels,omitempty"`
	LevelTiers         []int                               `json:"levelTiers,omitempty"`         // selectable progression tiers
	SkillLevelBySource []int                               `json:"skillLevelBySource,omitempty"` // indexed by current source stage; 0 is the default
	ActiveSkill        string                              `json:"activeSkill,omitempty"`
	CastDurationMS     int                                 `json:"castDurationMs,omitempty"`    // kibo signature, instant by default
	TimeStop           TimeStop                            `json:"timeStopWindowsMs,omitempty"` // within CastDurationMS
	CooldownMS         int                                 `json:"cooldownMs,omitempty"`        // base cooldown of the active kibo skill
	Traits             []string                            `json:"traits,omitempty"`            // fixed kibo passive skills
	Skills             map[string][]float64                `json:"skills,omitempty"`
	New                func(GearBuild) (Attachment, error) `json:"-"`
}

// KiboSkillTiming 仅供普通技能结束时的回能判定，不包含技能伤害。
// Response 为空时由奇波自主发起，否则等待对应的角色动作通知。
type KiboSkillTiming struct {
	Response                           Action
	InitialCooldownMS                  int
	Frames, CooldownMS, Priority       int
	SelfGroup, SelfMS, PublicMS, GCDMS int
}

// EffectiveKiboCooldownMS defaults an omitted kibo skill cooldown to five seconds.
func (g Gear) EffectiveKiboCooldownMS() int {
	if g.CooldownMS == 0 {
		return 5000
	}
	return g.CooldownMS
}

// 普通伴战特技起手消耗整槽。公测已收录的所有特技 spCost 均为 100。
func (g Gear) EffectiveKiboMaxEnergy() float64 {
	if g.KiboMaxEnergy <= 0 {
		return 100
	}
	return g.KiboMaxEnergy
}

// The player input "kibo" casts the signature move. Ordinary kibo skills
// have their own signal and cooldown, and are not player inputs.
const KiboSkill = "kiboSkill"

// KiboEnd follows the final contact of a successful signature cast.
const KiboEnd = "kiboEnd"

// BeforeHit lets on-contact effects modify this hit, after its element and
// action are known but before damage, toughness and critical chance are sampled.
const BeforeHit = "beforeHit"

// All three transitions retain the slot that depleted the target's toughness.
const (
	ToughnessBreak    = "toughnessBreak"
	ToughnessBreakEnd = "toughnessBreakEnd"
	ToughnessReset    = "toughnessReset"
)

// Each attachment receives team events with its owner's context. A set bonus
// can inspect the complete build on equip and respond to later hit/switch events.
// Optional precisionDefense, perfectParry and movingShot events belong to the
// active character. The stationary, non-attacking training dummy emits none.
type Signal struct {
	Periodic           bool
	Kind               string // equip, battleStart, cast, healingCast, beforeHit, hit, action, heal, shield, switch, enterField, kibo, toughness events, markGain, markConsume
	Slot               int    // source slot (new active slot for switch)
	TargetSlot         int    // recipient of a heal or shield
	Action             Action
	Name               string
	Damage             float64 // BeforeHit: unmodified base amount. On hit: resolved damage.
	CritChance         float64 // probability of an ordinary critical hit, zero on true/overlimit hits
	TargetBroken       bool    // hit snapshot before this hit's own toughness damage
	Count              int     // marks gained/consumed or connected hits when known
	Element            string  // resolved damage element on hit
	Overlimit          bool
	SecondaryOverlimit bool  // 平和 or 烈焰 tick, not a mark detonation
	True               bool  // true damage cannot retrigger on-hit follow-ups
	Kibo               bool  // source was the companion (also for marks, heals and breaks)
	KiboContact        int   // direct contact ordinal, unaffected by nested reactions or trait hits
	Build              Build // populated on equip, kibo and jointStrike
}
type Attachment interface{ OnEvent(Context, Signal) }

// WithKiboDefaults keeps the selection visible to card factories and subsequent
// equip/cast events without mutating the caller's build or a probe's input.
func (r Registry) WithKiboDefaults(b Build) Build {
	if b.Kibo != nil && b.Kibo.Initial == "" {
		if candidates := r.Kibo[b.Kibo.ID].InitialCandidates; len(candidates) > 0 {
			k := *b.Kibo
			k.Initial = candidates[0]
			b.Kibo = &k
		}
	}
	return b
}

func (r Registry) Load(b Build) (Card, []Attachment, error) {
	def, ok := r.Characters[b.ID]
	if !ok || def.New == nil {
		return nil, nil, fmt.Errorf("未知角色 %q", b.ID)
	}
	if _, ok := def.Levels[b.Level]; !ok {
		return nil, nil, fmt.Errorf("%s 不支持等级 %d", b.ID, b.Level)
	}
	if b.Tuning < 0 || b.Tuning > len(def.Tunings) {
		return nil, nil, fmt.Errorf("%s 定弦应为 0 至 %d", def.Name, len(def.Tunings))
	}
	if b.Ascension < 0 || b.Ascension >= len(def.Ascensions) {
		return nil, nil, fmt.Errorf("%s 临阶应为 0 至 %d", def.Name, len(def.Ascensions)-1)
	}
	var attachments []Attachment
	load := func(table map[string]Gear, g GearBuild) error {
		d, ok := table[g.ID]
		if !ok || d.New == nil {
			return fmt.Errorf("未知卡片 %q", g.ID)
		}
		a, err := d.New(g)
		if err != nil {
			return err
		}
		attachments = append(attachments, a)
		return nil
	}
	if b.Kibo != nil {
		if b.Kibo.Quality != "" {
			return nil, nil, fmt.Errorf("quality 仅适用于装备")
		}
		b = r.WithKiboDefaults(b)
		build := *b.Kibo
		k := r.Kibo[build.ID]
		if k.New == nil {
			return nil, nil, fmt.Errorf("未知卡片 %q", build.ID)
		}
		if v := build.InitialEnergy; v != nil && !(*v >= 0 && *v <= k.EffectiveKiboMaxEnergy()) {
			return nil, nil, fmt.Errorf("初始奇波能量应为 0 至 %g", k.EffectiveKiboMaxEnergy())
		}
		loadFactor := func(kind, id string, choices []string, table map[string]Factor) error {
			f, ok := table[id]
			if !ok || f.New == nil {
				return fmt.Errorf("未知%s因子 %q", kind, id)
			}
			if !slices.Contains(choices, id) {
				return fmt.Errorf("%s 不能携带%s因子 %s", k.Name, kind, f.Name)
			}
			attachments = append(attachments, f.New())
			return nil
		}
		if build.Initial != "" || len(k.InitialCandidates) > 0 {
			if err := loadFactor("先天", build.Initial, k.InitialCandidates, r.InitialFactors); err != nil {
				return nil, nil, err
			}
		}
		// Cast-triggered modifiers such as 耐心 apply to the signature's first heal.
		if err := load(r.Kibo, build); err != nil {
			return nil, nil, err
		}
		if build.Flash != "" {
			if err := loadFactor("闪光", build.Flash, k.FlashCandidates, r.FlashFactors); err != nil {
				return nil, nil, err
			}
		}
		// 后天普通因子可自由选择，同一词条的不同品质互斥。
		seen := make(map[string]bool)
		for _, id := range build.Regular {
			f, ok := r.RegularFactors[id]
			if !ok || f.New == nil {
				return nil, nil, fmt.Errorf("未知普通因子 %q", id)
			}
			if seen[f.Name] {
				return nil, nil, fmt.Errorf("普通因子 %s 不可重复携带", f.Name)
			}
			seen[f.Name] = true
			attachments = append(attachments, f.New())
		}
	}
	if b.Spirit != nil {
		g := *b.Spirit
		if g.InitialEnergy != nil || len(g.Regular) != 0 {
			return nil, nil, fmt.Errorf("奇波初始能量和普通因子仅适用于奇波")
		}
		if g.Potential != (KiboPotential{}) {
			return nil, nil, fmt.Errorf("潜能仅适用于奇波")
		}
		if g.Initial != "" {
			return nil, nil, fmt.Errorf("先天因子仅适用于奇波")
		}
		if g.Flash != "" {
			return nil, nil, fmt.Errorf("闪光因子仅适用于奇波")
		}
		d, ok := r.Spirits[g.ID]
		if !ok || d.New == nil {
			return nil, nil, fmt.Errorf("未知灵子卡片 %q", g.ID)
		}
		g.Level = g.EffectiveLevel()
		if _, ok := d.Levels[g.Level]; d.Levels != nil && !ok {
			return nil, nil, fmt.Errorf("%s 不支持灵子等级 %d", d.Name, g.Level)
		}
		if g.Tuning != 0 || g.SourceLevel != 0 || g.SkillLevel != 0 || g.Quality != "" {
			return nil, nil, fmt.Errorf("%s 不支持非零定弦、源脉、技能等级或工艺品质", d.Name)
		}
		if _, err := d.SpiritGrade(g.Stars); err != nil {
			return nil, nil, err
		}
		if d.Role == "" || d.Role == def.Role {
			if err := load(r.Spirits, g); err != nil {
				return nil, nil, err
			}
		}
	}
	equipped := make(map[string]bool, len(b.Items))
	for _, g := range b.Items {
		if g.InitialEnergy != nil || len(g.Regular) != 0 {
			return nil, nil, fmt.Errorf("奇波初始能量和普通因子仅适用于奇波")
		}
		if g.Potential != (KiboPotential{}) {
			return nil, nil, fmt.Errorf("潜能仅适用于奇波")
		}
		if g.Initial != "" {
			return nil, nil, fmt.Errorf("先天因子仅适用于奇波")
		}
		if g.Flash != "" {
			return nil, nil, fmt.Errorf("闪光因子仅适用于奇波")
		}
		if slot := r.Items[g.ID].Slot; slot != "" {
			if equipped[slot] {
				return nil, nil, fmt.Errorf("装备部位 %s 重复", slot)
			}
			equipped[slot] = true
		}
		if err := load(r.Items, g); err != nil {
			return nil, nil, err
		}
	}
	return def.New(b), attachments, nil
}

// SpiritGrade converts the requested stars to a zero-based passive tier.
// Omitted stars retain the original first tier, including for unranked cards.
func (d Gear) SpiritGrade(stars int) (int, error) {
	if stars == 0 {
		return 0, nil
	}
	if d.MaxStars == 0 {
		return 0, fmt.Errorf("%s 暂不支持配置灵子星级", d.Name)
	}
	if stars < 1 || stars > d.MaxStars {
		return 0, fmt.Errorf("%s 灵子星级应为 1 至 %d", d.Name, d.MaxStars)
	}
	return stars - 1, nil
}

// EffectiveLevel defaults an omitted gear level to the first available tier.
func (g GearBuild) EffectiveLevel() int {
	if g.Level == 0 {
		return 1
	}
	return g.Level
}
