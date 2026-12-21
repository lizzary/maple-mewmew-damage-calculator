package timeline

import (
	"errors"

	"maple/combat"
)

// ProbeRequest asks which inputs could be inserted at Cursor, a position in
// Actions that defaults to the end of the sequence.
type ProbeRequest struct {
	Request
	Cursor *int `json:"cursor,omitempty"`
}

// ProbeResult checks a sequence while it is being edited. Steps and Casts cover
// the inputs before the first failure, which Error describes.
type ProbeResult struct {
	Timing
	Steps   []Step       `json:"steps"`
	Casts   []Cast       `json:"casts"`
	Error   *ProbeError  `json:"error,omitempty"`
	Cursor  *CursorState `json:"cursor,omitempty"` // nil when an input before the cursor fails
	Options []Option     `json:"options"`
}

type ProbeError struct {
	Step   int    `json:"step"` // zero-based input index
	Reason string `json:"reason"`
}

type CursorState struct {
	JointStrikeReady bool           `json:"jointStrikeReady"`
	Index            int            `json:"index"`
	TimeMS           int            `json:"timeMs"`
	DungeonTimeMS    int            `json:"dungeonTimeMs"`
	Active           int            `json:"active"`
	Started          bool           `json:"started"`
	Marks            map[string]int `json:"marks"`
	Team             []CursorMember `json:"team"`
}

type CursorMember struct {
	KiboEnergy    float64             `json:"kiboEnergy"`
	KiboMaxEnergy float64             `json:"kiboMaxEnergy,omitempty"`
	Energy        float64             `json:"energy"`
	Cooldowns     map[string]Cooldown `json:"cooldowns"`
}

// Option is one candidate input at the cursor and what it would perform.
type Option struct {
	Action combat.Action `json:"action"`
	Slot   int           `json:"slot,omitempty"`
	OK     bool          `json:"ok"`
	Reason string        `json:"reason,omitempty"`
	Span
	Casts []Cast `json:"casts"`
}

// Probe replays the sequence, then tries every input at the cursor on a fresh
// copy of the prefix. Team or target errors are returned as errors.
func Probe(registry combat.Registry, req ProbeRequest) (ProbeResult, error) {
	cursor := len(req.Actions)
	if req.Cursor != nil {
		cursor = min(max(*req.Cursor, 0), len(req.Actions))
	}
	out := ProbeResult{Options: []Option{}}
	whole, err := replay(registry, req.Request, false)
	if err != nil {
		var step *StepError
		if !errors.As(err, &step) {
			return ProbeResult{}, err
		}
		out.Error = &ProbeError{Step: step.Index, Reason: step.Err.Error()}
		// A rejected entry may follow a successful exit. Keep the exit and
		// its stops out of the accepted prefix, even at a shared endpoint.
		if step.Action == combat.Switch {
			accepted := req.Request
			accepted.Actions = accepted.Actions[:step.Index]
			whole, err = replay(registry, accepted, false)
			if err != nil {
				return ProbeResult{}, err
			}
		}
	}
	whole.projectCasts()
	out.Timing, out.Steps, out.Casts = whole.timing(), whole.result.Steps, whole.result.Casts
	if out.Error != nil && out.Error.Step < cursor {
		return out, nil
	}
	prefix := req.Request
	prefix.Actions = req.Actions[:cursor:cursor]
	at, err := replay(registry, prefix, false)
	if err != nil {
		return ProbeResult{}, err
	}
	state := &CursorState{Index: cursor, TimeMS: at.now, DungeonTimeMS: at.TimeMS(combat.DungeonClock),
		Active: at.active + 1, Started: at.started, Marks: map[string]int{}}
	for element, n := range at.marks {
		if n > 0 {
			state.Marks[element] = n
		}
	}
	lead := at.actors[at.active]
	for _, a := range at.actors {
		state.Team = append(state.Team, CursorMember{Energy: a.energy, KiboEnergy: a.kiboEnergy,
			KiboMaxEnergy: a.kiboMaxEnergy, Cooldowns: a.cooldownWindows()})
	}
	out.Cursor = state
	candidates := []Input{{Action: combat.Light}, {Action: combat.Heavy}, {Action: combat.E}, {Action: combat.Q}, {Action: combat.Kibo}}
	if lead.hasJointStrike() && at.result.Target.InJointStrikeRange() {
		candidates = append(candidates, Input{Action: combat.JointStrike})
	}
	for slot := 1; slot <= len(req.Team); slot++ {
		if slot != state.Active {
			candidates = append(candidates, Input{Action: combat.Switch, Slot: slot})
		}
	}
	for _, input := range candidates {
		if len(req.Actions) >= MaxActions {
			// Inserting anywhere would exceed the cap, not only at the end.
			out.Options = append(out.Options, Option{Action: input.Action, Slot: input.Slot, Reason: errTooManyActions.Error(), Casts: []Cast{}})
			continue
		}
		option := tryInput(registry, prefix, input)
		if input.Action == combat.JointStrike {
			state.JointStrikeReady = option.OK
		}
		out.Options = append(out.Options, option)
	}
	return out, nil
}

func tryInput(registry combat.Registry, prefix Request, input Input) Option {
	option := Option{Action: input.Action, Slot: input.Slot, Casts: []Cast{}}
	req := prefix
	req.Actions = append(prefix.Actions, input)
	s, err := replay(registry, req, false)
	if err != nil {
		var step *StepError
		if errors.As(err, &step) {
			err = step.Err
		}
		option.Reason = err.Error()
		return option
	}
	last := s.result.Steps[len(s.result.Steps)-1]
	option.OK, option.Span = true, last.Span
	for _, c := range s.result.Casts {
		if c.Step == len(req.Actions)-1 {
			option.Casts = append(option.Casts, c)
		}
	}
	return option
}
