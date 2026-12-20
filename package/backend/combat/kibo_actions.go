package combat

import "fmt"

// KiboHit describes a group of equal contacts. Percent is per contact, in
// skill-level order. Only joint strikes use Frame (relative to launch).
type KiboHit struct {
	Name           string    `json:"name,omitempty"`
	Element        string    `json:"element,omitempty"`
	NoElementTag   bool      `json:"noElementTag,omitempty"`
	Percent        []float64 `json:"percent"`
	Count          int       `json:"count,omitempty"`
	ToughnessRatio float64   `json:"toughnessRatio,omitempty"`
	Frame          int       `json:"frame,omitempty"`
}

// A variant is chosen before the cast signal consumes charges. Planning is
// read-only: a rejected cast must leave both the card and the catalog intact.
type signatureVariant interface {
	Signature(ctx Context, base []KiboHit) (durationMS int, hits []KiboHit)
}

func applyKiboHits(ctx Context, action Action, name string, level int, groups []KiboHit) {
	var contact int
	for _, group := range groups {
		hit := Hit{
			Name: group.Name, Kibo: true, Element: group.Element, Ratio: group.Percent[level-1] / 100,
			ToughnessRatio: group.ToughnessRatio, BreakRemaining: action == JointStrike, NoElementTag: group.NoElementTag,
		}
		if hit.Name == "" {
			hit.Name = name
		}
		for range max(1, group.Count) {
			contact++
			hit.KiboContact = contact
			ctx.Hit(hit)
		}
	}
}

// KiboActions implements Card on the companion's own lane. The species'
// attachment owns its state and reacts to cast, contact and completion.
type KiboActions struct {
	Gear    *Gear
	Level   int
	variant signatureVariant
}

func (g *Gear) Actions(b GearBuild, equipped ...Attachment) KiboActions {
	level := b.SkillLevel
	if level == 0 && len(g.SkillLevelBySource) > b.SourceLevel {
		level = g.SkillLevelBySource[b.SourceLevel]
	}
	k := KiboActions{Gear: g, Level: max(1, level)}
	for _, card := range equipped {
		if v, ok := card.(signatureVariant); ok {
			k.variant = v
			break
		}
	}
	return k
}

func (k KiboActions) Plan(ctx Context, action Action) (Plan, error) {
	g := k.Gear
	var hits []KiboHit
	p := Plan{Action: action}
	switch action {
	case Kibo:
		p.Name, p.DurationMS, p.TimeStop = g.ActiveSkill, g.CastDurationMS, g.TimeStop
		hits = g.Signature
		if k.variant != nil {
			duration, groups := k.variant.Signature(ctx, hits)
			if duration != 0 {
				p.DurationMS = duration
			}
			hits = groups
		}
	case JointStrike:
		p.Name = g.JointStrike.Name
		hits = g.JointStrike.Hits
		if len(hits) != 1 || hits[0].Frame <= 0 {
			return Plan{}, fmt.Errorf("%s 缺少有效的奇波合击命中帧", g.Name)
		}
		p.DurationMS = FramesMS(hits[0].Frame)
	default:
		return Plan{}, fmt.Errorf("不支持的奇波动作 %q", action)
	}
	p.Apply = func(ctx Context) {
		applyKiboHits(ctx, action, p.Name, k.Level, hits)
	}
	return p, nil
}
