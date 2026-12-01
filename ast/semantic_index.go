package ast

// CreateSemanticIndexStatement represents CREATE SEMANTIC INDEX.
type CreateSemanticIndexStatement struct {
	Fragment
	Name                         *Identifier
	OnName                       *SchemaObjectName
	Columns                      []*SemanticIndexColumn
	ExternalModelName            *Identifier
	ExternalModelParameters      ScalarExpression
	VectorIndexOptions           []IndexOption
	FulltextStoplistOption       *StopListFullTextIndexOption
	IndexOptions                 []IndexOption
	OnFileGroupOrPartitionScheme *FileGroupOrPartitionScheme
}

func (*CreateSemanticIndexStatement) node()      {}
func (*CreateSemanticIndexStatement) statement() {}

// SemanticIndexColumn is one column of a semantic index.
type SemanticIndexColumn struct {
	Fragment
	ColumnName     *Identifier
	SearchType     string // NotSpecified, Vector, Fulltext, Hybrid
	TypeColumnName *Identifier
	Language       *IdentifierOrValueExpression
	ChunkOptions   []*SemanticIndexChunkOption
}

func (*SemanticIndexColumn) node() {}

// SemanticIndexChunkOption is one CHUNK_USING option.
type SemanticIndexChunkOption struct {
	Fragment
	OptionKind string // Type, Size, Overlap
	Value      *IdentifierOrValueExpression
}

func (*SemanticIndexChunkOption) node() {}
