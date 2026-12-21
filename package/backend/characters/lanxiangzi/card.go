package lanxiangzi

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning, soulStacks                             int
	skillLevels                                    map[string]int
	lightStage, coffin, shocks, generation, stacks int
}

func (c *card) ratio(table string, a combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(a)])-1] / 100
}

func (c *card) grantBuff(ctx combat.Context) {
	if !ctx.HasBuff("lanxiangzi.courage") {
		c.stacks = 0
	}
	c.stacks = min(3, c.stacks+1)
	// 101014153：函数 2061 的斜率覆盖值为 4167，先换算万分点，再转为比例。
	perStack := min(.10, .05+ctx.BaseOverlimit()*4167/1e8)
	if c.tuning >= 6 {
		perStack += .10 // 101014154 同时提高基础值与每层上限。
	}
	// 全属性增伤进入各元素乘区；星决技的全队通用增伤另行结算。
	ctx.Buff(combat.Buff{Key: "lanxiangzi.courage", Name: "鼓起勇气", Target: "team", ElementalDamage: perStack * float64(c.stacks), DurationMS: 24000})
}

func (c *card) upgrade(ctx combat.Context, steps int) {
	// 官方修复说明第 13 条：满级后再升级仍触发鼓起勇气。
	for i := 0; i < steps && c.coffin > 0; i++ {
		c.coffin = min(3, c.coffin+1)
		c.grantBuff(ctx)
	}
}

// 480141021/030 分别监听重击、离场的魂影首击与三型木棺的魂影。
func (c *card) soulHit(ctx combat.Context) {
	if c.tuning < 6 {
		return
	}
	if !ctx.HasBuff("lanxiangzi.soul") {
		c.soulStacks = 0
	}
	c.soulStacks = min(3, c.soulStacks+1)
	ctx.Buff(combat.Buff{Key: "lanxiangzi.soul", Name: "魂安身宁", Target: "enemy", DefenseReduction: .04 * float64(c.soulStacks), DurationMS: 24000})
}

func (c *card) shock(ctx combat.Context, name string, ratio float64) {
	ctx.Hit(combat.Hit{Name: name, Ratio: ratio})
	if c.tuning >= 1 {
		ctx.RestoreTeamEnergy("", 2)
	}
}

func (c *card) summon(ctx combat.Context, action combat.Action) {
	c.coffin, c.shocks = 1, 0
	c.generation++
	current := c.generation
	if c.tuning >= 2 {
		// 480141031 两击合并，跟随召棺技能等级，不计入三型的补印轮数。
		c.shock(ctx, "百毒不侵·冲击", c.ratio("summonShock", action))
		ctx.ApplyResource("summonShock")
		ctx.Buff(combat.Buff{Key: "lanxiangzi.antidote", Name: "百毒不侵", Target: "team", OverlimitCritRate: .15, DurationMS: 24000})
	}
	c.grantBuff(ctx)
	if action == combat.Q || c.tuning >= 4 {
		c.upgrade(ctx, 1)
	}
	for tick := 1; tick <= 6; tick++ {
		ctx.After(tick*3000, func(ctx combat.Context) {
			if current != c.generation {
				return
			}
			key := fmt.Sprintf("coffin%d", c.coffin)
			ctx.Hit(combat.Hit{Name: fmt.Sprintf("幽寒柩·%d型", c.coffin), Element: "dark", Ratio: c.ratio(key, combat.E)})
			ctx.ApplyResource(key)
			if c.coffin == 3 {
				c.soulHit(ctx)
				c.shock(ctx, "幽寒柩·冲击", c.ratio("shock", combat.E))
				ctx.ApplyResource("shock")
				c.shocks++
				if c.shocks%2 == 0 {
					ctx.AddMarks("ice", 1)
				}
			}
			if tick == 6 {
				c.coffin = 0
			}
		})
	}
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		stage := c.lightStage%4 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("湮魂·轻击%d", stage)
		responseFrame := [...]int{12, 12, 0, 0}[stage-1]
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(lightFrames[stage-1]), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
			if stage == 4 {
				c.upgrade(ctx, 1)
			}
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "湮魂·重击", DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "湮魂·重击", Ratio: c.ratio("heavy", a)})
			c.soulHit(ctx)
		}}, nil
	case combat.E:
		if ctx.Cooldown("e") > 0 {
			return combat.Plan{}, fmt.Errorf("幽寒柩冷却还剩 %d ms", ctx.Cooldown("e"))
		}
		return combat.Plan{Name: "幽寒柩", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(eFrames), KiboResponseFrame: 29, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ratio, marks := c.ratio("e", a), 1
			if c.tuning >= 1 {
				ratio *= 1.10 // 480141008/009，仅星鸣技落地，不含独立冲击与周期伤害。
			}
			if c.tuning >= 4 {
				marks++
			}
			ctx.Hit(combat.Hit{Name: "幽寒柩", Ratio: ratio})
			ctx.ApplyResource("e")
			ctx.AddMarks("ice", marks)
			// 已有木棺只升级，沿用其攻击节拍。
			if c.coffin == 0 {
				c.summon(ctx, a)
			} else {
				c.upgrade(ctx, 1)
			}
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		// 无棺时召唤第二型，触发召唤伤害；已有木棺时只升级。
		return combat.Plan{Name: "深窟幽兰", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "深窟幽兰", Element: "dark", Ratio: c.ratio("q", a)})
			ctx.ApplyResource("q")
			if c.coffin == 0 {
				ctx.Hit(combat.Hit{Name: "深窟幽兰·召棺", Element: "ice", Ratio: c.ratio("qIce", a)})
				ctx.ApplyResource("qIce")
				c.summon(ctx, a)
			} else {
				c.upgrade(ctx, 2)
			}
			ctx.AddMarks("dark", 2)
			ctx.Buff(combat.Buff{Key: "lanxiangzi.q", Name: "深窟幽兰·全队增伤", Target: "team", DurationMS: 24000, Damage: c.ratio("qBonus", a)})
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.lightStage = 0 }}, nil
		}
		return combat.Plan{Name: "护影箓", Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "护影箓", Ratio: c.ratio("exit", a)})
			c.soulHit(ctx)
			ctx.Buff(combat.Buff{Key: "lanxiangzi.freeze", Name: "护影箓·冰冻", Target: "enemy", Status: combat.FrozenTarget, DurationMS: 1000})
			ctx.AddMarks("ice", 1)
			c.upgrade(ctx, 1)
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("兰香子不支持动作 %q", a)
	}
}
