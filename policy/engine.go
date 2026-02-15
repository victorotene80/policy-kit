package policy

import (
	"context"
	"strings"
	"time"
)

type Engine[C any] struct {
	name  string
	rules []Rule[C]

	now func() time.Time
}

type EngineOption[C any] func(*Engine[C])

func WithNow[C any](now func() time.Time) EngineOption[C] {
	return func(e *Engine[C]) { e.now = now }
}

func NewEngine[C any](name string, rules ...Rule[C]) (*Engine[C], error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "policy"
	}

	e := &Engine[C]{
		name: name,
		now:  func() time.Time { return time.Now().UTC() },
	}

	for _, r := range rules {
		if r == nil {
			return nil, ErrNilRule
		}
		if strings.TrimSpace(r.Name()) == "" {
			return nil, ErrEmptyRuleName
		}
		e.rules = append(e.rules, r)
	}

	return e, nil
}

func MustNewEngine[C any](name string, rules ...Rule[C]) *Engine[C] {
	e, err := NewEngine[C](name, rules...)
	if err != nil {
		panic(err)
	}
	return e
}

func (e *Engine[C]) Name() string { return e.name }

func (e *Engine[C]) Evaluate(ctx context.Context, in C) (Decision, Trace, error) {
	at := e.now().UTC()

	final := DecisionAllow
	trace := Trace{
		PolicyName: e.name,
		At:         at,
		Final:      final,
		Fired:      nil,
	}

	for _, r := range e.rules {
		res, err := r.Evaluate(ctx, in)
		if err != nil {
			return 0, Trace{}, err
		}
		if !res.Valid() {
			return 0, Trace{}, ErrInvalidResult
		}
		if !res.Hit {
			continue
		}

		final = Combine(final, res.Decision)
		trace.Fired = append(trace.Fired, TraceEntry{
			RuleName: r.Name(),
			Decision: res.Decision,
			Reason:   res.Reason,
			Tags:     cloneTags(res.Tags),
		})
	}

	trace.Final = final
	return final, trace, nil
}

func cloneTags(in map[string]string) map[string]string {
	if in == nil {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
