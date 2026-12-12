// Package public defines the progression shared by kibo cards.
package public

import (
	"fmt"
	"slices"

	"maple/combat"
)

type ActiveSkill struct {
	Name       string
	CooldownMS int // zero uses the default kibo cooldown
}

func Definition(id, name string, active ActiveSkill, rarity string, skills map[string][]float64, newCard func(int) combat.Attachment, initialCandidates, flashCandidates []string, traits ...string) combat.Gear {
	levels := []int{1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	// 0 uses the initial tier. Entering II adds panel stats; entering III–VI raises the skill.
	skillLevelBySource := []int{1, 1, 1, 2, 3, 4, 5}
	def := combat.Gear{
		ID: id, Name: name, ActiveSkill: active.Name, CooldownMS: active.CooldownMS, Rarity: rarity, Skills: skills,
		LevelTiers: levels, SkillLevelBySource: skillLevelBySource, Traits: traits,
		InitialCandidates: initialCandidates, FlashCandidates: flashCandidates,
		New: func(b combat.GearBuild) (combat.Attachment, error) {
			if !slices.Contains(levels, b.EffectiveLevel()) {
				return nil, fmt.Errorf("%s 不支持奇波等级 %d", name, b.Level)
			}
			if b.SourceLevel < 0 || b.SourceLevel >= len(skillLevelBySource) {
				return nil, fmt.Errorf("%s 源脉阶段应为 1 至 %d，省略时取初始阶段", name, len(skillLevelBySource)-1)
			}
			if b.Tuning != 0 || b.Stars != 0 {
				return nil, fmt.Errorf("%s 不支持定弦或升星配置", name)
			}
			level := b.SkillLevel
			if level == 0 {
				level = skillLevelBySource[b.SourceLevel]
			}
			if level < 1 || level > 5 {
				return nil, fmt.Errorf("%s 技能等级应为 1 至 5", name)
			}
			return newCard(level), nil
		},
	}
	def.CooldownMS = def.EffectiveKiboCooldownMS()
	return def
}

// LevelStat uses the validated kibo tiers: level 1 followed by 10 to 100.
func LevelStat(build *combat.GearBuild, values []float64) float64 {
	if build == nil {
		return values[0]
	}
	return values[build.EffectiveLevel()/10]
}
