package policy

import "context"

type Rule[C any] interface {
	Name() string
	Evaluate(ctx context.Context, in C) (RuleResult, error)
}

type RuleResult struct {
	Hit      bool
	Decision Decision
	Reason   string
	Tags     map[string]string
}

func (r RuleResult) Valid() bool {
	if !r.Hit {
		return true
	}
	return r.Decision == DecisionAllow || r.Decision == DecisionHold || r.Decision == DecisionBlock
}
