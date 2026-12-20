package server

import (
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
}

func newCatalogBody(registry combat.Registry) catalogBody {
	return catalogBody{registry, combat.KiboPotentialTiers, combat.Missing, dummy.Levels(), item.Qualities(), item.AffixCurves(), actionNames(registry)}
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
