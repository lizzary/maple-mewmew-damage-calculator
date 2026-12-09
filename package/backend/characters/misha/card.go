package misha

import (
	"fmt"
	"maple/combat"
	"math"
)

type card struct {
	levels        map[string]int
	stage, stacks int
}

func (c *card) ratio(table string, skill combat.Action) float64 {
	return skills[table][max(1, c.levels[string(skill)])-1] / 100
}

func teamBonus(ctx combat.Context, key, name string, value float64) {
	for _, element := range []string{"wind", "wood"} {
		ctx.Buff(combat.Buff{Key: key + "." + element, Name: name, Element: element, Target: "team", Damage: value, DurationMS: 24000})
	}
}

// 木桩模型默认生成即拾取。整批种子在同一时点刷新计时，每颗灵木之种回复一点全队能量。
func (c *card) pick(ctx combat.Context, action combat.Action, healing, energy int) {
	if !ctx.HasBuff("misha.seed.wood") {
		c.stacks = 0
	}
	c.stacks = min(4, c.stacks+healing+energy)
	perStack := min(.08, .04+.01*math.Floor(ctx.BaseHP()/4000))
	teamBonus(ctx, "misha.seed", "育树之风", float64(c.stacks)*perStack)
	if energy > 0 {
		ctx.RestoreTeamEnergy("", float64(energy))
	}
	if healing > 0 {
		ctx.Log("拾取蝶生之种·全队治疗")
		ctx.Heal(combat.Heal{Name: "蝶生之种", Action: action, Amount: ctx.MaxHP() * seedHealFraction * float64(healing)})
	}
}

func (c *card) thorns(ctx combat.Context, action combat.Action) {
	ctx.Buff(combat.Buff{Key: "misha.thorns", Name: "荆棘", Target: "enemy", DurationMS: 24000, DefenseReduction: c.ratio("thorns", action)})
}

func (c *card) Plan(ctx combat.Context, action combat.Action) (combat.Plan, error) {
	switch action {
	case combat.Light:
		stage := c.stage%4 + 1
		name := fmt.Sprintf("轻语·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: 500, Healing: stage == 3, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio("light", action) / 4})
			c.stage = stage
			if stage == 3 {
				c.pick(ctx, action, 1, 0)
			}
			if stage == 4 {
				c.thorns(ctx, action)
			}
		}}, nil
	case combat.Heavy:
		return combat.Plan{Name: "轻语·重击", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "轻语·重击", Ratio: c.ratio("heavy", action)})
			c.thorns(ctx, action)
		}}, nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("浮茵冷却还剩 %d ms", ms)
		}
		return combat.Plan{Name: "浮茵", DurationMS: 1000, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "浮茵", Ratio: c.ratio("e", action)})
			ctx.AddMarks("wind", 1)
			c.pick(ctx, action, 0, 4)
			ctx.SetCooldown("e", 24000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "森之祈愿", DurationMS: 1000, Healing: true, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Hit(combat.Hit{Name: "森之祈愿", Ratio: c.ratio("q", action)})
			ctx.AddMarks("wood", 1)
			ctx.AddMarks("wind", 1)
			// 两属性可选时依照技能文案顺序优先木。
			if ctx.ConsumeMarks("wood", 1) > 0 {
				ctx.Burst("wood", 1)
			} else if ctx.ConsumeMarks("wind", 1) > 0 {
				ctx.Burst("wind", 1)
			}
			bonus := min(.32, c.ratio("qBonus", action)+.01*math.Floor(ctx.BaseHP()/1000))
			teamBonus(ctx, "misha.prayer", "森之祈愿", bonus)
			ctx.Heal(combat.Heal{Name: "森之祈愿", Action: action, Amount: 5 * ctx.MaxHP() * c.ratio("qHeal", action)})
			c.pick(ctx, action, 3, 3)
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage = 0 }}, nil
		}
		return combat.Plan{Name: "林隙留影", Healing: true, Apply: func(ctx combat.Context) {
			c.stage = 0
			ctx.Log("林隙留影·全队治疗")
			ctx.Heal(combat.Heal{Name: "林隙留影", Action: action, Amount: 4 * ctx.MaxHP() * c.ratio("exit", action)})
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("米砂不支持动作 %q", action)
	}
}
