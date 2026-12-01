package ast

// QuerySpecification represents a query specification (SELECT ... FROM ...).
type QuerySpecification struct {
	Fragment
	UniqueRowFilter string          `json:"UniqueRowFilter,omitempty"`
	TopRowFilter    *TopRowFilter   `json:"TopRowFilter,omitempty"`
	SelectElements  []SelectElement `json:"SelectElements,omitempty"`
	FromClause      *FromClause     `json:"FromClause,omitempty"`
	WhereClause     *WhereClause    `json:"WhereClause,omitempty"`
	GroupByClause   *GroupByClause  `json:"GroupByClause,omitempty"`
	HavingClause    *HavingClause   `json:"HavingClause,omitempty"`
	WindowClause    *WindowClause   `json:"WindowClause,omitempty"`
	OrderByClause   *OrderByClause  `json:"OrderByClause,omitempty"`
	OffsetClause    *OffsetClause   `json:"OffsetClause,omitempty"`
	ForClause       ForClause       `json:"ForClause,omitempty"`
}

func (*QuerySpecification) node()            {}
func (*QuerySpecification) queryExpression() {}

// OffsetClause represents OFFSET ... ROWS FETCH NEXT/FIRST ... ROWS ONLY
type OffsetClause struct {
	Fragment
	OffsetExpression ScalarExpression `json:"OffsetExpression,omitempty"`
	FetchExpression  ScalarExpression `json:"FetchExpression,omitempty"`
	// WithApproximate is true for FETCH APPROXIMATE / FETCH APPROX.
	WithApproximate bool `json:"WithApproximate"`
}

func (*OffsetClause) node() {}
