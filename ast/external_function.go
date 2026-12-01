package ast

// ExternalFunctionStatement holds the members shared by the
// CREATE / ALTER / CREATE OR ALTER FUNCTION ... AS EXTERNAL FUNCTION forms.
type ExternalFunctionStatement struct {
	Name         *SchemaObjectName
	Parameters   []*ProcedureParameter
	ReturnType   DataTypeReference
	ExternalName *SchemaObjectName
}

// CreateExternalFunctionStatement is CREATE FUNCTION ... AS EXTERNAL FUNCTION.
type CreateExternalFunctionStatement struct {
	Fragment
	ExternalFunctionStatement
}

func (*CreateExternalFunctionStatement) node()      {}
func (*CreateExternalFunctionStatement) statement() {}

// AlterExternalFunctionStatement is ALTER FUNCTION ... AS EXTERNAL FUNCTION.
type AlterExternalFunctionStatement struct {
	Fragment
	ExternalFunctionStatement
}

func (*AlterExternalFunctionStatement) node()      {}
func (*AlterExternalFunctionStatement) statement() {}

// CreateOrAlterExternalFunctionStatement is CREATE OR ALTER FUNCTION ... AS EXTERNAL FUNCTION.
type CreateOrAlterExternalFunctionStatement struct {
	Fragment
	ExternalFunctionStatement
}

func (*CreateOrAlterExternalFunctionStatement) node()      {}
func (*CreateOrAlterExternalFunctionStatement) statement() {}
