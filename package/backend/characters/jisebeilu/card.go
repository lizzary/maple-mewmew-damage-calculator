package jisebeilu

import (
	"fmt"
	"maple/combat"
)

type card struct {
	levels                map[string]int
	lightStage, nextHeavy int
	breakDeadline         int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.levels[string(action)])-1] / 100
}

// 每次只选一种属性。优先消耗能提供更多印记的一种，同数时依技能文案顺序取雷。
func marks(ctx combat.Context, limit int) (string, int) {
	thunder, dark := min(limit, ctx.Marks("thunder")), min(limit, ctx.Marks("dark"))
	if dark > thunder {
		return "dark", dark
	}
	return "thunder", thunder
}

func react(ctx combat.Context, limit int) int {
	element, n := marks(ctx, limit)
	ctx.ConsumeMarks(element, n)
	ctx.Burst(element, n)
	ctx.Pursuit(n)
	return n
}

func (c *card) OnEvent(ctx combat.Context, s combat.Signal) {
	if s.Kind == "toughnessReset" && c.breakDeadline > ctx.Now() {
		ctx.Buff(combat.Buff{Key: "jisebeilu.breakAttack", Name: "女仆的逐客令·破势", Target: "team", DurationMS: 15000, Attack: c.ratio("breakAttack", combat.Q)})
		c.breakDeadline = 0
	}
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		stage := c.lightStage%5 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("女仆的清扫·轻击%d", stage)
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 500, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = stage, 0
			if stage >= 2 {
				c.nextHeavy = 2
				if stage >= 4 {
					c.nextHeavy = 3
				}
			}
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
		}}, nil
	case combat.Heavy:
		// 两型蓄力重击按满蓄力。E、入场或对应普攻段可衔接二型，Q、普攻四五段可衔接三型。
		key, name, limit := "heavy", "女仆的清扫·重击", 0
		switch c.nextHeavy {
		case 2:
			key, name, limit = "heavy2", "女仆的清扫·重击第二型", 1
		case 3:
			key, name, limit = "heavy3", "女仆的清扫·重击第三型", 2
		}
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 0
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
			if limit > 0 {
				n := react(ctx, limit)
				ctx.Buff(combat.Buff{Key: "jisebeilu.might", Name: "怪力", Target: "team", DurationMS: 12000, BreakEfficiency: .30})
				for range n {
					ctx.ApplyResource(key + "Break")
				}
				combat.SetRemainingSkillCooldown(ctx, max(0, ctx.Cooldown("e")-3000))
			}
		}}, nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("女仆的问候礼冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "女仆的问候礼", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 2
			ctx.Hit(combat.Hit{Name: "女仆的问候礼", Ratio: c.ratio("e", a)})
			ctx.AddMarks("thunder", 1)
			ctx.AddMarks("dark", 1)
			ctx.SetCooldown("e", 16000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "女仆的逐客令", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 3
			c.breakDeadline = ctx.Now() + 12000
			ctx.Hit(combat.Hit{Name: "女仆的逐客令", Ratio: c.ratio("q", a)})
			n := react(ctx, 2)
			for range n {
				ctx.ApplyResource("qBreak")
			}
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "女仆的心得", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.lightStage, c.nextHeavy = 0, 2
			ctx.Hit(combat.Hit{Name: "女仆的心得", Ratio: c.ratio("entry", a)})
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.lightStage, c.nextHeavy = 0, 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("姬瑟贝露不支持动作 %q", a)
	}
}
