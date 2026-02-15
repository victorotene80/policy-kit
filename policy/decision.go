package policy

type Decision uint8

const (
	DecisionAllow Decision = iota + 1
	DecisionHold
	DecisionBlock
)

func (d Decision) String() string {
	switch d {
	case DecisionAllow:
		return "ALLOW"
	case DecisionHold:
		return "HOLD"
	case DecisionBlock:
		return "BLOCK"
	default:
		return "UNKNOWN"
	}
}

func Combine(a, b Decision) Decision {
	if a == DecisionBlock || b == DecisionBlock {
		return DecisionBlock
	}
	if a == DecisionHold || b == DecisionHold {
		return DecisionHold
	}
	return DecisionAllow
}
