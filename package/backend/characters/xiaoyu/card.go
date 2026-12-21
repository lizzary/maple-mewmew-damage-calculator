package xiaoyu

import (
	"fmt"
	"maple/characters/progression"
	"maple/combat"
)

// The attack step is chosen on input. Hits, marks and self-buffs take effect
// when that attack finishes. Each call to New owns a fresh copy of this state.
type card struct {
	tuning, bondGeneration int
	levels                 map[string]int
	gauge, attackStacks    int
	nextLight              int // zero starts a fresh chain
	previous               combat.Action
	afterFinisher          bool
	comboBonded            bool
}

func (c *card) resetChain() {
	c.nextLight = 0
	c.afterFinisher = false
	c.previous = ""
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	level := max(1, c.levels[string(skill)])
	return skills[table][level-1] / 100
}

func (c *card) OnEvent(ctx combat.Context, sig combat.Signal) {
	if c.tuning >= 6 && sig.Kind == "hit" && sig.Slot == ctx.Slot() && sig.Overlimit && !sig.Kibo {
		ctx.Buff(combat.Buff{Key: "xiaoyu.longing", Name: "千里寄相思", Target: "self", OverlimitCritRate: .15, DurationMS: 15000})
	}
}

func (c *card) applyAttackBuff(ctx combat.Context, stacks int) {
	if !ctx.HasBuff(attackKey) {
		c.attackStacks = 0
	}
	// A new qualifying attack refreshes the shared eight-second stack timer.
	c.attackStacks = min(maxAttackStacks, c.attackStacks+stacks)
	perStack := attackPerStack
	if c.tuning >= 2 {
		perStack = .12
	}
	ctx.Buff(combat.Buff{Key: attackKey, Name: "玉未央", Target: "self", DurationMS: attackDurationMS, Attack: float64(c.attackStacks) * perStack})
}

func (c *card) bond(ctx combat.Context) {
	c.gauge = 0
	c.resetChain()
	b := combat.Buff{Key: bondKey, Name: "与君结缘", Target: "self", DurationMS: bondDurationMS, Overlimit: bondedOverlimit}
	if c.tuning >= 1 {
		b.Damage = .20
	}
	if c.tuning >= 6 {
		b.OverlimitDamage = .30
	}
	ctx.Buff(b)
	if c.tuning >= 4 {
		// 101010129 注入 101010216，首帧即触发 101010217，刷新时取消旧序列。
		c.bondGeneration++
		generation := c.bondGeneration
		for ms := 0; ms < bondDurationMS; ms += 1000 {
			ctx.After(ms, func(ctx combat.Context) {
				if generation == c.bondGeneration {
					ctx.RestoreEnergy(3)
				}
			})
		}
	}
}

func (c *card) gainGauge(ctx combat.Context, amount int) {
	c.gauge += amount
	ctx.Log(fmt.Sprintf("缘结值 %d/%d", min(c.gauge, bondThreshold), bondThreshold))
	if c.gauge >= bondThreshold {
		// 仅星决推迟授印。普通重击攒满时先授印，再触发四弦首跳。
		ctx.AddMarks("wind", bondMarks)
		c.bond(ctx)
	}
}

