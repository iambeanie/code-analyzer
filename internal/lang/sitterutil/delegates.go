package sitterutil

import (
	sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/cameron/code-evaluator/internal/model"
)

// Delegates reports whether a callable only hands its work to another: its
// body is at most one statement (m counts them, lambdas included), and that
// statement, or the expression body, is one call of kind call, returned,
// awaited or bare. The callee is a name or a member, not the result of
// another call: a chain such as items.filter(f).map(g) is a computation of
// its own, not a delegation. Arguments may be anything one statement holds.
//
// Two delegations with the same shape differ only in names, so there is
// nothing to merge: duplication leaves them out (see model.Symbol.Delegates).
func Delegates(body *sitter.Node, m *model.Metrics, call string) bool {
	if body == nil || m.Statements > 1 {
		return false
	}
	n := body
	for n.Kind() != call {
		kids := Named(n)
		if len(kids) != 1 {
			return false
		}
		n = kids[0]
	}
	parts := Named(n)
	if len(parts) == 0 {
		return false
	}
	chained := false
	Walk(parts[0], func(c *sitter.Node) bool {
		chained = chained || c.Kind() == call
		return !chained
	})
	return !chained
}
