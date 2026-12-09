package combat

import "fmt"

// Registry is assembled once from Go definitions. Factories allocate isolated
// per-simulation state, including for two builds using the same equipment.
type Registry struct {
	Characters map[string]Character `json:"characters"`
	Kibo       map[string]Gear      `json:"kibo"`
	Items      map[string]Gear      `json:"items"`
	Spirits    map[string]Gear      `json:"spirits"`
}

type Gear struct {
	Slot               string                              `json:"slot,omitempty"` // weapon, upper, lower, earring, ring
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
	LevelTiers         []int                               `json:"levelTiers,omitempty"`         // selectable levels for cards without panel data
	SkillLevelBySource []int                               `json:"skillLevelBySource,omitempty"` // indexed by current source stage; 0 is the default
	ActiveSkill        string                              `json:"activeSkill,omitempty"`
	CooldownMS         int                                 `json:"cooldownMs,omitempty"` // base cooldown of the active kibo skill
	Traits             []string                            `json:"traits,omitempty"`     // fixed kibo passive skills
	Skills             map[string][]float64                `json:"skills,omitempty"`
	New                func(GearBuild) (Attachment, error) `json:"-"`
}

// EffectiveKiboCooldownMS defaults an omitted kibo skill cooldown to five seconds.
func (g Gear) EffectiveKiboCooldownMS() int {
	if g.CooldownMS == 0 {
		return 5000
	}
	return g.CooldownMS
}

// Each attachment receives team events with its owner's context. A set bonus
// can inspect the complete build on equip and respond to later hit/switch events.
type Signal struct {
	Kind       string // equip, battleStart, cast, healingCast, action, hit, heal, shield, switch, enterField, kibo, toughnessReset, markGain, markConsume
	Slot       int    // source slot (new active slot for switch)
	TargetSlot int    // recipient of a heal or shield
	Action     Action
	Name       string
	Damage     float64
	CritChance float64 // probability of an ordinary critical hit, zero on true/overlimit hits
	Count      int     // number of marks actually gained or consumed
	Element    string  // resolved damage element on hit
	Overlimit  bool
	Build      Build // populated on equip and kibo
}
type Attachment interface{ OnEvent(Context, Signal) }

func (r Registry) Load(b Build) (Card, []Attachment, error) {
	def, ok := r.Characters[b.ID]
	if !ok || def.New == nil {
		return nil, nil, fmt.Errorf("未知角色 %q", b.ID)
	}
	if _, ok := def.Levels[b.Level]; !ok {
		return nil, nil, fmt.Errorf("%s 不支持等级 %d", b.ID, b.Level)
	}
	if b.Tuning != 0 {
		return nil, nil, fmt.Errorf("%s 仅支持定弦 0", b.ID)
	}
	for key, level := range b.Skills {
		switch key {
		case "light", "heavy", "e", "q", "entry", "exit", "passive":
		default:
			return nil, nil, fmt.Errorf("未知技能 %q", key)
		}
		tiers := len(def.Skills[key])
		if tiers == 0 {
			return nil, nil, fmt.Errorf("%s 没有可配置的 %s 技能", b.ID, key)
		}
		if level < 1 || level > tiers {
			return nil, nil, fmt.Errorf("技能 %s 等级应为 1 至 %d", key, tiers)
		}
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
		if err := load(r.Kibo, *b.Kibo); err != nil {
			return nil, nil, err
		}
	}
	if b.Spirit != nil {
		g := *b.Spirit
		d, ok := r.Spirits[g.ID]
		if !ok || d.New == nil {
			return nil, nil, fmt.Errorf("未知灵子卡片 %q", g.ID)
		}
		g.Level = g.EffectiveLevel()
		if _, ok := d.Levels[g.Level]; d.Levels != nil && !ok {
			return nil, nil, fmt.Errorf("%s 不支持灵子等级 %d", d.Name, g.Level)
		}
		if g.Tuning != 0 || g.Stars != 0 || g.SourceLevel != 0 || g.SkillLevel != 0 || g.Quality != "" {
			return nil, nil, fmt.Errorf("%s 仅支持定弦 0 和等级配置", d.Name)
		}
		if d.Role == "" || d.Role == def.Role {
			if err := load(r.Spirits, g); err != nil {
				return nil, nil, err
			}
		}
	}
	equipped := make(map[string]bool, len(b.Items))
	for _, g := range b.Items {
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

// EffectiveLevel defaults an omitted gear level to the first available tier.
func (g GearBuild) EffectiveLevel() int {
	if g.Level == 0 {
		return 1
	}
	return g.Level
}
