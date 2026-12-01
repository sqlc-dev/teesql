package parser

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/teesql/ast"
)

// parseAIFunctionCall parses the AI built-in functions (AI_ANALYZE_SENTIMENT,
// AI_CLASSIFY, AI_EXTRACT, AI_FIX_GRAMMAR, AI_GENERATE_EMBEDDINGS,
// AI_GENERATE_RESPONSE, AI_SUMMARIZE, AI_TRANSLATE) and INVOKE_EXTERNAL_API.
// The current token is the opening parenthesis.
func (p *Parser) parseAIFunctionCall(name *ast.Identifier) (ast.ScalarExpression, error) {
	upper := strings.ToUpper(name.Value)
	p.nextToken() // consume (

	var args []ast.ScalarExpression
	var onError ast.AIOnErrorClause
	var model *ast.SchemaObjectName
	var params ast.ScalarExpression

	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		expr, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		args = append(args, expr)

		if upper == "AI_GENERATE_EMBEDDINGS" && p.curTok.Type == TokenUse {
			p.nextToken() // consume USE
			if strings.ToUpper(p.curTok.Literal) != "MODEL" {
				return nil, fmt.Errorf("expected MODEL after USE, got %s", p.curTok.Literal)
			}
			p.nextToken() // consume MODEL
			// ScriptDom records the model name as a single unquoted
			// identifier holding the raw token text (brackets included),
			// with no position information.
			id := &ast.Identifier{Value: p.curTok.Literal, QuoteType: "NotQuoted"}
			p.nextToken() // consume model name
			model = &ast.SchemaObjectName{BaseIdentifier: id, Count: 1, Identifiers: []*ast.Identifier{id}}
			if strings.ToUpper(p.curTok.Literal) == "PARAMETERS" {
				p.nextToken() // consume PARAMETERS
				params, err = p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
			}
		}

		if c, err := p.parseAIOnErrorClause(); err != nil {
			return nil, err
		} else if c != nil {
			onError = c
		}

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken() // consume ,
	}
	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) in %s, got %s", upper, p.curTok.Literal)
	}
	p.nextToken() // consume )

	arg := func(i int) ast.ScalarExpression {
		if i < len(args) {
			return args[i]
		}
		return nil
	}
	var result ast.ScalarExpression
	switch upper {
	case "AI_ANALYZE_SENTIMENT":
		result = &ast.AIAnalyzeSentimentFunctionCall{Input: arg(0), OnErrorClause: onError}
	case "AI_FIX_GRAMMAR":
		result = &ast.AIFixGrammarFunctionCall{Input: arg(0), OnErrorClause: onError}
	case "AI_SUMMARIZE":
		result = &ast.AISummarizeFunctionCall{Input: arg(0), OnErrorClause: onError}
	case "AI_CLASSIFY":
		c := &ast.AIClassifyFunctionCall{Input: arg(0), OnErrorClause: onError}
		if len(args) > 1 {
			c.Labels = args[1:]
		}
		result = c
	case "AI_EXTRACT":
		c := &ast.AIExtractFunctionCall{Input: arg(0), OnErrorClause: onError}
		if len(args) > 1 {
			c.Labels = args[1:]
		}
		result = c
	case "AI_TRANSLATE":
		result = &ast.AITranslateFunctionCall{Input: arg(0), Language: arg(1), OnErrorClause: onError}
	case "AI_GENERATE_RESPONSE":
		result = &ast.AIGenerateResponseFunctionCall{PromptPart1: arg(0), PromptPart2: arg(1), OnErrorClause: onError}
	case "AI_GENERATE_EMBEDDINGS":
		result = &ast.AIGenerateEmbeddingsFunctionCall{Input: arg(0), ModelName: model, OptionalParameters: params}
	case "INVOKE_EXTERNAL_API":
		c := &ast.InvokeExternalApiFunctionCall{}
		var ok bool
		if c.FunctionSetName, ok = arg(0).(*ast.StringLiteral); !ok {
			return nil, fmt.Errorf("INVOKE_EXTERNAL_API function set name must be a string literal")
		}
		if c.FunctionName, ok = arg(1).(*ast.StringLiteral); !ok {
			return nil, fmt.Errorf("INVOKE_EXTERNAL_API function name must be a string literal")
		}
		if len(args) > 2 {
			c.Arguments = args[2:]
		}
		result = c
	}
	p.spanFromChild(result.(spannable), name)
	return result, nil
}

