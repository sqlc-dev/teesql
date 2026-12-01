package ast

// CreateVectorIndexStatement represents CREATE VECTOR INDEX name ON table (column)
// [WITH (options)] [ON filegroup].
type CreateVectorIndexStatement struct {
	Fragment
	Name                         *Identifier                 `json:"Name,omitempty"`
	OnName                       *SchemaObjectName           `json:"OnName,omitempty"`
	VectorColumn                 *Identifier                 `json:"VectorColumn,omitempty"`
	IndexOptions                 []IndexOption               `json:"IndexOptions,omitempty"`
	OnFileGroupOrPartitionScheme *FileGroupOrPartitionScheme `json:"OnFileGroupOrPartitionScheme,omitempty"`
}

func (*CreateVectorIndexStatement) node()      {}
func (*CreateVectorIndexStatement) statement() {}

// VectorMetricIndexOption represents METRIC = 'cosine' | 'dot' | 'euclidean'.
type VectorMetricIndexOption struct {
	Fragment
	MetricType string
	OptionKind string
}

func (*VectorMetricIndexOption) node()        {}
func (*VectorMetricIndexOption) indexOption() {}

// VectorTypeIndexOption represents TYPE = 'DiskANN'.
type VectorTypeIndexOption struct {
	Fragment
	VectorType string
	OptionKind string
}

func (*VectorTypeIndexOption) node()        {}
func (*VectorTypeIndexOption) indexOption() {}
