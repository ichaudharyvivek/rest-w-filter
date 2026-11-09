package filter

import (
	"fmt"
	"strings"
)

// String returns the node and all nodes below it as an indented tree, one
// node per line. fmt uses it to print an Expr.
func (n And) String() string  { return format(n) }
func (n Or) String() string   { return format(n) }
func (n Not) String() string  { return format(n) }
func (n Cond) String() string { return format(n) }

// format renders Expr e as a tree.
func format(e Expr) string {
	var b strings.Builder
	write(&b, e, 0)
	return strings.TrimSuffix(b.String(), "\n") // Removes the extra '\n' at the end of the tree.
}

// write appends Expr e to builder b at the given depth, followed by its children one level deeper.
func write(b *strings.Builder, e Expr, depth int) {
	b.WriteString(strings.Repeat("    ", depth))
	b.WriteString(node(e))
	b.WriteString("\n")
	for _, k := range children(e) {
		write(b, k, depth+1)
	}
}

// children returns the direct children of Expr e.
func children(e Expr) []Expr {
	switch n := e.(type) {
	case And:
		return n.Exprs
	case Or:
		return n.Exprs
	case Not:
		return []Expr{n.Expr}
	}
	return nil
}

// node returns the one-line description of Expr e.
func node(e Expr) string {
	switch n := e.(type) {
	case And:
		return "And"
	case Or:
		return "Or"
	case Not:
		return "Not"
	case Cond:
		if n.Value == nil {
			return fmt.Sprintf("Cond: %s  %s", n.Field, n.Op)
		}
		return fmt.Sprintf("Cond: %s  %s  %s", n.Field, n.Op, n.Value)
	default:
		return fmt.Sprintf("<%T>", e)
	}
}
