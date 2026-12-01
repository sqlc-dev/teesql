package ast

// VectorDataTypeReference represents the VECTOR(dimension [, base_type]) data type.
type VectorDataTypeReference struct {
	Fragment
	Dimension *IntegerLiteral   `json:"Dimension,omitempty"`
	BaseType  *Identifier       `json:"BaseType,omitempty"`
	Name      *SchemaObjectName `json:"Name,omitempty"`
}

func (*VectorDataTypeReference) node()              {}
func (*VectorDataTypeReference) dataTypeReference() {}
