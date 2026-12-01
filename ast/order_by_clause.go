package ast

// OrderByClause represents an ORDER BY clause.
type OrderByClause struct {
	Fragment
	OrderByElements []*ExpressionWithSortOrder `json:"OrderByElements,omitempty"`
	// All is true for the ORDER BY ALL shorthand; AllSortOrder is its
	// ASC/DESC direction ("" means NotSpecified).
	All          bool   `json:"All"`
	AllSortOrder string `json:"AllSortOrder,omitempty"`
}

func (*OrderByClause) node() {}
