package filter

// Op is a filter operator.
type Op string

const (
	OpEq          Op = "eq"
	OpNe          Op = "ne"
	OpGt          Op = "gt"
	OpGte         Op = "gte"
	OpLt          Op = "lt"
	OpLte         Op = "lte"
	OpIn          Op = "in"
	OpNotIn       Op = "nin"
	OpEmpty       Op = "empty"
	OpNotEmpty    Op = "nempty"
	OpContains    Op = "contains"
	OpNotContains Op = "ncontains"
)

// IsValid reports whether an operator is a known operator.
func (o Op) IsValid() bool {
	switch o {
	case OpEq, OpNe, OpGt, OpGte, OpLt, OpLte, OpContains, OpNotContains,
		OpIn, OpNotIn, OpEmpty, OpNotEmpty:
		return true
	}
	return false
}

// ParseOp converts an operator to its valid type.
func ParseOp(s string) (Op, bool) {
	o := Op(s)
	return o, o.IsValid()
}

// IsUnary reports whether the operator takes no value.
func (o Op) IsUnary() bool {
	return o == OpEmpty || o == OpNotEmpty
}

// IsList reports whether the operator takes a list of values.
func (o Op) IsList() bool {
	return o == OpIn || o == OpNotIn
}
