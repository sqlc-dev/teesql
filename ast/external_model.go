package ast

// ExternalModelStatement holds the members shared by CREATE and ALTER
// EXTERNAL MODEL.
type ExternalModelStatement struct {
	Name                   *Identifier
	Location               ScalarExpression
	ApiFormat              ScalarExpression
	ModelType              string // e.g. "EMBEDDINGS"; empty when not specified
	ModelTypeSpecification *ExternalModelTypeSpecification
	ModelName              ScalarExpression
	Credential             *Identifier
	Parameters             ScalarExpression
	LocalRuntimePath       ScalarExpression
}

// CreateExternalModelStatement represents CREATE EXTERNAL MODEL.
type CreateExternalModelStatement struct {
	Fragment
	ExternalModelStatement
	Owner *Identifier
}

func (*CreateExternalModelStatement) node()      {}
func (*CreateExternalModelStatement) statement() {}

// AlterExternalModelStatement represents ALTER EXTERNAL MODEL ... SET (...).
type AlterExternalModelStatement struct {
	Fragment
	ExternalModelStatement
}

func (*AlterExternalModelStatement) node()      {}
func (*AlterExternalModelStatement) statement() {}

// ExternalModelTypeSpecification represents the MODEL_TYPE option.
type ExternalModelTypeSpecification struct {
	Fragment
	OptionKind string
}

func (*ExternalModelTypeSpecification) node() {}
