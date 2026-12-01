package ast

// RegexpLikePredicate represents REGEXP_LIKE(text, pattern [, flags]).
type RegexpLikePredicate struct {
	Fragment
	Text    ScalarExpression
	Pattern ScalarExpression
	Flags   ScalarExpression
}

func (*RegexpLikePredicate) node()              {}
func (*RegexpLikePredicate) expression()        {}
func (*RegexpLikePredicate) booleanExpression() {}
