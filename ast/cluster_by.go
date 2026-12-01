package ast

// ClusterByTableOption represents WITH (CLUSTER BY (col, ...)) on a Fabric DW table.
type ClusterByTableOption struct {
	Fragment
	Columns    []*ColumnReferenceExpression
	OptionKind string // "LockEscalation" (matches ScriptDom output)
}

func (*ClusterByTableOption) node()        {}
func (*ClusterByTableOption) tableOption() {}

// AlterTableAddClusterByStatement represents ALTER TABLE t WITH (CLUSTER BY (...)).
type AlterTableAddClusterByStatement struct {
	Fragment
	SchemaObjectName *SchemaObjectName
	ClusterByOption  *ClusterByTableOption
}

func (*AlterTableAddClusterByStatement) node()      {}
func (*AlterTableAddClusterByStatement) statement() {}
