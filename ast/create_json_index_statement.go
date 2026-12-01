package ast

// CreateJsonIndexStatement represents CREATE JSON INDEX name ON table (column)
// [FOR ('path', ...)] [WITH (options)].
type CreateJsonIndexStatement struct {
	Fragment
	Name         *Identifier       `json:"Name,omitempty"`
	OnName       *SchemaObjectName `json:"OnName,omitempty"`
	JsonColumn   *Identifier       `json:"JsonColumn,omitempty"`
	ForJsonPaths []*StringLiteral  `json:"ForJsonPaths,omitempty"`
	IndexOptions []IndexOption     `json:"IndexOptions,omitempty"`
}

func (*CreateJsonIndexStatement) node()      {}
func (*CreateJsonIndexStatement) statement() {}
