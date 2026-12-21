package timeline

import (
	"math/rand"
	"slices"

	"maple/combat"
)

// 普通技能没有玩家输入。只为收招回能及相关的共用冷却推进槽位，
// 不生成额外伤害、施放增益或拖长时间轴。
type ordinaryCycle struct {
	listener                          combat.Attachment
	random                            *rand.Rand
	ready                             []int
	groupUntil                        map[int]int
	running                           *combat.KiboSkillTiming
	end, blockedUntil, gcdUntil, wake int
}

func (a *actor) TrackKiboSkillEnds(listener combat.Attachment) {
	if len(a.kibo.OrdinarySkills) == 0 {
		return
	}
	a.enableOrdinaryCycle()
	a.ordinary.listener = listener
	// 其他搭档即使没有回能附件也会占用同一个公共组。队伍没有
	// 依赖该组的回能时，无需为无关奇波创建普通技能计时器。
	public := func(skill combat.KiboSkillTiming) bool { return skill.PublicMS > 0 }
	if slices.ContainsFunc(a.kibo.OrdinarySkills, public) {
		for _, member := range a.actors {
			if slices.ContainsFunc(member.kibo.OrdinarySkills, public) {
				member.enableOrdinaryCycle()
			}
		}
	}
}

func (a *actor) enableOrdinaryCycle() {
	if a.ordinary != nil || len(a.kibo.OrdinarySkills) == 0 {
		return
	}
	a.ordinary = &ordinaryCycle{
		random: combat.NewRand("ordinary."+a.kibo.ID, a.slot),
		ready:  make([]int, len(a.kibo.OrdinarySkills)), groupUntil: map[int]int{},
	}
	for i, skill := range a.kibo.OrdinarySkills {
		// 初始冷却取 coolDownDefault，不乘 115。
		a.ordinary.ready[i] = skill.InitialCooldownMS
	}
}

func (a *actor) ordinaryReadyAt(slot int) int {
	o, skill := a.ordinary, &a.kibo.OrdinarySkills[slot]
	ready := max(o.blockedUntil, o.ready[slot], o.groupUntil[skill.SelfGroup])
	if skill.PublicMS > 0 {
		ready = max(ready, a.ordinaryPublicUntil)
	}
	return ready
}

// 自主型在木桩始终处于射程内时，按 castPriority 选最高档。
// 同档权重均为 1，按槽位独立的确定性随机序列选择。
func (a *actor) startOrdinaryAI() {
	o := a.ordinary
	if o == nil || o.running != nil || o.wake > a.now || !a.Active() || a.kiboHP <= 0 || a.kibo.OrdinarySkills[0].Response != "" {
		return
	}
	best, ties, next := -1, 0, 0
	for i, skill := range a.kibo.OrdinarySkills {
		at := max(o.gcdUntil, a.ordinaryReadyAt(i))
		if at > a.now {
			if next == 0 || at < next {
				next = at
			}
			continue
		}
		if best < 0 || skill.Priority > a.kibo.OrdinarySkills[best].Priority {
			best, ties = i, 1
		} else if skill.Priority == a.kibo.OrdinarySkills[best].Priority {
			ties++
			if o.random.Intn(ties) == 0 {
				best = i
			}
		}
	}
	if best >= 0 {
		a.startOrdinary(best)
		return
	}
	a.scheduleOrdinaryAI(next)
}

// 同刻的技能结束和冷却刷新都要先于自主决策。
func (a *actor) scheduleOrdinaryAI(at int) {
	o := a.ordinary
	o.wake = at
	a.schedule(combat.BattleClock, at-a.now, ordinaryDecision, func() {
		if o.wake == at {
			a.startOrdinaryAI()
		}
	})
}

// 响应型只在角色的 BoardCast 通知帧起手。标签 80 可打断标签 10。
func (a *actor) respondToAction(input combat.Action, plan combat.Plan) {
	if plan.Action != "" {
		input = plan.Action
	}
	if plan.KiboResponseFrame < 0 || (input != combat.Light && input != combat.E) {
		return
	}
	for i, skill := range a.kibo.OrdinarySkills {
		if skill.Response != input {
			continue
		}
		respond := func(combat.Context) {
			if !a.Active() || a.kiboHP <= 0 || a.ordinaryReadyAt(i) > a.now {
				return
			}
			if active := a.ordinary.running; active != nil {
				if active.Response != combat.Light || input != combat.E {
					return
				}
				a.endOrdinary()
			}
			a.startOrdinary(i)
		}
		a.AfterOn(combat.GlobalClock, combat.FramesMS(plan.KiboResponseFrame), respond)
		if plan.KiboRepeatFrame > 0 {
			a.AfterOn(combat.GlobalClock, combat.FramesMS(plan.KiboRepeatFrame), respond)
		}
	}
}

func (a *actor) startOrdinary(slot int) {
	o, skill := a.ordinary, &a.kibo.OrdinarySkills[slot]
	o.running = skill
	o.ready[slot] = a.now + a.kiboCooldownMS(skill.CooldownMS)
	if skill.SelfGroup > 0 {
		o.groupUntil[skill.SelfGroup] = a.now + skill.SelfMS
		if skill.SelfGroup == a.kibo.SignatureGroup && skill.SelfMS > a.Cooldown("kibo") {
			// 同组只延长特技的实际等待窗口，组间隔不重复乘属性 115。
			a.cooldowns["kibo"] = Cooldown{FromMS: a.now, UntilMS: a.now + skill.SelfMS}
		}
	}
	if skill.PublicMS > 0 {
		a.ordinaryPublicUntil = a.now + skill.PublicMS
	}
	o.gcdUntil = a.now + skill.GCDMS
	end := a.now + combat.FramesMS(skill.Frames)
	o.end = end
	a.AfterOn(combat.GlobalClock, end-a.now, func(combat.Context) {
		if o.running == skill && o.end == end {
			a.endOrdinary()
			if skill.Response == "" {
				a.scheduleOrdinaryAI(a.now)
			}
		}
	})
}

func (a *actor) endOrdinary() {
	o := a.ordinary
	if o.running != nil {
		o.running = nil
		if o.listener != nil {
			o.listener.OnEvent(a, combat.Signal{Kind: combat.KiboSkill, Slot: a.slot, Kibo: true})
		}
	}
}

// 指令先通过能量、冷却和时停校验，才会打断普通技能并触发其结束事件。
func (a *actor) interruptOrdinary(end, launch int) {
	if o := a.ordinary; o != nil {
		o.blockedUntil = max(o.blockedUntil, end)
		// 公测槽 205（特技前置）与 601（合击）均设置 6 秒自主出招间隔。
		o.gcdUntil = launch + 6000
		o.wake = 0
		a.endOrdinary()
	}
}
