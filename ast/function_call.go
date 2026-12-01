package ast

// CallTarget represents a call target for a function call.
type CallTarget interface {
	callTarget()
}

// MultiPartIdentifierCallTarget represents a multi-part identifier call target.
type MultiPartIdentifierCallTarget struct {
	Fragment
	MultiPartIdentifier *MultiPartIdentifier
}

func (*MultiPartIdentifierCallTarget) callTarget() {}

// ExpressionCallTarget represents an expression call target.
type ExpressionCallTarget struct {
	Fragment
	Expression ScalarExpression
}

func (*ExpressionCallTarget) callTarget() {}

// UserDefinedTypeCallTarget represents a user-defined type call target.
type UserDefinedTypeCallTarget struct {
	Fragment
	SchemaObjectName *SchemaObjectName
}

func (*UserDefinedTypeCallTarget) callTarget() {}

// OverClause represents an OVER clause for window functions.
type OverClause struct {
	Fragment
	WindowName        *Identifier        `json:"WindowName,omitempty"`
	Partitions        []ScalarExpression `json:"Partitions,omitempty"`
	OrderByClause     *OrderByClause     `json:"OrderByClause,omitempty"`
	WindowFrameClause *WindowFrameClause `json:"WindowFrameClause,omitempty"`
}

// WindowFrameClause represents ROWS/RANGE frame specification in OVER clause
type WindowFrameClause struct {
	Fragment
	WindowFrameType string           // "Rows", "Range"
	Top             *WindowDelimiter // Top boundary
	Bottom          *WindowDelimiter // Bottom boundary (for BETWEEN)
}

func (w *WindowFrameClause) node() {}

// WindowDelimiter represents window frame boundary
type WindowDelimiter struct {
	Fragment
	WindowDelimiterType string           // "CurrentRow", "UnboundedPreceding", "UnboundedFollowing", "ValuePreceding", "ValueFollowing"
	OffsetValue         ScalarExpression // For ValuePreceding/ValueFollowing
}

func (w *WindowDelimiter) node() {}

// WithinGroupClause represents a WITHIN GROUP clause for ordered set aggregate functions.
type WithinGroupClause struct {
	Fragment
	OrderByClause *OrderByClause `json:"OrderByClause,omitempty"`
	HasGraphPath  bool           `json:"HasGraphPath,omitempty"`
}

func (*WithinGroupClause) node() {}

// JsonKeyValue represents a key-value pair in JSON_OBJECT function
type JsonKeyValue struct {
	Fragment
	JsonKeyName ScalarExpression `json:"JsonKeyName,omitempty"`
	JsonValue   ScalarExpression `json:"JsonValue,omitempty"`
}

func (*JsonKeyValue) node() {}

// FunctionCall represents a function call.
type FunctionCall struct {
	Fragment
	CallTarget         CallTarget          `json:"CallTarget,omitempty"`
	FunctionName       *Identifier         `json:"FunctionName,omitempty"`
	Parameters         []ScalarExpression  `json:"Parameters,omitempty"`
	UniqueRowFilter    string              `json:"UniqueRowFilter,omitempty"`
	WithinGroupClause  *WithinGroupClause  `json:"WithinGroupClause,omitempty"`
	OverClause         *OverClause         `json:"OverClause,omitempty"`
	IgnoreRespectNulls []*Identifier       `json:"IgnoreRespectNulls,omitempty"`
	WithArrayWrapper   bool                `json:"WithArrayWrapper,omitempty"`
	TrimOptions        *Identifier         `json:"TrimOptions,omitempty"` // For TRIM(LEADING/TRAILING/BOTH chars FROM string)
	Collation          *Identifier         `json:"Collation,omitempty"`
	JsonParameters     []*JsonKeyValue     `json:"JsonParameters,omitempty"`     // For JSON_OBJECT function key:value pairs
	AbsentOrNullOnNull []*Identifier       `json:"AbsentOrNullOnNull,omitempty"` // For JSON_OBJECT/JSON_ARRAY NULL ON NULL or ABSENT ON NULL
	ReturnType         []DataTypeReference `json:"ReturnType,omitempty"`         // For JSON_* RETURNING data_type
	JsonOrderByClause  *OrderByClause      `json:"JsonOrderByClause,omitempty"`  // For JSON_ARRAYAGG(... ORDER BY ...)
}

func (*FunctionCall) node()             {}
func (*FunctionCall) scalarExpression() {}

// CastCall represents a CAST expression: CAST(expression AS data_type)
type CastCall struct {
	Fragment
	DataType  DataTypeReference `json:"DataType,omitempty"`
	Parameter ScalarExpression  `json:"Parameter,omitempty"`
	Collation *Identifier       `json:"Collation,omitempty"`
}

func (*CastCall) node()             {}
func (*CastCall) scalarExpression() {}

// ConvertCall represents a CONVERT expression: CONVERT(data_type, expression [, style])
type ConvertCall struct {
	Fragment
	DataType  DataTypeReference `json:"DataType,omitempty"`
	Parameter ScalarExpression  `json:"Parameter,omitempty"`
	Style     ScalarExpression  `json:"Style,omitempty"`
	Collation *Identifier       `json:"Collation,omitempty"`
}

func (*ConvertCall) node()             {}
func (*ConvertCall) scalarExpression() {}

// TryCastCall represents a TRY_CAST expression
type TryCastCall struct {
	Fragment
	DataType  DataTypeReference `json:"DataType,omitempty"`
	Parameter ScalarExpression  `json:"Parameter,omitempty"`
	Collation *Identifier       `json:"Collation,omitempty"`
}

func (*TryCastCall) node()             {}
func (*TryCastCall) scalarExpression() {}

// TryConvertCall represents a TRY_CONVERT expression
type TryConvertCall struct {
	Fragment
	DataType  DataTypeReference `json:"DataType,omitempty"`
	Parameter ScalarExpression  `json:"Parameter,omitempty"`
	Style     ScalarExpression  `json:"Style,omitempty"`
	Collation *Identifier       `json:"Collation,omitempty"`
}

func (*TryConvertCall) node()             {}
func (*TryConvertCall) scalarExpression() {}

// IdentityFunctionCall represents an IDENTITY function call: IDENTITY(data_type [, seed, increment])
type IdentityFunctionCall struct {
	Fragment
	DataType  DataTypeReference `json:"DataType,omitempty"`
	Seed      ScalarExpression  `json:"Seed,omitempty"`
	Increment ScalarExpression  `json:"Increment,omitempty"`
}

func (*IdentityFunctionCall) node()             {}
func (*IdentityFunctionCall) scalarExpression() {}
