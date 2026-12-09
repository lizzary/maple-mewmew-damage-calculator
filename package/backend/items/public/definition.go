// Package public defines shared equipment progression and combat effects.
package public

import (
	"fmt"
	"maple/combat"
)

// QualityFactor scales the legendary main and elemental attributes.
// The game's quality table adds 60–100% to the raw value.
func QualityFactor(quality string) float64 {
	switch quality {
	case "", "传奇":
		return 1
	case "史诗":
		return .95
	case "精良":
		return .90
	case "进阶":
		return .85
	case "新手":
		return .80
	default:
		return 0
	}
}

// Each piece contributes its panel and affix levels during loadout assembly.
// The timeline attaches a single set effect per wearer and active set.
type piece struct{ elementBuff combat.Buff }

func (p piece) OnEvent(ctx combat.Context, sig combat.Signal) {
	if sig.Kind == "equip" && p.elementBuff.ElementalDamage != 0 {
		ctx.Buff(p.elementBuff)
	}
}

func Definition(gear combat.Gear) combat.Gear {
	if gear.Rarity == "" {
		gear.Rarity = "金色"
	}
	if gear.MaxStars == 0 {
		gear.MaxStars = 6
	}
	level := reinforcementLevel(gear)
	gear.New = func(b combat.GearBuild) (combat.Attachment, error) {
		if b.Level != 0 && b.Level != level {
			return nil, fmt.Errorf("%s 仅支持强化 +%d", gear.Name, level)
		}
		if b.Stars < 0 || b.Stars > gear.MaxStars {
			return nil, fmt.Errorf("%s 装备星级应为 0 至 %d", gear.Name, gear.MaxStars)
		}
		if QualityFactor(b.Quality) == 0 {
			return nil, fmt.Errorf("%s 未知装备品质 %q", gear.Name, b.Quality)
		}
		if b.Tuning != 0 || b.SourceLevel != 0 || b.SkillLevel != 0 {
			return nil, fmt.Errorf("%s 仅支持定弦 0、强化、品质和星级配置", gear.Name)
		}
		return piece{combat.Buff{Key: "item." + gear.ID, Name: gear.Name, Target: "self", Element: gear.ItemElement, ElementalDamage: gear.ItemElementBonus * QualityFactor(b.Quality)}}, nil
	}
	return gear
}
