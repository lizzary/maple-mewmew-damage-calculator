package pepe

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning                                    int
	skillLevels                               map[string]int
	lightStage, heavyStage, penetrationStacks int
}

func (c *card) ratio(table string, action combat.Action) float64 {
	return skills[table][max(1, c.skillLevels[string(action)])-1] / 100
}

// 公测原始配置在门槛满足时替换地属性命中倍率，如首段强化重击从 135% 变为 162%。
func earthFactor(ctx combat.Context, bonus float64, pendingEarth int) float64 {
	if ctx.Marks("earth")+pendingEarth >= 2 || ctx.Marks("light") >= 2 {
		return 1 + bonus
	}
	return 1
}

func (c *card) gatherQi(ctx combat.Context) {
	b := combat.Buff{Key: "pepe.qi", Name: "阴阳聚气", Target: "self", DurationMS: 15000}
	if c.tuning >= 4 {
		b.Defense, b.CritDamage = .30, .50
	}
	ctx.Buff(b)
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		stage := c.lightStage%4 + 1
		key := fmt.Sprintf("light%d", stage)
		name := fmt.Sprintf("佩式拳掌·轻击%d", stage)
		return combat.Plan{Name: name, DurationMS: combat.FramesMS(lightFrames[stage-1]), ResourceKey: key, Apply: func(ctx combat.Context) {
			c.lightStage = stage
			c.heavyStage = 0
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
		}}, nil
	case combat.Heavy:
		if !ctx.HasBuff("pepe.qi") {
			return combat.Plan{Name: "佩式拳掌·重击", DurationMS: combat.FramesMS(heavyFrames), Apply: func(ctx combat.Context) {
				c.lightStage, c.heavyStage = 0, 0
				ctx.Hit(combat.Hit{Name: "佩式拳掌·重击", Ratio: c.ratio("heavy", a)})
			}}, nil
		}
		// 一次重击输入结算四段连招中的一段，保留轻击连段。每段内的接触合并至动作末尾。
		stage := c.heavyStage%4 + 1
		name := fmt.Sprintf("佩式拳掌·强化重击%d", stage)
		key := fmt.Sprintf("empowered%d", stage)
		return combat.Plan{Name: name, DurationMS: combat.FramesMS(empoweredFrames[stage-1]), ResourceKey: combat.ManualResource, Apply: func(ctx combat.Context) {
			c.heavyStage = stage
			factor := 1.0
			if c.tuning >= 6 {
				factor = 1.35
			}
			ctx.Hit(combat.Hit{Name: name + "·地", Ratio: c.ratio(fmt.Sprintf("heavyEarth%d", stage), a) * earthFactor(ctx, .2, 0) * factor})
			ctx.ApplyResource(key)
			ctx.Hit(combat.Hit{Name: name + "·光", Element: "light", Ratio: c.ratio(fmt.Sprintf("heavyLight%d", stage), a) * factor})
			ctx.ApplyResource(key + "Light")
			if !ctx.HasBuff("pepe.penetration") {
				c.penetrationStacks = 0
			}
			c.penetrationStacks = min(3, c.penetrationStacks+1)
			ctx.Buff(combat.Buff{Key: "pepe.penetration", Name: "侠气纵横", Target: "self", DurationMS: 15000, DefensePenetration: .08 * float64(c.penetrationStacks)})
		}}, nil
	case combat.E, combat.Q:
		var stop combat.TimeStop
		responseFrame := 11
		name, key := "聚阴纳阳", "e"
		frames := eFrames
		if a == combat.Q {
			name, key = "佩佩元气弹", "q"
			frames = qFrames
			stop = qTimeStop
			responseFrame = combat.Missing
		} else if ctx.Cooldown("e") > 0 {
			return combat.Plan{}, fmt.Errorf("聚阴纳阳冷却还剩 %d ms", ctx.Cooldown("e"))
		}
		return combat.Plan{Name: name, DurationMS: combat.FramesMS(frames), TimeStop: stop, ResourceKey: combat.ManualResource, KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.lightStage, c.heavyStage = 0, 0
			ratio := c.ratio(key, a)
			if a == combat.Q {
				// 第 208 帧先给地印，第 214 帧 101008189 才检查双印。
				// 地伤合并结算，提前计入这枚印记只用于选择 084 或 190。
				ratio *= earthFactor(ctx, .30, 1)
			}
			ctx.Hit(combat.Hit{Name: name + "·地", Ratio: ratio})
			ctx.ApplyResource(key)
			// 17544716375480000 第 11 帧地伤后授印。17568965171470000 的弹体
			// 先发射，按全中先结七击，208 帧光伤后授印，214/220/226 帧接续地光地。
			if a == combat.E {
				ctx.AddMarks("earth", 1)
				ctx.ApplyResource("eTail")
			}
			ctx.Hit(combat.Hit{Name: name + "·光", Ratio: c.ratio(key+"Light", a), Element: "light"})
			ctx.ApplyResource(key + "Light")
			if a == combat.Q {
				ctx.AddMarks("earth", 1)
				ctx.ApplyResource("qTail")
				ctx.ApplyResource("qLight")
			}
			c.gatherQi(ctx)
			if a == combat.E {
				if c.tuning >= 1 {
					ctx.Buff(combat.Buff{Key: "pepe.bamboo.attack", Name: "抱竹吐纳·攻击", Target: "self", Attack: .20, DurationMS: 10000})
					ctx.Buff(combat.Buff{Key: "pepe.bamboo.defense", Name: "抱竹吐纳·减防", Target: "enemy", DefenseReduction: .20, DurationMS: 10000})
				}
				ctx.SetCooldown("e", 12000)
			}
		}}, nil
	case combat.Entry:
		if ctx.Cooldown("entry") > 0 {
			return combat.Plan{}, nil
		}
		return combat.Plan{Name: "侠佩掌", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(entryFrames), TimeStop: entryTimeStop, Apply: func(ctx combat.Context) {
			ctx.Hit(combat.Hit{Name: "侠佩掌", Ratio: c.ratio("entry", a)})
			ctx.ApplyResource("entry")
			ctx.AddMarks("earth", 1)
			ctx.ApplyResource("entryTail")
			if c.tuning >= 2 {
				c.gatherQi(ctx)
				ctx.Buff(combat.Buff{Key: "pepe.pine", Name: "松心调气", Target: "self", CritRate: .20, DurationMS: 10000})
			}
			ctx.SetCooldown("entry", 24000)
		}}, nil
	case combat.Exit:
		return combat.Plan{Apply: func(combat.Context) { c.lightStage, c.heavyStage = 0, 0 }}, nil
	case combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("佩佩不支持动作 %q", a)
	}
}
