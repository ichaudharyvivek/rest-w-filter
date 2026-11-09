package filter

// Expr is any piece of a filter: a group (And, Or, Not) or a single check (Cond).
type Expr interface {
	// This method does nothing. It exists only so that types outside this
	// package can't count as an Expr.
	isExpr()
}

type (
	// And is true when ALL of its children are true.
	And struct {
		Exprs []Expr
	}

	// Or is true when AT LEAST ONE of its children is true.
	Or struct {
		Exprs []Expr
	}

	// Not flips its one child: true becomes false and false becomes true.
	Not struct {
		Expr Expr
	}

	// Cond is a single check. It is a leaf node.
	Cond struct {
		Op    Op
		Field string
		Value Value
	}
)

func (And) isExpr()  {}
func (Or) isExpr()   {}
func (Not) isExpr()  {}
func (Cond) isExpr() {}