// parseAIOnErrorClause parses ERROR ON ERROR, NULL ON ERROR or
// DEFAULT 'value' ON ERROR, returning nil when none is present.
func (p *Parser) parseAIOnErrorClause() (ast.AIOnErrorClause, error) {
	start := p.curTok
	var clause ast.AIOnErrorClause
	switch {
	case strings.ToUpper(p.curTok.Literal) == "ERROR" && p.peekTok.Type == TokenOn:
		p.nextToken() // consume ERROR
		clause = &ast.AIErrorOnErrorClause{}
	case p.curTok.Type == TokenNull && p.peekTok.Type == TokenOn:
		p.nextToken() // consume NULL
		clause = &ast.AINullOnErrorClause{}
	case p.curTok.Type == TokenDefault:
		p.nextToken() // consume DEFAULT
		lit, err := p.parseStringLiteral()
		if err != nil {
			return nil, err
		}
		clause = &ast.AIDefaultOnErrorClause{Value: lit}
	default:
		return nil, nil
	}
	if p.curTok.Type != TokenOn {
		return nil, fmt.Errorf("expected ON in ON ERROR clause, got %s", p.curTok.Literal)
	}
	p.nextToken() // consume ON
	if strings.ToUpper(p.curTok.Literal) != "ERROR" {
		return nil, fmt.Errorf("expected ERROR in ON ERROR clause, got %s", p.curTok.Literal)
	}
	p.nextToken() // consume ERROR
	p.spanFrom(start, clause.(spannable))
	return clause, nil
}

// parseAIGenerateChunksTableReference parses
// AI_GENERATE_CHUNKS(SOURCE = expr, CHUNK_TYPE = FIXED, CHUNK_SIZE = expr
// [, OVERLAP = expr] [, ENABLE_CHUNK_SET_ID = expr]) [[AS] alias].
func (p *Parser) parseAIGenerateChunksTableReference() (*ast.AIGenerateFixedChunksTableReference, error) {
	p.nextToken() // consume AI_GENERATE_CHUNKS
	p.nextToken() // consume (

	ref := &ast.AIGenerateFixedChunksTableReference{}
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		argName := strings.ToUpper(p.curTok.Literal)
		p.nextToken() // consume argument name
		if p.curTok.Type != TokenEquals {
			return nil, fmt.Errorf("expected = after %s in AI_GENERATE_CHUNKS, got %s", argName, p.curTok.Literal)
		}
		p.nextToken() // consume =

		if argName == "CHUNK_TYPE" {
			ref.ChunkType = p.parseIdentifier()
		} else {
			expr, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			switch argName {
			case "SOURCE":
				ref.Source = expr
			case "CHUNK_SIZE":
				ref.ChunkSize = expr
			case "OVERLAP":
				ref.Overlap = expr
			case "ENABLE_CHUNK_SET_ID":
				ref.EnableChunkSetId = expr
			default:
				return nil, fmt.Errorf("unexpected AI_GENERATE_CHUNKS argument %s", argName)
			}
		}

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken() // consume ,
	}
	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) in AI_GENERATE_CHUNKS, got %s", p.curTok.Literal)
	}
	p.nextToken() // consume )

	if p.curTok.Type == TokenAs {
		p.nextToken() // consume AS
		ref.Alias = p.parseIdentifier()
	} else if p.curTok.Type == TokenIdent && !isTableReferenceFollowKeyword(p.curTok.Literal) {
		ref.Alias = p.parseIdentifier()
	}
	return ref, nil
}

// parseExternalModelStatement parses CREATE EXTERNAL MODEL ... WITH (...) and
// ALTER EXTERNAL MODEL ... SET (...). The current token is MODEL.
func (p *Parser) parseExternalModelStatement(isCreate bool) (ast.Statement, error) {
	p.nextToken() // MODEL
	var common ast.ExternalModelStatement
	common.Name = p.parseIdentifier()
	var owner *ast.Identifier
	if isCreate && p.curTok.Type == TokenAuthorization {
		p.nextToken()
		owner = p.parseIdentifier()
	}
	// WITH (create) or SET (alter)
	p.nextToken()
	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( in EXTERNAL MODEL, got %s", p.curTok.Literal)
	}
	p.nextToken()
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		optTok := p.curTok
		opt := strings.ToUpper(optTok.Literal)
		p.nextToken()
		if p.curTok.Type == TokenEquals {
			p.nextToken()
		}
		switch opt {
		case "MODEL_TYPE":
			kind := strings.ToUpper(p.curTok.Literal)
			common.ModelType = kind
			spec := &ast.ExternalModelTypeSpecification{OptionKind: kind}
			p.nextToken()
			p.spanFrom(optTok, spec)
			common.ModelTypeSpecification = spec
		case "CREDENTIAL":
			common.Credential = p.parseIdentifier()
		default:
			val, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			switch opt {
			case "LOCATION":
				common.Location = val
			case "API_FORMAT":
				common.ApiFormat = val
			case "MODEL":
				common.ModelName = val
			case "PARAMETERS":
				common.Parameters = val
			case "LOCAL_RUNTIME_PATH":
				common.LocalRuntimePath = val
			default:
				return nil, fmt.Errorf("unknown EXTERNAL MODEL option %s", opt)
			}
		}
		if p.curTok.Type == TokenComma {
			p.nextToken()
		}
	}
	p.nextToken() // )
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}
	if isCreate {
		return &ast.CreateExternalModelStatement{ExternalModelStatement: common, Owner: owner}, nil
	}
	return &ast.AlterExternalModelStatement{ExternalModelStatement: common}, nil
}
