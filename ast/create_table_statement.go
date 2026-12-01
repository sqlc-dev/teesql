package ast

// CreateTableStatement represents a CREATE TABLE statement
type CreateTableStatement struct {
	Fragment
	SchemaObjectName             *SchemaObjectName
	AsEdge                       bool
	AsFileTable                  bool
	AsNode                       bool
	Definition                   *TableDefinition
	OnFileGroupOrPartitionScheme *FileGroupOrPartitionScheme
	TextImageOn                  *IdentifierOrValueExpression
	FileStreamOn                 *IdentifierOrValueExpression
	Options                      []TableOption
	FederationScheme             *FederationScheme
	SelectStatement              *SelectStatement  // For CTAS: CREATE TABLE ... AS SELECT
	CtasColumns                  []*Identifier     // For CTAS with column names: CREATE TABLE (col1, col2) WITH ... AS SELECT
	CloneSource                  *SchemaObjectName // Fabric DW: AS CLONE OF source
	ClonePointInTime             ScalarExpression  // Fabric DW: AS CLONE OF source AT 'time'
}

// FederationScheme represents a FEDERATED ON clause
type FederationScheme struct {
	Fragment
	DistributionName *Identifier
	ColumnName       *Identifier
}

func (*FederationScheme) node() {}

// TableDataCompressionOption represents a DATA_COMPRESSION option
type TableDataCompressionOption struct {
	Fragment
	DataCompressionOption *DataCompressionOption
	OptionKind            string
}

func (t *TableDataCompressionOption) node()        {}
func (t *TableDataCompressionOption) tableOption() {}

func (s *CreateTableStatement) node()      {}
func (s *CreateTableStatement) statement() {}

// TableDefinition represents a table definition
type TableDefinition struct {
	Fragment
	ColumnDefinitions []*ColumnDefinition
	TableConstraints  []TableConstraint
	Indexes           []*IndexDefinition
	SystemTimePeriod  *SystemTimePeriodDefinition
}

func (t *TableDefinition) node() {}

// SystemTimePeriodDefinition represents PERIOD FOR SYSTEM_TIME clause
type SystemTimePeriodDefinition struct {
	Fragment
	StartTimeColumn *Identifier
	EndTimeColumn   *Identifier
}

func (s *SystemTimePeriodDefinition) node() {}

// ColumnDefinition represents a column definition in CREATE TABLE
type ColumnDefinition struct {
	Fragment
	ColumnIdentifier         *Identifier
	DataType                 DataTypeReference
	ComputedColumnExpression ScalarExpression
	Collation                *Identifier
	DefaultConstraint        *DefaultConstraintDefinition
	IdentityOptions          *IdentityOptions
	Constraints              []ConstraintDefinition
	Index                    *IndexDefinition
	GeneratedAlways          string // RowStart, RowEnd, etc.
	IsPersisted              bool
	IsRowGuidCol             bool
	IsHidden                 bool
	IsMasked                 bool
	MaskingFunction          ScalarExpression
	Encryption               *ColumnEncryptionDefinition
	Nullable                 *NullableConstraintDefinition
	StorageOptions           *ColumnStorageOptions
}

func (c *ColumnDefinition) node() {}

// ColumnStorageOptions represents storage options for a column (SPARSE, FILESTREAM)
type ColumnStorageOptions struct {
	Fragment
	IsFileStream bool   // true if FILESTREAM specified
	SparseOption string // "None", "Sparse", "ColumnSetForAllSparseColumns"
}

func (c *ColumnStorageOptions) node() {}

// DataTypeReference is an interface for data type references
type DataTypeReference interface {
	Node
	dataTypeReference()
}

// DefaultConstraintDefinition represents a DEFAULT constraint
type DefaultConstraintDefinition struct {
	Fragment
	ConstraintIdentifier *Identifier
	Expression           ScalarExpression
	Column               *Identifier // For table-level DEFAULT constraint (DEFAULT ... FOR column)
	WithValues           bool
}

