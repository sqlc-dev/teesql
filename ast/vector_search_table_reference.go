package ast

// VectorSearchTableReference represents the VECTOR_SEARCH table-valued function.
type VectorSearchTableReference struct {
	Fragment
	Table        TableReference             `json:"Table,omitempty"`
	Column       *ColumnReferenceExpression `json:"Column,omitempty"`
	SimilarTo    ScalarExpression           `json:"SimilarTo,omitempty"`
	Metric       *StringLiteral             `json:"Metric,omitempty"`
	TopN         ScalarExpression           `json:"TopN,omitempty"`
	ForceAnnOnly bool                       `json:"ForceAnnOnly"`
	Alias        *Identifier                `json:"Alias,omitempty"`
}

func (*VectorSearchTableReference) node()           {}
func (*VectorSearchTableReference) tableReference() {}
