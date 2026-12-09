package lanxiangzi

import (
	"fmt"
	"maple/combat"
	"math"
)

type card struct {
	skillLevels                                                 map[string]int
	lightStage, coffin, coffinUntil, shocks, generation, stacks int
}

func (c *card) ratio(table string, a combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(a)])-1] / 100
}

func (c *card) grantBuff(ctx combat.Context) {
	if !ctx.HasBuff("lanxiangzi.courage") {
		c.stacks = 0
	}
	c.stacks = min(3, c.stacks+1)
	perStack := math.Min(.10, .05+math.Floor(ctx.BaseOverlimit()/240)*.01)
	// 全属性增伤进入各元素乘区；星决技的全队通用增伤另行结算。
	ctx.Buff(combat.Buff{Key: "lanxiangzi.courage", Name: "鼓起勇气", Target: "team", ElementalDamage: perStack * float64(c.stacks), DurationMS: 24000})
}

func (c *card) upgrade(ctx combat.Context, steps int) {
	for i := 0; i < steps && c.coffin > 0 && c.coffin < 3; i++ {
		c.coffin++
		c.grantBuff(ctx)
	}
}

func (c *card) summon(ctx combat.Context) {
	c.coffin, c.shocks = 1, 0
	c.coffinUntil = ctx.Now() + 18000
	c.generation++
	current := c.generation
	c.grantBuff(ctx)
	for tick := 1; tick <= 6; tick++ {
		ctx.After(tick*3000, func(ctx combat.Context) {
			if current != c.generation {
				return
			}
			ctx.Hit(combat.Hit{Name: fmt.Sprintf("幽寒柩·%d型", c.coffin), Element: "dark", Ratio: c.ratio(fmt.Sprintf("coffin%d", c.coffin), combat.E)})
			if c.coffin == 3 {
				ctx.Hit(combat.Hit{Name: "幽寒柩·冲击", Ratio: c.ratio("shock", combat.E)})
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
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
			if stage == 4 {
				c.upgrade(ctx, 1)
			}
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "湮魂·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "湮魂·重击", Ratio: c.ratio("heavy", a)})
		}}, nil
	case combat.E:
		if ctx.Cooldown("e") > 0 {
			return combat.Plan{}, fmt.Errorf("幽寒柩冷却还剩 %d ms", ctx.Cooldown("e"))
		}
		return combat.Plan{Name: "幽寒柩", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "幽寒柩", Ratio: c.ratio("e", a)})
			ctx.AddMarks("ice", 1)
			// 无棺时 E 建立初始型；场上已有木棺时按文案升一级，沿用其攻击节拍。
			if c.coffin == 0 {
				c.summon(ctx)
			} else {
				c.upgrade(ctx, 1)
			}
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		// 无棺时从零提升两级，触发召唤伤害；已有木棺时只升级。
		key := "q"
		if c.coffinUntil <= ctx.Now()+1000 {
			key = "qSummon"
		}
		return combat.Plan{Name: "深窟幽兰", ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "深窟幽兰", Element: "dark", Ratio: c.ratio("q", a)})
			if c.coffin == 0 {
				ctx.Hit(combat.Hit{Name: "深窟幽兰·召棺", Element: "ice", Ratio: c.ratio("qIce", a)})
				c.summon(ctx)
				c.upgrade(ctx, 1)
			} else {
				c.upgrade(ctx, 2)
			}
			ctx.AddMarks("dark", 2)
			ctx.Buff(combat.Buff{Key: "lanxiangzi.q", Name: "深窟幽兰·全队增伤", Target: "team", DurationMS: 24000, Damage: .15})
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.lightStage = 0 }}, nil
		}
		return combat.Plan{Name: "护影箓", Apply: func(ctx combat.Context) {
			c.lightStage = 0
			ctx.Hit(combat.Hit{Name: "护影箓", Ratio: c.ratio("exit", a)})
			ctx.Buff(combat.Buff{Key: "lanxiangzi.freeze", Name: "护影箓·冰冻", Target: "enemy", DurationMS: 1000})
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