func (d *DefaultConstraintDefinition) node()                 {}
func (d *DefaultConstraintDefinition) constraintDefinition() {}
func (d *DefaultConstraintDefinition) tableConstraint()      {}

// IdentityOptions represents IDENTITY options
type IdentityOptions struct {
	Fragment
	IdentitySeed      ScalarExpression
	IdentityIncrement ScalarExpression
	NotForReplication bool
}

func (i *IdentityOptions) node() {}

// ConstraintDefinition is an interface for constraint definitions
type ConstraintDefinition interface {
	Node
	constraintDefinition()
}

// NullableConstraintDefinition represents a NULL or NOT NULL constraint
type NullableConstraintDefinition struct {
	Fragment
	Nullable bool
}

func (n *NullableConstraintDefinition) node()                 {}
func (n *NullableConstraintDefinition) constraintDefinition() {}

// TableConstraint is an interface for table-level constraints
type TableConstraint interface {
	Node
	tableConstraint()
}

// IndexDefinition represents an index definition within CREATE TABLE
type IndexDefinition struct {
	Fragment
	Name                         *Identifier
	Columns                      []*ColumnWithSortOrder
	Unique                       bool
	IndexType                    *IndexType
	IndexOptions                 []IndexOption
	IncludeColumns               []*ColumnReferenceExpression
	FilterPredicate              BooleanExpression
	OnFileGroupOrPartitionScheme *FileGroupOrPartitionScheme
	FileStreamOn                 *IdentifierOrValueExpression
}

func (i *IndexDefinition) node() {}

// ColumnWithSortOrder represents a column with optional sort order
type ColumnWithSortOrder struct {
	Fragment
	Column    *ColumnReferenceExpression
	SortOrder SortOrder
}

func (c *ColumnWithSortOrder) node() {}

// SortOrder represents sort order (ASC/DESC)
type SortOrder int

const (
	SortOrderNotSpecified SortOrder = iota
	SortOrderAscending
	SortOrderDescending
)

// CheckConstraintDefinition represents a CHECK constraint
type CheckConstraintDefinition struct {
	Fragment
	ConstraintIdentifier *Identifier
	CheckCondition       BooleanExpression
	NotForReplication    bool
}

func (c *CheckConstraintDefinition) node()                 {}
func (c *CheckConstraintDefinition) tableConstraint()      {}
func (c *CheckConstraintDefinition) constraintDefinition() {}

// UniqueConstraintDefinition represents a UNIQUE or PRIMARY KEY constraint
type UniqueConstraintDefinition struct {
	Fragment
	ConstraintIdentifier         *Identifier
	Clustered                    bool
	IsPrimaryKey                 bool
	IsEnforced                   *bool // nil = not specified (default enforced), true = ENFORCED, false = NOT ENFORCED
	Columns                      []*ColumnWithSortOrder
	IndexType                    *IndexType
	IndexOptions                 []IndexOption
	OnFileGroupOrPartitionScheme *FileGroupOrPartitionScheme
}

func (u *UniqueConstraintDefinition) node()                 {}
func (u *UniqueConstraintDefinition) tableConstraint()      {}
func (u *UniqueConstraintDefinition) constraintDefinition() {}

// ForeignKeyConstraintDefinition represents a FOREIGN KEY constraint
type ForeignKeyConstraintDefinition struct {
	Fragment
	ConstraintIdentifier *Identifier
	Columns              []*Identifier
	ReferenceTableName   *SchemaObjectName
	ReferencedColumns    []*Identifier
	DeleteAction         string
	UpdateAction         string
	NotForReplication    bool
	IsEnforced           *bool // nil = not specified (default enforced), true = ENFORCED, false = NOT ENFORCED
}

func (f *ForeignKeyConstraintDefinition) node()                 {}
func (f *ForeignKeyConstraintDefinition) tableConstraint()      {}
func (f *ForeignKeyConstraintDefinition) constraintDefinition() {}
