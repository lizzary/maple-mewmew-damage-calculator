package timeline

import (
	"fmt"

	"maple/characters/dummy"
	"maple/characters/progression"
	"maple/combat"
)

// All current default hero slot 208 tracks inject useOneBreak at frame 40.
const jointStrikeHitFrame = 40

func (a *actor) hasJointStrike() bool {
	return a.build.Kibo != nil && a.kibo.JointStrike.Name != "" &&
		a.def.JointStrike.AttackFrames >= jointStrikeHitFrame
}

func (a *actor) jointStrikeReady() bool {
	return a.hasJointStrike() && a.result.Target.InJointStrikeRange() && a.Cooldown(string(combat.JointStrike)) == 0
}

func (a *actor) performJointStrike() error {
	if !a.hasJointStrike() {
		return fmt.Errorf("星结合击需要主控携带支持合击的奇波")
	}
	if !a.result.Target.InJointStrikeRange() {
		return fmt.Errorf("星结合击要求目标使用有限韧性，剩余韧性须大于 0 且不超过 %g%%", dummy.JointStrikeThreshold/100.0)
	}
	if ms := a.Cooldown(string(combat.JointStrike)); ms > 0 {
		return fmt.Errorf("星结合击冷却中，还需 %d 毫秒", ms)
	}

	skill, hit := a.kibo.JointStrike, a.def.JointStrike
	partner, err := a.kiboCard.Plan(a, combat.JointStrike)
	if err != nil {
		return err
	}
	// The hero can act before the pet animation finishes. Keep the entire
	// cut-in when it outlasts the attack bridge (e.g. 迅狼).
	duration := skill.PreparationMS + max(combat.FramesMS(hit.AttackFrames), partner.DurationMS)
	for _, stop := range skill.TimeStop {
		duration = max(duration, stop[1])
	}
	if err := a.beginCast(duration, skill.TimeStop); err != nil {
		return fmt.Errorf("星结合击: %w", err)
	}
	start := a.now
	launch := start + skill.PreparationMS
	// 角色允许输入后，奇波的合击动作仍可能挡住轻击或 E 发来的响应通知。
	a.interruptOrdinary(max(start+duration, launch+combat.FramesMS(a.kibo.JointStrikeFrames)), launch)
	a.advance(launch)
	a.SetCooldown(string(combat.JointStrike), skill.CooldownMS)
	name := "星结合击·" + skill.Name
	a.event(string(combat.JointStrike), name, 0)
	a.broadcast(combat.Signal{Kind: string(combat.JointStrike), Slot: a.slot, Action: combat.JointStrike, Name: name, Build: a.build})

	// On a shared impact frame, the hero clears the remaining gauge first.
	heroMS := combat.FramesMS(jointStrikeHitFrame)
	petHit := func() {
		a.advance(launch + partner.DurationMS)
		a.resolvingAction = combat.JointStrike
		partner.Apply(a)
		a.resolvingAction = ""
	}
	if partner.DurationMS < heroMS {
		petHit()
	}
	a.advance(launch + heroMS)
	level := a.def.Ascensions[a.build.Ascension].SkillLevels["e"]
	a.resolvingAction = combat.JointStrike
	a.autoResource = combat.Resource{EnergyGain: hit.EnergyGain, KiboEnergyGain: hit.KiboEnergyGain}
	a.Hit(combat.Hit{Name: "星结合击", Element: hit.Element, NoElementTag: hit.NoElementTag,
		Ratio: progression.Ratio(hit.BasePercent, level), BreakRemaining: true})
	a.resolvingAction = ""

	if partner.DurationMS >= heroMS {
		petHit()
	}
	a.advance(start + duration)
	a.cast(combat.JointStrike, combat.JointStrike, name, start)
	return nil
}
