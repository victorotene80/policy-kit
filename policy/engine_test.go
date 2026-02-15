package policy

import (
	"context"
	"testing"
	"time"
)

type ruleFunc[C any] struct {
	name string
	fn   func(context.Context, C) (RuleResult, error)
}

func (r ruleFunc[C]) Name() string { return r.name }
func (r ruleFunc[C]) Evaluate(ctx context.Context, in C) (RuleResult, error) {
	return r.fn(ctx, in)
}

func TestEngine_DecisionDominance(t *testing.T) {
	r1 := ruleFunc[int]{name: "allow_rule", fn: func(ctx context.Context, in int) (RuleResult, error) {
		return RuleResult{Hit: true, Decision: DecisionAllow, Reason: "ok"}, nil
	}}
	r2 := ruleFunc[int]{name: "hold_rule", fn: func(ctx context.Context, in int) (RuleResult, error) {
		return RuleResult{Hit: true, Decision: DecisionHold, Reason: "needs review"}, nil
	}}
	r3 := ruleFunc[int]{name: "block_rule", fn: func(ctx context.Context, in int) (RuleResult, error) {
		return RuleResult{Hit: true, Decision: DecisionBlock, Reason: "risk"}, nil
	}}

	e := MustNewEngine[int]("risk", r1, r2, r3)
	e.now = func() time.Time { return time.Unix(10, 0).UTC() }

	dec, tr, err := e.Evaluate(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if dec != DecisionBlock {
		t.Fatalf("expected BLOCK, got %v", dec)
	}
	if tr.Final != DecisionBlock {
		t.Fatalf("trace final mismatch")
	}
	if len(tr.Fired) != 3 {
		t.Fatalf("expected 3 fired entries, got %d", len(tr.Fired))
	}
	if tr.Fired[0].RuleName != "allow_rule" || tr.Fired[2].RuleName != "block_rule" {
		t.Fatalf("expected order preserved")
	}
}

func TestEngine_SkipsNonHitRules(t *testing.T) {
	r := ruleFunc[string]{name: "noop", fn: func(ctx context.Context, in string) (RuleResult, error) {
		return RuleResult{Hit: false}, nil
	}}

	e := MustNewEngine[string]("x", r)
	dec, tr, err := e.Evaluate(context.Background(), "hi")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if dec != DecisionAllow {
		t.Fatalf("expected ALLOW, got %v", dec)
	}
	if len(tr.Fired) != 0 {
		t.Fatalf("expected no fired rules")
	}
}
