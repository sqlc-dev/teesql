package parser

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/teesql/ast"
)

// isExternalFunction reports whether the FUNCTION statement starting at the
// current token (FUNCTION) is a Fabric DW "AS EXTERNAL FUNCTION" form. It
// scans ahead without consuming input.
func (p *Parser) isExternalFunction() bool {
	saved := *p
	savedLexer := *p.lexer
	defer func() {
		*p = saved
		*p.lexer = savedLexer
	}()
	depth := 0
	p.nextToken() // FUNCTION
	for p.curTok.Type != TokenEOF && p.curTok.Type != TokenSemicolon {
		switch p.curTok.Type {
		case TokenLParen:
			depth++
		case TokenRParen:
			depth--
		case TokenAs:
			if depth == 0 {
				return strings.ToUpper(p.peekTok.Literal) == "EXTERNAL" && p.peekIsExternalFunction()
			}
		case TokenBegin:
			return false
		}
		p.nextToken()
	}
	return false
}

// peekIsExternalFunction checks, with the current token AS and the peek token
// EXTERNAL, whether FUNCTION follows EXTERNAL.
func (p *Parser) peekIsExternalFunction() bool {
	p.nextToken() // AS
	return p.peekTok.Type == TokenFunction
}

// parseExternalFunctionStatement parses the remainder of
// [CREATE | ALTER | CREATE OR ALTER] FUNCTION name [(params)] [RETURNS type]
// AS EXTERNAL FUNCTION external_name. The current token is FUNCTION.
func (p *Parser) parseExternalFunctionStatement(kind string) (ast.Statement, error) {
	p.nextToken() // FUNCTION
	var common ast.ExternalFunctionStatement
	name, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}
	common.Name = name
	if p.curTok.Type == TokenLParen {
		p.nextToken()
		for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
			paramStart := p.curTok
			param := &ast.ProcedureParameter{Modifier: "None"}
			param.VariableName = p.spanIdent(p.curTok.Literal, "NotQuoted")
			p.nextToken()
			if p.curTok.Type == TokenAs {
				p.nextToken()
			}
			dt, err := p.parseDataTypeReference()
			if err != nil {
				return nil, err
			}
			param.DataType = dt
			if p.curTok.Type == TokenEquals {
				p.nextToken()
				v, err := p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
				param.Value = v
			}
			if strings.ToUpper(p.curTok.Literal) == "READONLY" {
				param.Modifier = "ReadOnly"
				p.nextToken()
			}
			p.spanFrom(paramStart, param)
			common.Parameters = append(common.Parameters, param)
			if p.curTok.Type != TokenComma {
				break
			}
			p.nextToken()
		}
		p.nextToken() // )
	}
	if p.curTok.Type == TokenReturns {
		p.nextToken()
		dt, err := p.parseDataTypeReference()
		if err != nil {
			return nil, err
		}
		common.ReturnType = dt
	}
	if p.curTok.Type != TokenAs {
		return nil, fmt.Errorf("expected AS EXTERNAL FUNCTION, got %s", p.curTok.Literal)
	}
	p.nextToken() // AS
	p.nextToken() // EXTERNAL
	p.nextToken() // FUNCTION
	ext, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}
	common.ExternalName = ext
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}
	switch kind {
	case "Alter":
		return &ast.AlterExternalFunctionStatement{ExternalFunctionStatement: common}, nil
	case "CreateOrAlter":
		return &ast.CreateOrAlterExternalFunctionStatement{ExternalFunctionStatement: common}, nil
	}
	return &ast.CreateExternalFunctionStatement{ExternalFunctionStatement: common}, nil
}

func externalFunctionStatementToJSON(typ string, s *ast.ExternalFunctionStatement) jsonNode {
	node := jsonNode{"$type": typ}
	if s.Name != nil {
		node["Name"] = schemaObjectNameToJSON(s.Name)
	}
	if len(s.Parameters) > 0 {
		params := make([]jsonNode, len(s.Parameters))
		for i, prm := range s.Parameters {
			params[i] = procedureParameterToJSON(prm)
		}
		node["Parameters"] = params
	}
	if s.ReturnType != nil {
		node["ReturnType"] = dataTypeReferenceToJSON(s.ReturnType)
	}
	if s.ExternalName != nil {
		node["ExternalName"] = schemaObjectNameToJSON(s.ExternalName)
	}
	return node
}
