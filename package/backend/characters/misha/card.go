package misha

import (
	"fmt"
	"maple/characters/progression"
	"maple/combat"
)

type card struct {
	tuning, thornStacks, healStacks int
	fastHeavy                       bool
	levels                          map[string]int
	stage, stacks                   int
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	return skills[table][max(1, c.levels[string(skill)])-1] / 100
}

func teamBonus(ctx combat.Context, key, name string, value float64) {
	for _, element := range []string{"wind", "wood"} {
		ctx.Buff(combat.Buff{Key: key + "." + element, Name: name, Element: element, Target: "team", Damage: value, DurationMS: 24000})
	}
}

// 木桩模型默认生成即拾取。整批种子在同一时点刷新计时。
func (c *card) pick(ctx combat.Context, action combat.Action, healing, energy int) {
	if !ctx.HasBuff("misha.seed.wood") {
		c.stacks = 0
	}
	c.stacks = min(4, c.stacks+healing+energy)
	perStack := min(.08, .04+.01*ctx.BaseHP()/4000)
	teamBonus(ctx, "misha.seed", "育树之风", float64(c.stacks)*perStack)
	if energy > 0 {
		if c.tuning >= 6 {
			energy *= 2
		}
		ctx.RestoreTeamEnergy("", float64(energy))
	}
	if healing > 0 {
		ctx.Log("拾取蝶生之种·全队治疗")
		ctx.Heal(combat.Heal{Name: "蝶生之种", Action: action, Amount: ctx.MaxHP() * seedHealFraction * float64(healing)})
	}
}

func (c *card) thorns(ctx combat.Context, action combat.Action) {
	if c.tuning < 1 || !ctx.HasBuff("misha.thorns") {
		c.thornStacks = 0
	}
	c.thornStacks = min(2, c.thornStacks+1)
	ctx.Buff(combat.Buff{Key: "misha.thorns", Name: "荆棘", Target: "enemy", DurationMS: 24000, DefenseReduction: float64(c.thornStacks) * c.ratio("thorns", action)})
	if c.tuning >= 2 {
		for _, element := range []string{"wind", "wood"} {
			ctx.Buff(combat.Buff{Key: "misha.vines." + element, Name: "枝叶于渴望中蔓延", Element: element, Target: "enemy", Vulnerability: .15, DurationMS: 24000})
		}
	}
}

// 每段全队治疗只叠一次，不按受疗人数或蝶生之种计数。低弦沿用原有合并治疗事件。
func (c *card) heal(ctx combat.Context, name, table string, action combat.Action, count int) {
	ratio := c.ratio(table, action)
	h := combat.Heal{Name: name, Action: action, Amount: ctx.MaxHP() * ratio}
	if c.tuning < 6 {
		h.Amount = float64(count) * ctx.MaxHP() * ratio
		ctx.Heal(h)
		return
	}
	if !ctx.HasBuff("misha.fruit.wood") {
		c.healStacks = 0
	}
	for range count {
		ctx.Heal(h)
		c.healStacks = min(6, c.healStacks+1)
		teamBonus(ctx, "misha.fruit", "果实于岁月中酝酿", .04*float64(c.healStacks))
	}
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%len(lightBase) + 1
		name := fmt.Sprintf("轻语·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: fmt.Sprintf("light%d", stage), DurationMS: combat.FramesMS(lightFrames[stage-1]), Healing: stage == 3, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: name, Ratio: progression.Ratio(lightBase[stage-1], c.levels["light"])})
			c.stage = stage
			if stage == 3 {
				c.pick(ctx, action, 1, 0)
			}
			if stage == 4 {
				c.thorns(ctx, action)
			}
		}}, nil
	case combat.Heavy:
		p := combat.Plan{Name: "轻语·重击", DurationMS: combat.FramesMS(heavyFrames)}
		if c.fastHeavy {
			p.Name, p.DurationMS = "轻语·快速重击", combat.FramesMS(fastHeavyFrames)
		}
		if c.tuning >= 1 {
			p.During = &combat.Buff{Key: "misha.poise", Name: "根脉于幽暗中积蓄", Target: "self", Poise: 1}
		}
		p.Apply = func(ctx combat.Context) {
			c.stage = 0
			c.fastHeavy = false
			ctx.Hit(combat.Hit{Name: p.Name, Ratio: c.ratio("heavy", action)})
			c.thorns(ctx, action)
		}
		return p, nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("浮茵冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "浮茵", DurationMS: combat.FramesMS(eFrames), Apply: func(ctx combat.Context) {
			c.stage = 0
			ratio := c.ratio("e", action)
			if c.tuning >= 4 {
				ratio *= 1.10
			}
			ctx.Hit(combat.Hit{Name: "浮茵", Ratio: ratio})
			ctx.AddMarks("wind", 1)
			c.pick(ctx, action, 0, 4)
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "森之祈愿", DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Healing: true, Apply: func(ctx combat.Context) {
			c.stage = 0
			c.fastHeavy = c.tuning >= 2
			ratio := c.ratio("q", action)
			if c.tuning >= 1 {
				ratio *= 1.12
			}
			ctx.Hit(combat.Hit{Name: "森之祈愿", Ratio: ratio})
			ctx.AddMarks("wood", 1)
			ctx.AddMarks("wind", 1)
			// 两属性可选时依照技能文案顺序优先木。
			for _, element := range []string{"wood", "wind"} {
				if ctx.ConsumeMarks(element, 1) == 0 {
					continue
				}
				ctx.Burst(element, 1)
				bonus := min(.32, c.ratio("qBonus", action)+.01*ctx.BaseHP()/1000)
				if c.tuning >= 4 {
					bonus += .16 // 107002284/285：基础32%，封顶48%。
				}
				teamBonus(ctx, "misha.prayer", "森之祈愿", bonus)
				break
			}
			c.heal(ctx, "森之祈愿", "qHeal", action, 5)
			c.pick(ctx, action, 3, 3)
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
		}
		return combat.Plan{Name: "林隙留影", Healing: true, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Log("林隙留影·全队治疗")
			c.heal(ctx, "林隙留影", "exit", action, 4)
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("米砂不支持动作 %q", action)
	}
}
