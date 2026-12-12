package public

import "maple/combat"

const (
	MarkEnergy              = 1
	DragonBloodPercent      = 4.7
	HunterAttackPercent     = 15
	FurSkillDamagePercent   = 80
	GrowthTickMS            = 1000
	GrowthPerTickPercent    = 0.6
	GrowthCapPercent        = 24
	FurWeaknessPercent      = 6
	FurReductionPercent     = 20
	FirstFangPercent        = 40
	FirstFangDurationMS     = 16_000
	FlowerOverlimitPercent  = 13
	FlowerCritDamagePercent = -10
	EnergyBodyPercent       = 12
	EagleEyeCritPercent     = 5.5
	EagleEyeBreakPercent    = 13
	HornPercent             = 14
	WarmthPercent           = 14
)

// BuffPair separates the partner's modifier from the kibo's own panel.
func BuffPair(ctx combat.Context, b combat.Buff) {
	b.Target = "self"
	b.PartnerOnly = true
	ctx.Buff(b)
	b.Key += ".kibo"
	b.PartnerOnly = false
	b.KiboOnly = true
	ctx.Buff(b)
}

// The kibo always benefits. Only the partner must have the required element.
func BuffElementPair(ctx combat.Context, element string, b combat.Buff) {
	if ctx.HasElement(element) {
		BuffPair(ctx, b)
		return
	}
	b.Target = "self"
	b.KiboOnly = true
	ctx.Buff(b)
}

func Pattern(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "markGain" && sig.Count > 0 {
		ctx.RestoreKiboEnergy(float64(sig.Count)*MarkEnergy, 0)
	}
}

func DragonBlood(ctx combat.Context, key string) {
	const bonus = DragonBloodPercent / 100.0
	ctx.Buff(combat.Buff{Key: key, Name: "龙族血脉", Target: "self", KiboOnly: true, Attack: bonus, Defense: bonus, HPBonus: bonus})
}

func VeteranHunter(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: "kibo.hunter", Name: "资深猎手", Target: "self", KiboOnly: true, Requires: combat.BrokenTarget, Attack: HunterAttackPercent / 100.0})
}

func WarmFur(ctx combat.Context, key string) {
	ctx.Buff(combat.Buff{Key: key, Name: "温暖绒毛", Target: "self", KiboOnly: true, Action: combat.Kibo, Damage: FurSkillDamagePercent / 100.0})
}

func EnergyBody(ctx combat.Context) {
	BuffPair(ctx, combat.Buff{Key: "kibo.energyBody", Name: "能量体", EnergyRecharge: EnergyBodyPercent / 100.0})
}

func EagleEye(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: "kibo.eagleEye", Name: "鹰眼", Target: "self", KiboOnly: true,
		CritRate: EagleEyeCritPercent / 100.0, BreakEfficiency: EagleEyeBreakPercent / 100.0})
}

func ElementalHorn(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: "kibo.horn", Name: "元素之角", Target: "self", KiboOnly: true,
		ElementalDamage: HornPercent / 100.0})
}

func FirstFang(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: "kibo.firstFang", Name: "先制之牙", Target: "self", KiboOnly: true,
		DefensePenetration: FirstFangPercent / 100.0, DurationMS: FirstFangDurationMS})
}

func FlowerSpirit(ctx combat.Context, prefix string) {
	BuffPair(ctx, combat.Buff{Key: prefix + ".flower", Name: "花灵", Overlimit: FlowerOverlimitPercent / 100.0})
	ctx.Buff(combat.Buff{Key: prefix + ".critDamage", Name: "花灵", Target: "self", KiboOnly: true,
		CritDamage: FlowerCritDamagePercent / 100.0})
}

func Warmth(ctx combat.Context) {
	ctx.Buff(combat.Buff{Key: "kibo.warmth", Name: "暖绒绒", Target: "team", HealingReceived: WarmthPercent / 100.0})
}

// ThickFur applies only to damage received by the kibo, never its partner.
func ThickFur(ctx combat.Context) {
	for _, element := range []string{"fire", "thunder", "wind", "wood", "water", "ice", "earth", "light", "dark"} {
		reduction := FurReductionPercent / 100.0
		if element == "fire" || element == "thunder" {
			reduction = -FurWeaknessPercent / 100.0
		}
		ctx.Buff(combat.Buff{Key: "kibo.fur." + element, Name: "厚实毛发", Target: "self", KiboOnly: true, Element: element, Reduction: reduction})
	}
}
