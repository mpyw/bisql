package bisql_test

import "github.com/mpyw/bisql/expr"

// identEvaluator is a minimal expr.Evaluator that resolves an expression as a
// bare scope key.
//
//declscope:shared // bisql_test.go and example_test.go use it
type identEvaluator struct{}

func (identEvaluator) Eval(expression string, scope expr.Scope) (any, error) {
	return scope[expression], nil
}
