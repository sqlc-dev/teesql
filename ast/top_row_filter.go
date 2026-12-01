package ast

// TopRowFilter represents a TOP clause in a SELECT statement.
type TopRowFilter struct {
	Fragment
	Expression ScalarExpression `json:"Expression,omitempty"`
	Percent    bool             `json:"Percent"`
	WithTies   bool             `json:"WithTies"`
	// WithApproximate is true for TOP (n) WITH APPROXIMATE / WITH APPROX.
	WithApproximate bool `json:"WithApproximate"`
}

func (*TopRowFilter) node() {}
