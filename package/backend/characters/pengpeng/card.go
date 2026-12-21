package pengpeng

import (
	"fmt"
	"maple/combat"
)

type card struct {
	tuning, exposed       int
	levels                map[string]int
	stage, flurry, stacks int
	empowered             bool
}

func (c *card) ratio(key string, a combat.Action) float64 {
	return skills[key][max(1, c.levels[string(a)])-1] / 100
}

func (c *card) light() combat.Plan {
	if c.stage == 0 || c.flurry == len(flurryHits) {
		return combat.Plan{Name: "芃式截拳·轻击一二段", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(light12Frames), KiboRepeatFrame: 6, Apply: func(ctx combat.Context) {
			c.stage, c.flurry = 2, 0
			ctx.Hit(combat.Hit{Name: "芃式截拳·轻击1", Ratio: c.ratio("light1", combat.Light)})
			ctx.ApplyResource("light1")
			ctx.Hit(combat.Hit{Name: "芃式截拳·轻击2", Ratio: c.ratio("light2", combat.Light)})
			ctx.ApplyResource("light2")
		}}
	}
	if c.stage == 2 {
		return combat.Plan{Name: "芃式截拳·轻击3", ResourceKey: "light3", DurationMS: combat.FramesMS(light3Frames), Apply: func(ctx combat.Context) {
			c.stage = 3
			ctx.Hit(combat.Hit{Name: "芃式截拳·轻击3", Ratio: c.ratio("light3", combat.Light)})
		}}
	}
	// 第四段的 6 轮原生攻击各占一次轻击输入。至第六轮完整打完，期间随时可接派生重击。
	round := c.flurry + 1
	name, key := fmt.Sprintf("芃式截拳·轻击4·第%d轮", round), fmt.Sprintf("flurry%d", round)
	p := combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(flurryFrames[round-1])}
	if c.tuning >= 4 {
		p.ResourceKey = combat.ManualResource
	}
	if c.tuning >= 1 {
		p.During = &combat.Buff{Key: "pengpeng.poise", Name: "左来右往·韧性", Target: "self", Poise: 1}
	}
	p.Apply = func(ctx combat.Context) {
		c.stage, c.flurry = 4, round
		ratio := c.ratio(key, combat.Light)
		if c.tuning >= 4 {
			if !ctx.HasBuff("pengpeng.exposed.fire") {
				c.exposed = 0
			}
			// 每拳先结伤再减抗，后续拳可吃到本轮新叠的层数。
			hits := flurryHits[round-1]
			for range hits {
				ctx.Hit(combat.Hit{Name: name, Ratio: ratio / float64(hits)})
				ctx.ApplyResource("flurryHit")
				c.exposed = min(8, c.exposed+1)
				for _, element := range []string{"fire", "earth"} {
					ctx.Buff(combat.Buff{Key: "pengpeng.exposed." + element, Name: "进退有度", Target: "enemy", Element: element, DurationMS: 24000, Vulnerability: .02 * float64(c.exposed)})
				}
			}
		} else {
			ctx.Hit(combat.Hit{Name: name, Ratio: ratio})
		}
		if !ctx.HasBuff("pengpeng.flurry") {
			c.stacks = 0
		}
		// 每次进入第四段只触发一次「连珠拳」，连按属于同一次第四段。
		if round == 1 {
			if c.tuning >= 1 {
				c.stacks = min(6, c.stacks+2)
			} else {
				c.stacks = min(3, c.stacks+1)
			}
			ctx.Buff(combat.Buff{Key: "pengpeng.flurry", Name: "连珠拳！", Target: "team", DurationMS: 24000, HeavyDamage: .06 * float64(c.stacks)})
		}
	}
	return p
}

func elementalBuff(ctx combat.Context, key, name string, bonus float64) {
	for _, element := range []string{"fire", "earth"} {
		ctx.Buff(combat.Buff{Key: "pengpeng." + key + "." + element, Name: name, Target: "team", Element: element, Damage: bonus, DurationMS: 24000})
	}
}