func burstMarks(ctx combat.Context, element string, limit int) {
	if n := ctx.ConsumeMarks(element, limit); n > 0 {
		ctx.Burst(element, n)
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	bonded := ctx.HasBuff(bondKey)
	sameForm := c.comboBonded == bonded
	canSpecial := sameForm && (c.afterFinisher || c.previous == combat.E || (c.previous == combat.Q && bonded))
	switch action {
	case combat.Light:
		// For the documented Q → E → light ×3 rotation, E branches into
		// bonded lights 2 and 3, followed by the enhanced special heavy.
		if bonded && canSpecial && c.nextLight == 0 {
			return c.special(true), nil
		}
		return c.light(bonded, sameForm), nil
	case combat.Heavy:
		if canSpecial {
			return c.special(bonded), nil
		}
		return c.heavy(bonded), nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("落花影冷却中，还需 %d 毫秒", ms)
		}
		frames := eFrames
		if bonded {
			frames = bondedEFrames
		}
		return combat.Plan{Name: "落花影", DurationMS: combat.FramesMS(frames), KiboResponseFrame: 15, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "落花影", Ratio: c.ratio("e", combat.E)})
			burstMarks(ctx, "light", 1)
			ctx.SetCooldown("e", skillCooldownMS)
			c.resetChain()
			c.previous = combat.E
			c.comboBonded = ctx.HasBuff(bondKey)
			if c.comboBonded {
				c.nextLight = 2
			}
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "世间缘", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			// 官方修复说明第 7 条：星决立即结缘，两枚风印仍在引爆后授予。
			// 101010207 与四弦 101010221 均在第 1 帧，早于星决命中。
			c.bond(ctx)
			c.applyAttackBuff(ctx, 1)
			if c.tuning >= 4 {
				ctx.AddMarks("light", 1)
			}
			ctx.Hit(combat.Hit{Name: "世间缘", Ratio: c.ratio("q", combat.Q)})
			burstMarks(ctx, "wind", 3)
			burstMarks(ctx, "light", 3)
			ctx.AddMarks("wind", bondMarks)
			c.comboBonded = true
			c.previous = combat.Q
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "驭仙风", DurationMS: combat.FramesMS(entryFrames), TimeStop: entryTimeStop, Apply: func(ctx combat.Context) {
			c.resetChain()
			// 17415896404840000 第 1 帧挂 207、215，后者注入满层和风印，第 55 帧发射。
			if c.tuning >= 2 {
				c.applyAttackBuff(ctx, maxAttackStacks)
				ctx.AddMarks("wind", 1)
			} else {
				c.applyAttackBuff(ctx, 1)
			}
			ctx.Hit(combat.Hit{Name: "驭仙风", Ratio: c.ratio("entry", combat.Entry)})
			burstMarks(ctx, "wind", 1)
			ctx.SetCooldown("entry", entryCooldownMS)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.resetChain() }}, nil
	default:
		return combat.Plan{}, fmt.Errorf("涂山小玉不支持动作 %q", action)
	}
}

func (c *card) light(bonded, sameForm bool) combat.Plan {
	table, prefix, bases := "light", "画扇春·普攻", lightBase[:]
	frames := lightFrames[:]
	if bonded {
		table, prefix, bases = "bondedLight", "结缘普攻", bondedLightBase[:]
		frames = bondedLightFrames[:]
	}
	stage := 1
	if sameForm && c.nextLight > 0 {
		stage = c.nextLight
	}
	name := fmt.Sprintf("%s第%d段", prefix, stage)
	return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("%s%d", table, stage), DurationMS: combat.FramesMS(frames[stage-1]), KiboResponseFrame: 3, Apply: func(ctx combat.Context) {
		ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(bases[stage-1], c.levels["light"])})
		c.previous, c.comboBonded, c.afterFinisher = combat.Light, bonded, stage == len(bases)
		if c.afterFinisher {
			c.nextLight = 0
			if !bonded {
				ctx.AddMarks("wind", 1)
			}
		} else {
			c.nextLight = stage + 1
		}
	}}
}

func (c *card) heavy(bonded bool) combat.Plan {
	table, name := "heavy", "画扇春·重击"
	frames := heavyFrames
	if bonded {
		table, name = "bondedHeavy", "画扇春·强化重击"
		frames = bondedHeavyFrames
	}
	return combat.Plan{Name: name, ResourceKey: table, DurationMS: combat.FramesMS(frames), Apply: func(ctx combat.Context) {
		c.applyAttackBuff(ctx, 1)
		ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(table, combat.Heavy)})
		c.resetChain()
		if !bonded {
			gauge := heavyGauge
			if c.tuning >= 1 {
				gauge += 7 * 3 // 七次普通重击接触；特殊重击另走固定的40点。
			}
			c.gainGauge(ctx, gauge)
		}
	}}
}

func (c *card) special(bonded bool) combat.Plan {
	table, name := "specialHeavy", "画扇春·特殊重击"
	frames := specialFrames
	if bonded {
		table, name = "bondedSpecial", "画扇春·强化特殊重击"
		frames = bondedSpecialFrames
	}
	return combat.Plan{Name: name, Action: combat.Heavy, ResourceKey: table, DurationMS: combat.FramesMS(frames), Apply: func(ctx combat.Context) {
		c.applyAttackBuff(ctx, 1)
		ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(table, combat.Heavy)})
		limit := 1
		if c.tuning >= 6 {
			limit = 2
		}
		if spent := ctx.ConsumeMarks("wind", limit); spent > 0 {
			ctx.Burst("wind", spent)
			if spent == 2 {
				ctx.AddMarks("wind", 1)
			}
		}
		c.resetChain()
		if !bonded {
			c.nextLight, c.comboBonded = 3, false
			c.gainGauge(ctx, specialGauge)
		}
	}}
}
