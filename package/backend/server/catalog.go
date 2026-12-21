package server

import (
	"slices"

	"maple/characters/dummy"
	"maple/combat"
	item "maple/items/public"
	"maple/timeline"
)

// catalogBody is the GET /api/catalog response: the registry plus the tables a
// client needs to describe it.
type catalogBody struct {
	combat.Registry
	KiboPotentialTiers []combat.KiboPotentialTier   `json:"kiboPotentialTiers"`
	Missing            int                          `json:"missing"`
	Target             []dummy.Level                `json:"target"`
	Qualities          []item.Quality               `json:"qualities"`
	Affixes            map[string][][2]float64      `json:"affixes"`
	Actions            map[string]map[string]string `json:"actions"`
	KiboLoadout        map[string]kiboFactorBonuses `json:"kiboLoadout"`
}

func newCatalogBody(registry combat.Registry) catalogBody {
	return catalogBody{registry, combat.KiboPotentialTiers, combat.Missing, dummy.Levels(), item.Qualities(), item.AffixCurves(), actionNames(registry), kiboLoadouts(registry)}
}

// kiboFactorBonuses is what each factor a kibo can carry adds to the kibo's base
// panel (timeline.KiboLoadout, read by KiboBaseStats), by factor ID: fractions of
// the base attack, health and defence (attackBonus, hpBonus, defenseBonus), flat
// attack, defence and overlimit (attackFlat, defenseFlat, overlimit) and rates.
// Factors that add nothing are left out, as are kibo none of whose factors do.
type kiboFactorBonuses struct {
	Initial map[string]map[string]float64 `json:"initial,omitempty"`
	Flash   map[string]map[string]float64 `json:"flash,omitempty"`
}

// kiboLoadouts equips every kibo once with each of its factors. The bonuses stay
// with the kibo, so any character can carry it.
func kiboLoadouts(registry combat.Registry) map[string]kiboFactorBonuses {
	carriers := make([]string, 0, len(registry.Characters))
	for id := range registry.Characters {
		carriers = append(carriers, id)
	}
	if len(carriers) == 0 {
		return map[string]kiboFactorBonuses{}
	}
	slices.Sort(carriers)
	carrier := registry.Characters[carriers[0]]
	level := 0
	for lv := range carrier.Levels {
		level = max(level, lv)
	}
	out := map[string]kiboFactorBonuses{}
	for id, kibo := range registry.Kibo {
		kiboLevel := slices.Max(append([]int{1}, kibo.LevelTiers...))
		measure := func(initial, flash, source string) map[string]float64 {
			build := combat.Build{ID: carrier.ID, Level: level, Kibo: &combat.GearBuild{ID: id, Level: kiboLevel, Initial: initial, Flash: flash}}
			sums, err := timeline.KiboLoadout(registry, build)
			if err != nil {
				return nil
			}
			return loadoutFields(sums[source])
		}
		var bonuses kiboFactorBonuses
		for _, factor := range kibo.InitialCandidates {
			if fields := measure(factor, "", "initial."+factor); len(fields) > 0 {
				if bonuses.Initial == nil {
					bonuses.Initial = map[string]map[string]float64{}
				}
				bonuses.Initial[factor] = fields
			}
		}
		for _, factor := range kibo.FlashCandidates {
			if fields := measure("", factor, "flash."+factor); len(fields) > 0 {
				if bonuses.Flash == nil {
					bonuses.Flash = map[string]map[string]float64{}
				}
				bonuses.Flash[factor] = fields
			}
		}
		if bonuses.Initial != nil || bonuses.Flash != nil {
			out[id] = bonuses
		}
	}
	return out
}

// loadoutFields names the non-zero parts of a loadout sum as combat.Stats does in JSON.
func loadoutFields(s combat.Stats) map[string]float64 {
	fields := map[string]float64{
		"attackBonus": s.AttackBonus, "attackFlat": s.AttackFlat, "hpBonus": s.HPBonus,
		"defenseBonus": s.DefenseBonus, "defenseFlat": s.DefenseFlat, "overlimit": s.Overlimit,
		"critRate": s.CritRate, "critDamage": s.CritDamage, "overlimitCritRate": s.OverlimitCritRate,
		"energyRecharge": s.EnergyRecharge, "attackEnergyRecharge": s.AttackEnergyRecharge, "autoEnergyRecharge": s.AutoEnergyRecharge,
	}
	for key, value := range fields {
		if value == 0 {
			delete(fields, key)
		}
	}
	return fields
}

// actionNames asks the engine what each character performs first for every
// input: light, heavy, e and q from a fresh start, then its exit and entry
// skills when switching after one light attack. Missing keys mean no such skill.
func actionNames(registry combat.Registry) map[string]map[string]string {
	all := map[string]map[string]string{}
	for id := range registry.Characters {
		partner := "maple"
		if id == partner {
			partner = "lily"
		}
		names := map[string]string{}
		probe := func(team []combat.Build, actions []timeline.Input) []timeline.Option {
			r, err := timeline.Probe(registry, timeline.ProbeRequest{Request: timeline.Request{Team: team, Actions: actions}})
			if err != nil {
				return nil
			}
			return r.Options
		}
		for _, o := range probe([]combat.Build{{ID: id}}, nil) {
			if o.OK && len(o.Casts) > 0 && o.Action != combat.Kibo {
				names[string(o.Action)] = o.Casts[0].Name
			}
		}
		opener := []timeline.Input{{Action: combat.Light}}
		for _, tc := range []struct {
			team []combat.Build
			slot int
			key  combat.Action
		}{
			{[]combat.Build{{ID: id}, {ID: partner}}, 1, combat.Exit},
			{[]combat.Build{{ID: partner}, {ID: id}}, 2, combat.Entry},
		} {
			for _, o := range probe(tc.team, opener) {
				for _, c := range o.Casts {
					if o.Action == combat.Switch && c.Slot == tc.slot && c.Input == tc.key {
						names[string(tc.key)] = c.Name
					}
				}
			}
		}
		all[id] = names
	}
	return all
}