func (c *card) Plan(ctx combat.Context, a combat.Action) (combat.Plan, error) {
	switch a {
	case combat.Light:
		return c.light(), nil
	case combat.Heavy:
		follow := c.stage == 4
		key, name, frames := "heavy", "芃式截拳·重击", heavyFrames
		var poise *combat.Buff
		if follow {
			key, name, frames = "heavyFollow", "芃式截拳·派生重击", heavyFollowFrames
			poise = &combat.Buff{Key: "pengpeng.heavyPoise", Name: name, Target: "self", Poise: 1}
		}
		return combat.Plan{Name: name, ResourceKey: key, DurationMS: combat.FramesMS(frames), During: poise, Apply: func(ctx combat.Context) {
			c.stage, c.flurry = 0, 0
			ctx.Hit(combat.Hit{Name: name, Ratio: c.ratio(key, a)})
			if follow {
				c.empowered = true
				// 101007225 的 shareType=2、enhanceable=false，全队各得固定值。
				ctx.RestoreFixedTeamEnergy("", 2)
			}
			combat.SetRemainingSkillCooldown(ctx, max(0, ctx.Cooldown("e")-1000))
		}}, nil
	case combat.E:
		if ms := ctx.Cooldown("e"); ms > 0 {
			return combat.Plan{}, fmt.Errorf("蛟龙戏珠冷却还剩 %d ms", ms)
		}
		frames, responseFrame := eFrames, 28
		if c.empowered {
			frames, responseFrame = empoweredEFrames, 0
		}
		return combat.Plan{Name: "蛟龙戏珠", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(frames), KiboResponseFrame: responseFrame, Apply: func(ctx combat.Context) {
			c.stage, c.flurry = 0, 0
			ratio := c.ratio("e", a)
			if c.tuning >= 1 {
				ratio *= 1.08
			}
			ctx.Hit(combat.Hit{Name: "蛟龙戏珠", Ratio: ratio})
			// 17199179080250001 首击后授印。强化轨 17276938125150000 在第 7、31 帧各授一枚。
			for i := 1; i <= 9; i++ {
				ctx.ApplyResource("eHit")
				if i == 1 || c.empowered && i == 7 {
					ctx.AddMarks("earth", 1)
				}
			}
			if c.empowered {
				elementalBuff(ctx, "dragon", "蛟龙戏珠·强化", .10)
				if c.tuning >= 2 {
					elementalBuff(ctx, "softness", "刚中带柔", .08)
				}
				c.empowered = false
			}
			ctx.SetCooldown("e", 20000)
		}}, nil
	case combat.Q:
		return combat.Plan{Name: "猛虎扑食", ResourceKey: combat.ManualResource, DurationMS: combat.FramesMS(qFrames), TimeStop: qTimeStop, Apply: func(ctx combat.Context) {
			c.stage, c.flurry = 0, 0
			ctx.Hit(combat.Hit{Name: "猛虎扑食", Ratio: c.ratio("q", a)})
			// 17199179081180001 的第 157、171、240 帧在伤害后注入 650。
			for i := 1; i <= 9; i++ {
				ctx.ApplyResource("qHit")
				if i == 1 || i == 2 || i == 7 {
					ctx.AddMarks("earth", 1)
				}
			}
			if c.tuning >= 6 {
				ctx.AddMarks("earth", 1)
				ctx.Buff(combat.Buff{Key: "pengpeng.balance", Name: "亦阴宜阳", Target: "self", Attack: .15, DurationMS: 24000})
			}
			elementalBuff(ctx, "tiger", "猛虎扑食", .20)
		}}, nil
	case combat.Exit:
		if ctx.Cooldown("exit") > 0 {
			return combat.Plan{Apply: func(combat.Context) { c.stage, c.flurry = 0, 0 }}, nil
		}
		return combat.Plan{Name: "来打我啊！", ResourceKey: combat.ManualResource, Apply: func(ctx combat.Context) {
			c.stage, c.flurry = 0, 0
			ctx.Hit(combat.Hit{Name: "来打我啊！", Ratio: c.ratio("exit", a)})
			ctx.ApplyResource("exitHit")
			ctx.AddMarks("earth", 1)
			for range 3 {
				ctx.ApplyResource("exitHit")
			}
			ctx.SetCooldown("exit", 24000)
		}}, nil
	case combat.Entry, combat.Kibo:
		return combat.Plan{}, nil
	default:
		return combat.Plan{}, fmt.Errorf("芃芃不支持动作 %q", a)
	}
}
