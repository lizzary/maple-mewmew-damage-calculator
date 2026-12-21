package combat

import (
	"fmt"
	"hash/fnv"
	"math/rand"
	"slices"
)

// NewKibo wires the common progression rules into the card's factory.
func NewKibo(g Gear, newCard func(int) Attachment) Gear {
	g.LevelTiers = []int{1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	// Omitted source uses stage I. Stage II raises stats, III–VI also raise the skill.
	g.SkillLevelBySource = []int{1, 1, 1, 2, 3, 4, 5}
	g.CooldownMS = g.EffectiveKiboCooldownMS()
	g.KiboMaxEnergy = g.EffectiveKiboMaxEnergy()
	g.New = func(b GearBuild) (Attachment, error) {
		if err := b.Potential.Validate(); err != nil {
			return nil, err
		}
		if !slices.Contains(g.LevelTiers, b.EffectiveLevel()) {
			return nil, fmt.Errorf("%s 不支持奇波等级 %d", g.Name, b.Level)
		}
		if b.SourceLevel < 0 || b.SourceLevel >= len(g.SkillLevelBySource) {
			return nil, fmt.Errorf("%s 源脉阶段应为 1 至 %d，省略时取初始阶段", g.Name, len(g.SkillLevelBySource)-1)
		}
		if b.Tuning != 0 || b.Stars != 0 {
			return nil, fmt.Errorf("%s 不支持定弦或升星配置", g.Name)
		}
		level := b.SkillLevel
		if level == 0 {
			level = g.SkillLevelBySource[b.SourceLevel]
		}
		if level < 1 || level > 5 {
			return nil, fmt.Errorf("%s 技能等级应为 1 至 5", g.Name)
		}
		return newCard(level), nil
	}
	return g
}

// NewKiboJointStrike includes the approach in the offsets from player input.
func NewKiboJointStrike(name string, stopFrames int, hit KiboHit) KiboJointStrike {
	const preparationMS = 200
	return KiboJointStrike{
		Hits: []KiboHit{hit}, Name: name, PreparationMS: preparationMS, CooldownMS: 5000,
		TimeStop: TimeStop{{preparationMS, preparationMS + FramesMS(stopFrames)}},
	}
}

// ScalePercent applies the cap to the complete conversion, including the
// fixed term. Rates and cap use percentage points, Buff expects a fraction.
func ScalePercent(base, perUnit, cap, units float64) float64 {
	return min(cap, base+perUnit*units) / 100
}

// BuffPair separates the partner's modifier from the kibo's own panel.
func BuffPair(ctx Context, b Buff) {
	b.Target = "self"
	b.PartnerOnly = true
	ctx.Buff(b)
	b.Key += ".kibo"
	b.PartnerOnly = false
	b.KiboOnly = true
	ctx.Buff(b)
}

// BuffElementPair always benefits the kibo. Only the partner needs the element.
func BuffElementPair(ctx Context, element string, b Buff) {
	if ctx.HasElement(element) {
		BuffPair(ctx, b)
		return
	}
	b.Target = "self"
	b.KiboOnly = true
	ctx.Buff(b)
}

// NewRand gives each card and slot an independent, replayable random stream.
func NewRand(id string, slot int) *rand.Rand {
	h := fnv.New32a()
	h.Write([]byte(id))
	return rand.New(rand.NewSource(int64(h.Sum32()) + int64(slot)))
}
