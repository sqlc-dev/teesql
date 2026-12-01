package ast

// AI built-in function calls (SQL Server 2025 / Fabric DW).

type AIAnalyzeSentimentFunctionCall struct {
	Fragment
	Input         ScalarExpression
	OnErrorClause AIOnErrorClause
}

func (*AIAnalyzeSentimentFunctionCall) node()             {}
func (*AIAnalyzeSentimentFunctionCall) scalarExpression() {}

type AIFixGrammarFunctionCall struct {
	Fragment
	Input         ScalarExpression
	OnErrorClause AIOnErrorClause
}

func (*AIFixGrammarFunctionCall) node()             {}
func (*AIFixGrammarFunctionCall) scalarExpression() {}

type AISummarizeFunctionCall struct {
	Fragment
	Input         ScalarExpression
	OnErrorClause AIOnErrorClause
}

func (*AISummarizeFunctionCall) node()             {}
func (*AISummarizeFunctionCall) scalarExpression() {}

type AIClassifyFunctionCall struct {
	Fragment
	Input         ScalarExpression
	Labels        []ScalarExpression
	OnErrorClause AIOnErrorClause
}

func (*AIClassifyFunctionCall) node()             {}
func (*AIClassifyFunctionCall) scalarExpression() {}

type AIExtractFunctionCall struct {
	Fragment
	Input         ScalarExpression
	Labels        []ScalarExpression
	OnErrorClause AIOnErrorClause
}

func (*AIExtractFunctionCall) node()             {}
func (*AIExtractFunctionCall) scalarExpression() {}

type AITranslateFunctionCall struct {
	Fragment
	Input         ScalarExpression
	Language      ScalarExpression
	OnErrorClause AIOnErrorClause
}

func (*AITranslateFunctionCall) node()             {}
func (*AITranslateFunctionCall) scalarExpression() {}

type AIGenerateResponseFunctionCall struct {
	Fragment
	PromptPart1   ScalarExpression
	PromptPart2   ScalarExpression
	OnErrorClause AIOnErrorClause
}

func (*AIGenerateResponseFunctionCall) node()             {}
func (*AIGenerateResponseFunctionCall) scalarExpression() {}

type AIGenerateEmbeddingsFunctionCall struct {
	Fragment
	Input              ScalarExpression
	ModelName          *SchemaObjectName
	OptionalParameters ScalarExpression
}

func (*AIGenerateEmbeddingsFunctionCall) node()             {}
func (*AIGenerateEmbeddingsFunctionCall) scalarExpression() {}

type InvokeExternalApiFunctionCall struct {
	Fragment
	FunctionSetName *StringLiteral
	FunctionName    *StringLiteral
	Arguments       []ScalarExpression
}

func (*InvokeExternalApiFunctionCall) node()             {}
func (*InvokeExternalApiFunctionCall) scalarExpression() {}

// AIOnErrorClause is the ON ERROR clause of an AI function call.
type AIOnErrorClause interface {
	Node
	aiOnErrorClause()
}

// AIErrorOnErrorClause represents ERROR ON ERROR.
type AIErrorOnErrorClause struct{ Fragment }

// AINullOnErrorClause represents NULL ON ERROR.
type AINullOnErrorClause struct{ Fragment }

// AIDefaultOnErrorClause represents DEFAULT 'value' ON ERROR.
type AIDefaultOnErrorClause struct {
	Fragment
	Value *StringLiteral
}

func (*AIErrorOnErrorClause) node()              {}
func (*AIErrorOnErrorClause) aiOnErrorClause()   {}
func (*AINullOnErrorClause) node()               {}
func (*AINullOnErrorClause) aiOnErrorClause()    {}
func (*AIDefaultOnErrorClause) node()            {}
func (*AIDefaultOnErrorClause) aiOnErrorClause() {}

// AIGenerateFixedChunksTableReference represents
// AI_GENERATE_CHUNKS(SOURCE = ..., CHUNK_TYPE = FIXED, CHUNK_SIZE = ...
// [, OVERLAP = ...] [, ENABLE_CHUNK_SET_ID = ...]).
type AIGenerateFixedChunksTableReference struct {
	Fragment
	Source           ScalarExpression
	ChunkType        *Identifier
	ChunkSize        ScalarExpression
	Overlap          ScalarExpression
	EnableChunkSetId ScalarExpression
	Alias            *Identifier
}

func (*AIGenerateFixedChunksTableReference) node()           {}
func (*AIGenerateFixedChunksTableReference) tableReference() {}
