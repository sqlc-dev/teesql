// Package parser provides T-SQL parsing functionality.
package parser

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/teesql/ast"
)

func (p *Parser) parseWithStatement() (ast.Statement, error) {
	astStart := p.curTok

	withClause, err := p.parseWithCtesAndXmlNamespaces()
	if err != nil {
		return nil, err
	}

	// Now dispatch to the appropriate statement parser
	switch p.curTok.Type {
	case TokenInsert:
		stmt, err := p.parseInsertStatement()
		if err != nil {
			return nil, err
		}
		if ins, ok := stmt.(*ast.InsertStatement); ok {
			ins.WithCtesAndXmlNamespaces = withClause
		}
		return spanned(p, stmt, astStart), nil
	case TokenUpdate:
		stmt, err := p.parseUpdateOrUpdateStatisticsStatement()
		if err != nil {
			return nil, err
		}
		if upd, ok := stmt.(*ast.UpdateStatement); ok {
			upd.WithCtesAndXmlNamespaces = withClause
		}
		return spanned(p, stmt, astStart), nil
	case TokenDelete:
		stmt, err := p.parseDeleteStatement()
		if err != nil {
			return nil, err
		}
		stmt.WithCtesAndXmlNamespaces = withClause
		return spanned(p, stmt, astStart), nil
	case TokenSelect:
		stmt, err := p.parseSelectStatement()
		if err != nil {
			return nil, err
		}
		stmt.WithCtesAndXmlNamespaces = withClause
		return spanned(p, stmt, astStart), nil
	}

	// Check for MERGE statement
	if strings.ToUpper(p.curTok.Literal) == "MERGE" {
		stmt, err := p.parseMergeStatement()
		if err != nil {
			return nil, err
		}
		stmt.WithCtesAndXmlNamespaces = withClause
		return spanned(p, stmt, astStart), nil
	}

	return nil, fmt.Errorf("expected INSERT, UPDATE, DELETE, SELECT, or MERGE after WITH clause, got %s", p.curTok.Literal)
}

func (p *Parser) parseInsertStatement() (ast.Statement, error) {
	astStart := p.curTok

	// Consume INSERT
	p.nextToken()

	// Check for INSERT BULK
	if p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "BULK" {
		spanV81, spanErr81 := p.parseInsertBulkStatement()
		return spanned(p, spanV81, astStart), spanErr81
	}

	stmt := &ast.InsertStatement{
		InsertSpecification: &ast.InsertSpecification{
			InsertOption: "None",
		},
	}

	// Check for TOP clause
	if p.curTok.Type == TokenTop {
		top, err := p.parseTopRowFilter()
		if err != nil {
			return nil, err
		}
		stmt.InsertSpecification.TopRowFilter = top
	}

	// Check for INTO or OVER
	if p.curTok.Type == TokenInto {
		stmt.InsertSpecification.InsertOption = "Into"
		p.nextToken()
	} else if p.curTok.Type == TokenOver {
		stmt.InsertSpecification.InsertOption = "Over"
		p.nextToken()
	}

	// Parse target - use parseInsertTarget which doesn't treat () as function params
	target, err := p.parseInsertTarget()
	if err != nil {
		return nil, err
	}
	stmt.InsertSpecification.Target = target

	// Parse optional column list
	if p.curTok.Type == TokenLParen {
		cols, err := p.parseColumnList()
		if err != nil {
			return nil, err
		}
		stmt.InsertSpecification.Columns = cols
	}

	// Parse OUTPUT clauses (can have OUTPUT INTO followed by OUTPUT)
	for p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "OUTPUT" {
		outputClause, outputIntoClause, err := p.parseOutputClause()
		if err != nil {
			return nil, err
		}
		if outputIntoClause != nil {
			stmt.InsertSpecification.OutputIntoClause = outputIntoClause
		}
		if outputClause != nil {
			stmt.InsertSpecification.OutputClause = outputClause
		}
	}

	// Parse insert source
	source, err := p.parseInsertSource()
	if err != nil {
		return nil, err
	}
	stmt.InsertSpecification.InsertSource = source

	p.spanFrom(astStart, stmt.InsertSpecification)

	// Parse optional OPTION clause
	if p.curTok.Type == TokenOption {
		hints, err := p.parseOptionClause()
		if err != nil {
			return nil, err
		}
		stmt.OptimizerHints = hints
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

// parseInsertSpecification parses an INSERT specification (used in DataModificationTableReference)
func (p *Parser) parseInsertSpecification() (*ast.InsertSpecification, error) {
	astStart := p.curTok

	// Consume INSERT
	p.nextToken()

	spec := &ast.InsertSpecification{
		InsertOption: "None",
	}

	// Check for TOP clause
	if p.curTok.Type == TokenTop {
		top, err := p.parseTopRowFilter()
		if err != nil {
			return nil, err
		}
		spec.TopRowFilter = top
	}

	// Check for INTO or OVER
	if p.curTok.Type == TokenInto {
		spec.InsertOption = "Into"
		p.nextToken()
	} else if p.curTok.Type == TokenOver {
		spec.InsertOption = "Over"
		p.nextToken()
	}

	// Parse target
	target, err := p.parseInsertTarget()
	if err != nil {
		return nil, err
	}
	spec.Target = target

	// Parse optional column list
	if p.curTok.Type == TokenLParen {
		cols, err := p.parseColumnList()
		if err != nil {
			return nil, err
		}
		spec.Columns = cols
	}

	// Parse OUTPUT clauses (can have OUTPUT INTO followed by OUTPUT)
	for p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "OUTPUT" {
		outputClause, outputIntoClause, err := p.parseOutputClause()
		if err != nil {
			return nil, err
		}
		if outputIntoClause != nil {
			spec.OutputIntoClause = outputIntoClause
		}
		if outputClause != nil {
			spec.OutputClause = outputClause
		}
	}

	// Parse insert source
	source, err := p.parseInsertSource()
	if err != nil {
		return nil, err
	}
	spec.InsertSource = source

	return spanned(p, spec, astStart), nil
}

func (p *Parser) parseDMLTarget() (ast.TableReference, error) {
	astStart := p.curTok

	// Check for variable
	if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
		nameTok := p.curTok
		p.nextToken()
		return spanned(p, &ast.VariableTableReference{
			Variable: p.varRefFromToken(nameTok),
			ForPath:  false,
		}, astStart), nil
	}

	// Check for OPENROWSET
	if p.curTok.Type == TokenOpenRowset {
		spanV82, spanErr82 := p.parseOpenRowset()
		return spanned(p, spanV82, astStart), spanErr82
	}

	// Parse schema object name
	son, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}

	// Check for function call (has parentheses) - used by UPDATE/DELETE targets
	if p.curTok.Type == TokenLParen {
		params, err := p.parseFunctionParameters()
		if err != nil {
			return nil, err
		}
		return spanned(p, &ast.SchemaObjectFunctionTableReference{
			SchemaObject: son,
			Parameters:   params,
			ForPath:      false,
		}, astStart), nil
	}

	ref := &ast.NamedTableReference{
		SchemaObject: son,
		ForPath:      false,
	}

	// Check for table hints WITH (...)
	if p.curTok.Type == TokenWith {
		hints, err := p.parseTableHints()
		if err != nil {
			return nil, err
		}
		ref.TableHints = hints
	}

	return spanned(p, ref, astStart), nil
}

// parseInsertTarget parses the target for INSERT statements.
// Unlike parseDMLTarget, it needs to distinguish between:
// - dbo.f1() - a table-valued function call
// - table (c1, c2) - a table with column list
// We check if parentheses contain function parameters vs column names.
func (p *Parser) parseInsertTarget() (ast.TableReference, error) {
	astStart := p.curTok

	// Check for variable
	if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
		nameTok := p.curTok
		p.nextToken()
		return spanned(p, &ast.VariableTableReference{
			Variable: p.varRefFromToken(nameTok),
			ForPath:  false,
		}, astStart), nil
	}

	// Check for OPENROWSET
	if p.curTok.Type == TokenOpenRowset {
		spanV83, spanErr83 := p.parseOpenRowset()
		return spanned(p, spanV83, astStart), spanErr83
	}

	// Parse schema object name
	son, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}

	// Check for function call: dbo.f1() or dbo.tvf(1, -1, DEFAULT)
	// This is a function if the parens contain:
	// - Empty: ()
	// - Non-identifier tokens: numbers, strings, DEFAULT, operators
	// Otherwise, it's a column list and we don't consume it here.
	if p.curTok.Type == TokenLParen {
		if p.isInsertFunctionParams() {
			params, err := p.parseFunctionParameters()
			if err != nil {
				return nil, err
			}
			return spanned(p, &ast.SchemaObjectFunctionTableReference{
				SchemaObject: son,
				Parameters:   params,
				ForPath:      false,
			}, astStart), nil
		}
	}

	ref := &ast.NamedTableReference{
		SchemaObject: son,
		ForPath:      false,
	}

	// Check for table hints WITH (...)
	if p.curTok.Type == TokenWith {
		hints, err := p.parseTableHints()
		if err != nil {
			return nil, err
		}
		ref.TableHints = hints
	}

	// Check for alias
	if p.curTok.Type == TokenAs {
		p.nextToken()
		ref.Alias = p.parseIdentifier()
	} else if p.curTok.Type == TokenIdent {
		// Alias without AS - but need to check it's not a keyword
		upper := strings.ToUpper(p.curTok.Literal)
		if upper != "SELECT" && upper != "VALUES" && upper != "DEFAULT" && upper != "OUTPUT" && upper != "EXEC" && upper != "EXECUTE" {
			ref.Alias = p.parseIdentifier()
		}
	}

	return spanned(p, ref, astStart), nil
}

// isInsertFunctionParams checks if the current parentheses contain function parameters
// rather than a column list. Returns true if:
// - Empty parens: ()
// - Contains non-identifier tokens: numbers, strings, DEFAULT, minus, etc.
func (p *Parser) isInsertFunctionParams() bool {
	// We're at '(' - look at peekTok to see what's inside

	// Empty parens () - definitely function call
	if p.peekTok.Type == TokenRParen {
		return true
	}

	// Look at the first token after (
	// If it's a number, string, DEFAULT, minus, or other non-identifier, it's function params
	switch p.peekTok.Type {
	case TokenNumber, TokenString, TokenNationalString, TokenMinus, TokenPlus:
		return true
	case TokenIdent:
		// Check for DEFAULT keyword
		if strings.ToUpper(p.peekTok.Literal) == "DEFAULT" {
			return true
		}
	}

	// Otherwise, it's likely a column list
	return false
}

func (p *Parser) parseOpenRowset() (ast.TableReference, error) {
	astStart := p.curTok

	// Consume OPENROWSET
	p.nextToken()

	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( after OPENROWSET, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// Check for BULK form
	if p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "BULK" {
		spanV84, spanErr84 := p.parseBulkOpenRowset()
		return spanned(p, spanV84, astStart), spanErr84
	}

	// Check for Cosmos form: OPENROWSET(PROVIDER = '...', CONNECTION = '...', ...)
	if p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "PROVIDER" && p.peekTok.Type == TokenEquals {
		spanV85, spanErr85 := p.parseOpenRowsetCosmos()
		return spanned(p, spanV85, astStart), spanErr85
	}

	// Check for traditional form: OPENROWSET('provider', 'connstr', tablename)
	if p.curTok.Type == TokenString {
		spanV86, spanErr86 := p.parseOpenRowsetTableReference()
		return spanned(p, spanV86, astStart), spanErr86
	}

	// Parse identifier
	if p.curTok.Type != TokenIdent {
		return nil, fmt.Errorf("expected identifier in OPENROWSET, got %s", p.curTok.Literal)
	}
	id := p.spanIdent(p.curTok.Literal, "NotQuoted")
	p.nextToken()

	var varArgs []ast.ScalarExpression
	for p.curTok.Type == TokenComma {
		p.nextToken()
		expr, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		varArgs = append(varArgs, expr)
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) in OPENROWSET, got %s", p.curTok.Literal)
	}
	p.nextToken()

	return spanned(p, &ast.InternalOpenRowset{
		Identifier: id,
		VarArgs:    varArgs,
		ForPath:    false,
	}, astStart), nil
}

func (p *Parser) parseOpenRowsetCosmos() (*ast.OpenRowsetCosmos, error) {
	astStart := p.curTok

	result := &ast.OpenRowsetCosmos{
		ForPath: false,
	}

	// Parse options: PROVIDER = 'value', CONNECTION = 'value', etc.
	// Note: Some option names like CREDENTIAL are keywords, so check for those too
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		// Check if this is a valid option name (identifier or keyword like CREDENTIAL)
		optionName := strings.ToUpper(p.curTok.Literal)
		isValidOption := p.curTok.Type == TokenIdent || p.curTok.Type == TokenCredential ||
			optionName == "PROVIDER" || optionName == "CONNECTION" || optionName == "OBJECT" ||
			optionName == "SERVER_CREDENTIAL"
		if !isValidOption {
			break
		}

		cosmosOptTok := p.curTok
		p.nextToken() // consume option name

		if p.curTok.Type != TokenEquals {
			return nil, fmt.Errorf("expected = after %s, got %s", optionName, p.curTok.Literal)
		}
		p.nextToken() // consume =

		// Parse option value
		value, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}

		// Map option names to expected OptionKind values
		optionKind := optionName
		switch optionName {
		case "PROVIDER":
			optionKind = "Provider"
		case "CONNECTION":
			optionKind = "Connection"
		case "OBJECT":
			optionKind = "Object"
		case "CREDENTIAL":
			optionKind = "Credential"
		case "SERVER_CREDENTIAL":
			optionKind = "Server_Credential"
		}

		opt := &ast.LiteralOpenRowsetCosmosOption{
			Value:      value,
			OptionKind: optionKind,
		}
		// ScriptDom spans the option from its keyword through the value.
		p.spanFrom(cosmosOptTok, opt)
		result.Options = append(result.Options, opt)

		if p.curTok.Type == TokenComma {
			p.nextToken()
		} else {
			break
		}
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) in OPENROWSET, got %s", p.curTok.Literal)
	}
	p.nextToken() // consume )

	// Parse optional WITH (columns)
	if strings.ToUpper(p.curTok.Literal) == "WITH" {
		p.nextToken() // consume WITH
		if p.curTok.Type == TokenLParen {
			p.nextToken() // consume (
			for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
				colDef := &ast.OpenRowsetColumnDefinition{}
				colDef.ColumnIdentifier = p.parseIdentifier()

				// Parse data type
				dataType, err := p.parseDataTypeReference()
				if err != nil {
					return nil, err
				}
				colDef.DataType = dataType

				result.WithColumns = append(result.WithColumns, colDef)

				if p.curTok.Type == TokenComma {
					p.nextToken()
				} else {
					break
				}
			}
			if p.curTok.Type == TokenRParen {
				p.nextToken() // consume )
			}
		}
	}

	// Parse optional alias
	if p.curTok.Type == TokenAs {
		p.nextToken() // consume AS
		if p.curTok.Type == TokenIdent || p.curTok.Type == TokenLBracket {
			result.Alias = p.parseIdentifier()
		}
	}

	return spanned(p, result, astStart), nil
}

func (p *Parser) parseOpenRowsetTableReference() (*ast.OpenRowsetTableReference, error) {
	astStart := p.curTok

	result := &ast.OpenRowsetTableReference{
		ForPath: false,
	}

	// Parse provider name (string literal)
	providerName, err := p.parseScalarExpression()
	if err != nil {
		return nil, err
	}
	result.ProviderName = providerName

	if p.curTok.Type != TokenComma {
		return nil, fmt.Errorf("expected , after provider name, got %s", p.curTok.Literal)
	}
	p.nextToken() // consume ,

	// Parse the second argument - could be:
	// - ProviderString (connection string) followed by comma and object
	// - DataSource followed by semicolons for UserId and Password, then comma and Query
	secondArg, err := p.parseScalarExpression()
	if err != nil {
		return nil, err
	}

	// Check if next token is semicolon (DataSource; UserId; Password format)
	if p.curTok.Type == TokenSemicolon {
		result.DataSource = secondArg
		p.nextToken() // consume ;

		// Parse UserId
		userId, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		result.UserId = userId

		if p.curTok.Type != TokenSemicolon {
			return nil, fmt.Errorf("expected ; after UserId, got %s", p.curTok.Literal)
		}
		p.nextToken() // consume ;

		// Parse Password
		password, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		result.Password = password

		if p.curTok.Type != TokenComma {
			return nil, fmt.Errorf("expected , after Password, got %s", p.curTok.Literal)
		}
		p.nextToken() // consume ,

		// Parse Query
		query, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		result.Query = query
	} else if p.curTok.Type == TokenComma {
		// ProviderString, object format
		result.ProviderString = secondArg
		p.nextToken() // consume ,

		// Parse object (schema object name or string expression)
		if p.curTok.Type == TokenString {
			// Could be a query string instead of object name
			query, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			result.Query = query
		} else {
			obj, err := p.parseSchemaObjectName()
			if err != nil {
				return nil, err
			}
			result.Object = obj
		}
	} else {
		return nil, fmt.Errorf("expected , or ; after second argument, got %s", p.curTok.Literal)
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) in OPENROWSET, got %s", p.curTok.Literal)
	}
	p.nextToken() // consume )

	// Parse optional WITH (columns)
	if strings.ToUpper(p.curTok.Literal) == "WITH" {
		p.nextToken() // consume WITH
		if p.curTok.Type == TokenLParen {
			p.nextToken() // consume (
			for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
				colDef := &ast.OpenRowsetColumnDefinition{}
				colDef.ColumnIdentifier = p.parseIdentifier()

				// Parse data type
				dataType, err := p.parseDataTypeReference()
				if err != nil {
					return nil, err
				}
				colDef.DataType = dataType

				result.WithColumns = append(result.WithColumns, colDef)

				if p.curTok.Type == TokenComma {
					p.nextToken()
				} else {
					break
				}
			}
			if p.curTok.Type == TokenRParen {
				p.nextToken() // consume )
			}
		}
	}

	// Parse optional alias
	if p.curTok.Type == TokenAs {
		p.nextToken() // consume AS
		if p.curTok.Type == TokenIdent || p.curTok.Type == TokenLBracket {
			result.Alias = p.parseIdentifier()
		}
	}

	return spanned(p, result, astStart), nil
}

func (p *Parser) parseBulkOpenRowset() (*ast.BulkOpenRowset, error) {
	astStart := p.curTok

	// We're positioned on BULK, consume it
	p.nextToken()

	result := &ast.BulkOpenRowset{
		ForPath: false,
	}

	// Parse data file(s) - could be a single string or parenthesized list
	if p.curTok.Type == TokenLParen {
		// Multiple data files
		p.nextToken()
		for {
			expr, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			result.DataFiles = append(result.DataFiles, expr)

			if p.curTok.Type == TokenComma {
				p.nextToken()
				// Allow trailing comma
				if p.curTok.Type == TokenRParen {
					break
				}
				continue
			}
			break
		}
		if p.curTok.Type != TokenRParen {
			return nil, fmt.Errorf("expected ) after data files, got %s", p.curTok.Literal)
		}
		p.nextToken()
	} else {
		// Single data file
		expr, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		result.DataFiles = append(result.DataFiles, expr)
	}

	// Parse options (comma-separated)
	for p.curTok.Type == TokenComma {
		p.nextToken()
		opt, err := p.parseOpenRowsetBulkOption()
		if err != nil {
			return nil, err
		}
		result.Options = append(result.Options, opt)
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) after OPENROWSET BULK, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// Parse optional WITH (column_definitions) - for schema specification
	if p.curTok.Type == TokenWith {
		p.nextToken() // consume WITH
		if p.curTok.Type == TokenLParen {
			p.nextToken() // consume (
			for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
				colDef := &ast.OpenRowsetColumnDefinition{}
				colDef.ColumnIdentifier = p.parseIdentifier()

				// Parse data type
				dataType, err := p.parseDataTypeReference()
				if err != nil {
					return nil, err
				}
				colDef.DataType = dataType

				// Parse optional COLLATE
				if strings.ToUpper(p.curTok.Literal) == "COLLATE" {
					p.nextToken() // consume COLLATE
					colDef.Collation = p.parseIdentifier()
				}

				// Parse optional column ordinal (integer) or JSON path (string)
				if p.curTok.Type == TokenNumber {
					colDef.ColumnOrdinal = p.intLitFromToken(p.curTok)
					p.nextToken()
				} else if p.curTok.Type == TokenString {
					// JSON path specification like '$.stateName' or 'strict $.population'
					colDef.JsonPath = p.strLit(strings.Trim(p.curTok.Literal, "'"), false)
					p.nextToken()
				}

				result.WithColumns = append(result.WithColumns, colDef)

				if p.curTok.Type == TokenComma {
					p.nextToken()
				} else {
					break
				}
			}
			if p.curTok.Type == TokenRParen {
				p.nextToken() // consume )
			}
		}
	}

	// Parse optional alias
	if p.curTok.Type == TokenAs {
		p.nextToken()
		if p.curTok.Type == TokenIdent || p.curTok.Type == TokenLBracket {
			result.Alias = p.parseIdentifier()
		}
	}

	// Parse optional column list (e.g., AS a(c1, c2))
	if p.curTok.Type == TokenLParen {
		p.nextToken()
		for {
			if p.curTok.Type == TokenIdent || p.curTok.Type == TokenLBracket {
				result.Columns = append(result.Columns, p.parseIdentifier())
			}
			if p.curTok.Type == TokenComma {
				p.nextToken()
				continue
			}
			break
		}
		if p.curTok.Type != TokenRParen {
			return nil, fmt.Errorf("expected ) after column list, got %s", p.curTok.Literal)
		}
		p.nextToken()
	}

	return spanned(p, result, astStart), nil
}

func (p *Parser) parseOpenRowsetBulkOption() (ast.BulkInsertOption, error) {
	astStart := p.curTok

	upper := strings.ToUpper(p.curTok.Literal)

	// Handle simple options (SINGLE_BLOB, SINGLE_CLOB, SINGLE_NCLOB)
	switch upper {
	case "SINGLE_BLOB":
		p.nextToken()
		return spanned(p, &ast.BulkInsertOptionBase{OptionKind: "SingleBlob"}, astStart), nil
	case "SINGLE_CLOB":
		p.nextToken()
		return spanned(p, &ast.BulkInsertOptionBase{OptionKind: "SingleClob"}, astStart), nil
	case "SINGLE_NCLOB":
		p.nextToken()
		return spanned(p, &ast.BulkInsertOptionBase{OptionKind: "SingleNClob"}, astStart), nil
	}

	// Handle ORDER option
	if upper == "ORDER" {
		orderTok := p.curTok
		p.nextToken()
		spanV87, spanErr87 := p.parseOpenRowsetOrderOption(orderTok)
		return spanned(p, spanV87, astStart), spanErr87
	}

	// Handle KEY=VALUE options
	optionKind := p.getOpenRowsetOptionKind(upper)
	p.nextToken()

	if p.curTok.Type == TokenEquals {
		p.nextToken()
		var value ast.ScalarExpression

		// Check if value is a bare identifier (e.g., TRUE, FALSE, RAW, ACP, widechar)
		// that should be treated as IdentifierLiteral, not a column reference
		if p.curTok.Type == TokenIdent && !strings.HasPrefix(p.curTok.Literal, "@") &&
			p.peekTok.Type != TokenDot && p.peekTok.Type != TokenLParen {
			// For options like HEADER_ROW = TRUE, CODEPAGE = 'RAW' or 'ACP', DATAFILETYPE = 'widechar'
			// These are identifier literals, not column references
			upperVal := strings.ToUpper(p.curTok.Literal)
			if upperVal == "TRUE" || upperVal == "FALSE" || upperVal == "RAW" ||
				upperVal == "ACP" || upperVal == "WIDECHAR" || upperVal == "CHAR" {
				idLit := &ast.IdentifierLiteral{
					LiteralType: "Identifier",
					QuoteType:   "NotQuoted",
					Value:       p.curTok.Literal,
				}
				// ScriptDom synthesizes the IdentifierLiteral for
				// HEADER_ROW = TRUE without source position info.
				if optionKind != "HeaderRow" {
					p.tokSpan(idLit, p.curTok)
				}
				value = idLit
				p.nextToken()
			} else {
				var err error
				value, err = p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
			}
		} else {
			var err error
			value, err = p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
		}
		lbo := spanned(p, &ast.LiteralBulkInsertOption{
			OptionKind: optionKind,
			Value:      value,
		}, astStart)
		// ScriptDom spans HEADER_ROW and ROWSET_OPTIONS on the keyword only.
		if optionKind == "HeaderRow" || optionKind == "RowsetOptions" {
			p.tokSpan(lbo, astStart)
		}
		return lbo, nil
	}

	return spanned(p, &ast.BulkInsertOptionBase{OptionKind: optionKind}, astStart), nil
}

func (p *Parser) getOpenRowsetOptionKind(name string) string {
	optionMap := map[string]string{
		"FORMATFILE":       "FormatFile",
		"FORMAT":           "DataFileFormat",
		"CODEPAGE":         "CodePage",
		"ROWS_PER_BATCH":   "RowsPerBatch",
		"LASTROW":          "LastRow",
		"FIRSTROW":         "FirstRow",
		"MAXERRORS":        "MaxErrors",
		"ERRORFILE":        "ErrorFile",
		"FIELDQUOTE":       "FieldQuote",
		"FIELDTERMINATOR":  "FieldTerminator",
		"ROWTERMINATOR":    "RowTerminator",
		"ESCAPECHAR":       "EscapeChar",
		"DATA_COMPRESSION": "DataCompression",
		"PARSER_VERSION":   "ParserVersion",
		"HEADER_ROW":       "HeaderRow",
		"DATAFILETYPE":     "DataFileType",
		"ROWSET_OPTIONS":   "RowsetOptions",
	}
	if kind, ok := optionMap[name]; ok {
		return kind
	}
	return name
}

func (p *Parser) parseOpenRowsetOrderOption(orderTok Token) (*ast.OrderBulkInsertOption, error) {
	astStart := orderTok
	_ = astStart

	result := &ast.OrderBulkInsertOption{
		OptionKind: "Order",
	}

	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( after ORDER, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// Parse column list with sort order
	for {
		colStart := p.curTok
		col := &ast.ColumnWithSortOrder{
			SortOrder: ast.SortOrderNotSpecified,
		}

		// Parse column reference
		colRef, err := p.parseMultiPartIdentifierAsColumn()
		if err != nil {
			return nil, err
		}
		col.Column = colRef

		// Check for ASC/DESC
		if p.curTok.Type == TokenAsc {
			col.SortOrder = ast.SortOrderAscending
			p.nextToken()
		} else if p.curTok.Type == TokenDesc {
			col.SortOrder = ast.SortOrderDescending
			p.nextToken()
		}

		p.spanFrom(colStart, col)
		result.Columns = append(result.Columns, col)

		if p.curTok.Type == TokenComma {
			p.nextToken()
			continue
		}
		break
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) after ORDER columns, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// ScriptDom's span for this option ends at the closing parenthesis,
	// excluding a trailing UNIQUE keyword.
	p.spanFrom(astStart, result)
	result.Pin()

	// Check for UNIQUE
	if p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "UNIQUE" {
		result.IsUnique = true
		p.nextToken()
	}

	return result, nil
}

func (p *Parser) parseFunctionParameters() ([]ast.ScalarExpression, error) {
	// Consume (
	p.nextToken()

	var params []ast.ScalarExpression
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		expr, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		params = append(params, expr)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ), got %s", p.curTok.Literal)
	}
	p.nextToken()

	return params, nil
}

func (p *Parser) parseTableHints() ([]ast.TableHintType, error) {
	// Consume WITH
	p.nextToken()

	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( after WITH, got %s", p.curTok.Literal)
	}
	p.nextToken()

	var hints []ast.TableHintType
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		hint, err := p.parseTableHint()
		if err != nil {
			return nil, err
		}
		if hint != nil {
			hints = append(hints, hint)
		}
		if p.curTok.Type == TokenComma {
			p.nextToken()
		} else if p.curTok.Type != TokenRParen {
			// Check if the next token is a valid table hint (space-separated hints)
			if p.curTok.Type == TokenIdent && isTableHintKeyword(strings.ToUpper(p.curTok.Literal)) {
				continue // Continue parsing space-separated hints
			}
			break
		}
	}

	if p.curTok.Type == TokenRParen {
		p.nextToken()
	}

	return hints, nil
}

// isTableHintKeyword checks if a string is a valid table hint keyword
func isTableHintKeyword(name string) bool {
	switch name {
	case "HOLDLOCK", "NOLOCK", "PAGLOCK", "READCOMMITTED", "READCOMMITTEDLOCK", "READPAST",
		"READUNCOMMITTED", "REPEATABLEREAD", "ROWLOCK", "SERIALIZABLE",
		"SNAPSHOT", "TABLOCK", "TABLOCKX", "UPDLOCK", "XLOCK", "NOWAIT",
		"INDEX", "FORCESEEK", "FORCESCAN", "KEEPIDENTITY", "KEEPDEFAULTS",
		"IGNORE_CONSTRAINTS", "IGNORE_TRIGGERS", "NOEXPAND", "SPATIAL_WINDOW_MAX_CELLS":
		return true
	}
	return false
}

func convertTableHintKind(hint string) string {
	hintMap := map[string]string{
		"HOLDLOCK": "HoldLock",
		"NOWAIT":   "NoWait",
		"NOLOCK":   "NoLock",
		"UPDLOCK":  "UpdLock",
		"XLOCK":    "XLock",
	}
	if mapped, ok := hintMap[strings.ToUpper(hint)]; ok {
		return mapped
	}
	return hint
}

func (p *Parser) parseColumnList() ([]*ast.ColumnReferenceExpression, error) {
	// Consume (
	p.nextToken()

	var cols []*ast.ColumnReferenceExpression
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		// Check for pseudo columns
		lit := p.curTok.Literal
		upperLit := strings.ToUpper(lit)
		if upperLit == "$ACTION" {
			cr := &ast.ColumnReferenceExpression{ColumnType: "PseudoColumnAction"}
			p.tokSpan(cr, p.curTok)
			cols = append(cols, cr)
			p.nextToken()
		} else if upperLit == "$CUID" {
			cr := &ast.ColumnReferenceExpression{ColumnType: "PseudoColumnCuid"}
			p.tokSpan(cr, p.curTok)
			cols = append(cols, cr)
			p.nextToken()
		} else if upperLit == "$ROWGUID" {
			cr := &ast.ColumnReferenceExpression{ColumnType: "PseudoColumnRowGuid"}
			p.tokSpan(cr, p.curTok)
			cols = append(cols, cr)
			p.nextToken()
		} else {
			col, err := p.parseMultiPartIdentifierAsColumn()
			if err != nil {
				return nil, err
			}
			cols = append(cols, col)
		}

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ), got %s", p.curTok.Literal)
	}
	p.nextToken()

	return cols, nil
}

func (p *Parser) parseMultiPartIdentifierAsColumn() (*ast.ColumnReferenceExpression, error) {
	astStart := p.curTok

	var identifiers []*ast.Identifier

	for {
		// Handle empty parts (e.g., ..a means two empty parts then a)
		if p.curTok.Type == TokenDot {
			identifiers = append(identifiers, p.spanIdent("", "NotQuoted"))
			p.nextToken()
			continue
		}

		if p.curTok.Type != TokenIdent && !isNonReservedKeyword(p.curTok.Type) {
			break
		}

		id := p.parseIdentifier()
		identifiers = append(identifiers, id)

		if p.curTok.Type != TokenDot {
			break
		}
		p.nextToken()
	}

	return spanned(p, &ast.ColumnReferenceExpression{
		ColumnType: "Regular",
		MultiPartIdentifier: &ast.MultiPartIdentifier{
			Count:       len(identifiers),
			Identifiers: identifiers,
		},
	}, astStart), nil
}

func (p *Parser) parseInsertSource() (ast.InsertSource, error) {
	astStart := p.curTok

	// Check for DEFAULT VALUES
	if p.curTok.Type == TokenDefault {
		p.nextToken()
		if p.curTok.Type == TokenValues {
			p.nextToken()
			return spanned(p, &ast.ValuesInsertSource{IsDefaultValues: true}, astStart), nil
		}
		return nil, fmt.Errorf("expected VALUES after DEFAULT, got %s", p.curTok.Literal)
	}

	// Check for VALUES (...)
	if p.curTok.Type == TokenValues {
		spanV88, spanErr88 := p.parseValuesInsertSource()
		return spanned(p, spanV88, astStart), spanErr88
	}

	// Check for EXEC/EXECUTE
	if p.curTok.Type == TokenExec || p.curTok.Type == TokenExecute {
		spanV89, spanErr89 := p.parseExecuteInsertSource()
		return spanned(p, spanV89, astStart), spanErr89
	}

	// Otherwise it's a SELECT
	qe, err := p.parseQueryExpression()
	if err != nil {
		return nil, err
	}
	return spanned(p, &ast.SelectInsertSource{Select: qe}, astStart), nil
}

func (p *Parser) parseValuesInsertSource() (*ast.ValuesInsertSource, error) {
	astStart := p.curTok

	// Consume VALUES
	p.nextToken()

	source := &ast.ValuesInsertSource{IsDefaultValues: false}

	// Parse row values
	for {
		if p.curTok.Type != TokenLParen {
			break
		}
		row, err := p.parseRowValue()
		if err != nil {
			return nil, err
		}
		source.RowValues = append(source.RowValues, row)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	return spanned(p, source, astStart), nil
}

func (p *Parser) parseRowValue() (*ast.RowValue, error) {
	astStart := p.curTok

	// Consume (
	p.nextToken()

	row := &ast.RowValue{}
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		expr, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		row.ColumnValues = append(row.ColumnValues, expr)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ), got %s", p.curTok.Literal)
	}
	p.nextToken()

	return spanned(p, row, astStart), nil
}

func (p *Parser) parseExecuteInsertSource() (*ast.ExecuteInsertSource, error) {
	astStart := p.curTok

	execSpec, err := p.parseExecuteSpecification()
	if err != nil {
		return nil, err
	}
	return spanned(p, &ast.ExecuteInsertSource{Execute: execSpec}, astStart), nil
}

func (p *Parser) parseExecuteSpecification() (*ast.ExecuteSpecification, error) {
	astStart := p.curTok

	// Consume EXEC/EXECUTE
	p.nextToken()

	spec := &ast.ExecuteSpecification{}

	// Check for EXECUTE ('string') form - ExecutableStringList
	if p.curTok.Type == TokenLParen {
		strList, err := p.parseExecutableStringList()
		if err != nil {
			return nil, err
		}
		spec.ExecutableEntity = strList

		// Parse optional AS USER/LOGIN context
		if p.curTok.Type == TokenAs {
			ctx, err := p.parseExecuteContextForSpec()
			if err != nil {
				return nil, err
			}
			spec.ExecuteContext = ctx
		}

		// Parse optional AT LinkedServer
		if p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "AT" {
			p.nextToken()
			spec.LinkedServer = p.parseIdentifier()
		}

		return spanned(p, spec, astStart), nil
	}

	// Check for return variable assignment @var =
	if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
		varNameTok := p.curTok
		p.nextToken()
		if p.curTok.Type == TokenEquals {
			spec.Variable = p.varRefFromToken(varNameTok)
			p.nextToken()
		} else {
			// It's actually the procedure variable
			spec.ExecutableEntity = &ast.ExecutableProcedureReference{
				ProcedureReference: &ast.ProcedureReferenceName{
					ProcedureVariable: p.varRefFromToken(varNameTok),
				},
			}
			return spanned(p, spec, astStart), nil
		}
	}

	// Parse procedure reference
	procRef := &ast.ExecutableProcedureReference{}

	// Check for OPENDATASOURCE or OPENROWSET
	upperLit := strings.ToUpper(p.curTok.Literal)
	if upperLit == "OPENDATASOURCE" || upperLit == "OPENROWSET" {
		odsTok := p.curTok
		p.nextToken() // consume OPENDATASOURCE/OPENROWSET
		if p.curTok.Type == TokenLParen {
			p.nextToken() // consume (

			// Parse provider name
			var providerName *ast.StringLiteral
			if p.curTok.Type == TokenString {
				providerName = p.parseStringLiteralValue()
				p.nextToken()
			}

			// Expect comma
			if p.curTok.Type == TokenComma {
				p.nextToken()
			}

			// Parse init string
			var initString *ast.StringLiteral
			if p.curTok.Type == TokenString {
				initString = p.parseStringLiteralValue()
				p.nextToken()
			}

			// Expect )
			if p.curTok.Type == TokenRParen {
				p.nextToken()
			}

			procRef.AdHocDataSource = &ast.AdHocDataSource{
				ProviderName: providerName,
				InitString:   initString,
			}
			// ScriptDom spans the data source from the OPENDATASOURCE
			// keyword through the closing parenthesis.
			p.spanFrom(odsTok, procRef.AdHocDataSource)
			procRef.AdHocDataSource.Pin()

			// Expect . and then schema.object.procedure name
			if p.curTok.Type == TokenDot {
				p.nextToken() // consume .
			}
		}
	}

	if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
		// Procedure variable
		procRef.ProcedureReference = &ast.ProcedureReferenceName{
			ProcedureVariable: p.spanVarRef(p.curTok.Literal),
		}
		p.nextToken()
	} else if p.curTok.Type != TokenEOF && p.curTok.Type != TokenSemicolon {
		// Procedure name
		son, err := p.parseSchemaObjectName()
		if err != nil {
			return nil, err
		}
		pr := &ast.ProcedureReference{Name: son}

		// Check for procedure number: ;number
		if p.curTok.Type == TokenSemicolon {
			p.nextToken() // consume ;
			if p.curTok.Type == TokenNumber {
				pr.Number = p.intLitFromToken(p.curTok)
				p.nextToken()
			}
		}

		procRef.ProcedureReference = &ast.ProcedureReferenceName{
			ProcedureReference: pr,
		}
	}

	// Parse parameters
	for p.curTok.Type != TokenEOF && p.curTok.Type != TokenSemicolon &&
		p.curTok.Type != TokenOption && !p.isStatementTerminator() {
		param, err := p.parseExecuteParameter()
		if err != nil {
			break
		}
		procRef.Parameters = append(procRef.Parameters, param)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	spec.ExecutableEntity = procRef
	spanned(p, spec, astStart)
	// A trailing semicolon consumed by the parameter scan belongs to the
	// statement, not the specification.
	p.trimTrailingSemicolon(spec)
	return spec, nil
}

func (p *Parser) parseExecutableStringList() (*ast.ExecutableStringList, error) {
	// We're positioned on (, consume it
	p.nextToken()
	// ScriptDom spans the string list over the parenthesized contents only.
	contentTok := p.curTok

	strList := &ast.ExecutableStringList{}

	// Parse the string expressions (may be strings, variables, or concatenations with +)
	// Strings are added to Strings, other parameters (after comma) go to Parameters
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		isVariable := p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@")
		if p.curTok.Type == TokenString || p.curTok.Type == TokenNationalString || isVariable {
			expr, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			// Flatten concatenated expressions to individual parts for the Strings array
			p.flattenStringExpression(expr, &strList.Strings)
		} else {
			break
		}

		// Check for comma or closing paren
		if p.curTok.Type == TokenComma {
			p.nextToken()
			// After comma, we switch to parsing parameters
			break
		}
		if p.curTok.Type == TokenRParen {
			break
		}
	}

	// Parse parameters (after the first comma following strings)
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		param, err := p.parseExecuteParameter()
		if err != nil {
			return nil, err
		}
		strList.Parameters = append(strList.Parameters, param)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	if p.curTok.Type != TokenRParen {
		return nil, fmt.Errorf("expected ) after EXECUTE string list, got %s", p.curTok.Literal)
	}
	p.spanFrom(contentTok, strList)
	p.nextToken()

	return strList, nil
}

func (p *Parser) flattenStringExpression(expr ast.ScalarExpression, strings *[]ast.ScalarExpression) {
	switch e := expr.(type) {
	case *ast.BinaryExpression:
		// Recursively flatten for + concatenation
		p.flattenStringExpression(e.FirstExpression, strings)
		p.flattenStringExpression(e.SecondExpression, strings)
	default:
		*strings = append(*strings, expr)
	}
}

func (p *Parser) parseExecuteContextForSpec() (*ast.ExecuteContext, error) {
	astStart := p.curTok

	// We're positioned on AS, consume it
	p.nextToken()

	ctx := &ast.ExecuteContext{}

	kindTok := p.curTok
	upper := strings.ToUpper(p.curTok.Literal)
	switch upper {
	case "USER":
		ctx.Kind = "User"
		p.nextToken()
		if p.curTok.Type == TokenEquals {
			p.nextToken()
			expr, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			ctx.Principal = expr
		}
	case "LOGIN":
		ctx.Kind = "Login"
		p.nextToken()
		if p.curTok.Type == TokenEquals {
			p.nextToken()
			expr, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			ctx.Principal = expr
		}
	case "CALLER":
		ctx.Kind = "Caller"
		p.nextToken()
	case "OWNER":
		ctx.Kind = "Owner"
		p.nextToken()
	case "SELF":
		ctx.Kind = "Self"
		p.nextToken()
	default:
		return nil, fmt.Errorf("expected USER, LOGIN, CALLER, OWNER, or SELF after AS, got %s", p.curTok.Literal)
	}

	// In the EXECUTE specification form, ScriptDom spans the context from
	// the kind keyword through the principal.
	p.spanFrom(kindTok, ctx)
	if !ctx.Frag().HasSpan() {
		p.tokSpan(ctx, kindTok)
	}
	_ = astStart
	return ctx, nil
}

func (p *Parser) parseExecuteParameter() (*ast.ExecuteParameter, error) {
	astStart := p.curTok

	param := &ast.ExecuteParameter{IsOutput: false}

	// Check for DEFAULT keyword
	if strings.ToUpper(p.curTok.Literal) == "DEFAULT" {
		dflt := &ast.DefaultLiteral{LiteralType: "Default", Value: "DEFAULT"}
		p.tokSpan(dflt, p.curTok)
		param.ParameterValue = dflt
		p.nextToken()
		return spanned(p, param, astStart), nil
	}

	// Check for named parameter: @name = value
	if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
		varNameTok := p.curTok
		p.nextToken()

		if p.curTok.Type == TokenEquals {
			// Named parameter
			p.nextToken() // consume =
			param.Variable = p.varRefFromToken(varNameTok)

			// Check for DEFAULT keyword as value
			if strings.ToUpper(p.curTok.Literal) == "DEFAULT" {
				dflt := &ast.DefaultLiteral{LiteralType: "Default", Value: "DEFAULT"}
				p.tokSpan(dflt, p.curTok)
				param.ParameterValue = dflt
				p.nextToken()
			} else {
				// Parse the parameter value
				expr, err := p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
				param.ParameterValue = expr
			}
		} else {
			// Just a variable as value (not a named parameter)
			param.ParameterValue = p.varRefFromToken(varNameTok)
		}
	} else {
		// Check for bare identifier as IdentifierLiteral (e.g., EXEC sp_addtype birthday, datetime)
		// Only if it's not followed by . or ( which would indicate a column/function reference
		if p.curTok.Type == TokenIdent && !strings.HasPrefix(p.curTok.Literal, "@") {
			upper := strings.ToUpper(p.curTok.Literal)
			// Skip keywords that are expression starters
			isKeyword := upper == "NULL" || upper == "DEFAULT" || upper == "NOT" ||
				upper == "CASE" || upper == "EXISTS" || upper == "CAST" ||
				upper == "CONVERT" || upper == "COALESCE" || upper == "NULLIF"
			if !isKeyword && p.peekTok.Type != TokenDot && p.peekTok.Type != TokenLParen {
				// Plain identifier - treat as IdentifierLiteral
				quoteType := "NotQuoted"
				if strings.HasPrefix(p.curTok.Literal, "[") {
					quoteType = "SquareBracket"
				}
				pidLit := &ast.IdentifierLiteral{
					LiteralType: "Identifier",
					QuoteType:   quoteType,
					Value:       p.curTok.Literal,
				}
				p.tokSpan(pidLit, p.curTok)
				param.ParameterValue = pidLit
				p.nextToken()
			} else {
				// Regular value expression
				expr, err := p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
				param.ParameterValue = expr
			}
		} else {
			// Regular value expression
			expr, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			param.ParameterValue = expr
		}
	}

	// Check for OUTPUT modifier
	if strings.ToUpper(p.curTok.Literal) == "OUTPUT" || strings.ToUpper(p.curTok.Literal) == "OUT" {
		param.IsOutput = true
		p.nextToken()
	}

	return spanned(p, param, astStart), nil
}

func (p *Parser) isStatementTerminator() bool {
	switch p.curTok.Type {
	case TokenSelect, TokenInsert, TokenUpdate, TokenDelete, TokenDeclare,
		TokenIf, TokenWhile, TokenBegin, TokenEnd, TokenCreate, TokenAlter,
		TokenDrop, TokenExec, TokenExecute, TokenPrint, TokenThrow:
		return true
	}
	if p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "GO" {
		return true
	}
	return false
}

func (p *Parser) parseUpdateStatement() (*ast.UpdateStatement, error) {
	astStart := p.curTok

	// Consume UPDATE
	p.nextToken()

	stmt := &ast.UpdateStatement{
		UpdateSpecification: &ast.UpdateSpecification{},
	}

	// Check for TOP clause
	if p.curTok.Type == TokenTop {
		top, err := p.parseTopRowFilter()
		if err != nil {
			return nil, err
		}
		stmt.UpdateSpecification.TopRowFilter = top
	}

	// Parse target
	target, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	stmt.UpdateSpecification.Target = target

	// Expect SET
	if p.curTok.Type != TokenSet {
		return nil, fmt.Errorf("expected SET, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// Parse SET clauses
	setClauses, err := p.parseSetClauses()
	if err != nil {
		return nil, err
	}
	stmt.UpdateSpecification.SetClauses = setClauses

	// Parse optional FROM clause
	if p.curTok.Type == TokenFrom {
		fromClause, err := p.parseFromClause()
		if err != nil {
			return nil, err
		}
		stmt.UpdateSpecification.FromClause = fromClause
	}

	// Parse optional WHERE clause
	if p.curTok.Type == TokenWhere {
		whereClause, err := p.parseWhereClause()
		if err != nil {
			return nil, err
		}
		stmt.UpdateSpecification.WhereClause = whereClause
	}

	p.spanFrom(astStart, stmt.UpdateSpecification)

	// Parse optional OPTION clause
	if p.curTok.Type == TokenOption {
		hints, err := p.parseOptionClause()
		if err != nil {
			return nil, err
		}
		stmt.OptimizerHints = hints
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

// parseUpdateSpecification parses an UPDATE specification (used in DataModificationTableReference)
func (p *Parser) parseUpdateSpecification() (*ast.UpdateSpecification, error) {
	astStart := p.curTok

	// Consume UPDATE
	p.nextToken()

	spec := &ast.UpdateSpecification{}

	// Check for TOP clause
	if p.curTok.Type == TokenTop {
		top, err := p.parseTopRowFilter()
		if err != nil {
			return nil, err
		}
		spec.TopRowFilter = top
	}

	// Parse target
	target, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	spec.Target = target

	// Expect SET
	if p.curTok.Type != TokenSet {
		return nil, fmt.Errorf("expected SET, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// Parse SET clauses
	setClauses, err := p.parseSetClauses()
	if err != nil {
		return nil, err
	}
	spec.SetClauses = setClauses

	// Parse OUTPUT clauses (can have OUTPUT INTO followed by OUTPUT)
	for p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "OUTPUT" {
		outputClause, outputIntoClause, err := p.parseOutputClause()
		if err != nil {
			return nil, err
		}
		if outputIntoClause != nil {
			spec.OutputIntoClause = outputIntoClause
		}
		if outputClause != nil {
			spec.OutputClause = outputClause
		}
	}

	// Parse optional FROM clause
	if p.curTok.Type == TokenFrom {
		fromClause, err := p.parseFromClause()
		if err != nil {
			return nil, err
		}
		spec.FromClause = fromClause
	}

	// Parse optional WHERE clause
	if p.curTok.Type == TokenWhere {
		whereClause, err := p.parseWhereClause()
		if err != nil {
			return nil, err
		}
		spec.WhereClause = whereClause
	}

	return spanned(p, spec, astStart), nil
}

func (p *Parser) parseSetClauses() ([]ast.SetClause, error) {
	var clauses []ast.SetClause

	for {
		clause, err := p.parseSetClause()
		if err != nil {
			return nil, err
		}
		clauses = append(clauses, clause)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	return clauses, nil
}

func (p *Parser) parseSetClause() (ast.SetClause, error) {
	// First, try to detect if this is a function call set clause
	// e.g., SET a.b.c.d.func() or SET a.b.c.d.func(args)
	astStart := p.curTok

	// Variables start with @ and are never function call set clauses
	if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
		spanV90, spanErr90 := p.parseAssignmentSetClause()
		return spanned(p, spanV90, astStart), spanErr90
	}

	// Check for $ROWGUID pseudo-column - always assignment
	if p.curTok.Type == TokenIdent && strings.EqualFold(p.curTok.Literal, "$ROWGUID") {
		spanV91, spanErr91 := p.parseAssignmentSetClause()
		return spanned(p, spanV91, astStart), spanErr91
	}

	// Parse multi-part identifier and look ahead for ( or =
	identifiers := []*ast.Identifier{}
	for {
		if p.curTok.Type != TokenIdent && p.curTok.Type != TokenLBracket && !p.isKeywordAsIdentifier() {
			break
		}
		id := p.parseIdentifier()
		identifiers = append(identifiers, id)

		if p.curTok.Type != TokenDot {
			break
		}
		p.nextToken() // consume dot
	}

	if len(identifiers) == 0 {
		return nil, fmt.Errorf("expected identifier in SET clause")
	}

	// If followed by ( it's a function call set clause
	if p.curTok.Type == TokenLParen {
		// The last identifier is the function name, the rest form the call target
		if len(identifiers) < 2 {
			// Need at least object.func()
			return nil, fmt.Errorf("expected at least 2 identifiers for function call SET clause")
		}

		funcName := identifiers[len(identifiers)-1]
		targetIds := identifiers[:len(identifiers)-1]

		p.nextToken() // consume (

		// Parse parameters
		var params []ast.ScalarExpression
		if p.curTok.Type != TokenRParen {
			for {
				param, err := p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
				params = append(params, param)

				if p.curTok.Type != TokenComma {
					break
				}
				p.nextToken()
			}
		}

		if p.curTok.Type != TokenRParen {
			return nil, fmt.Errorf("expected ) in function call SET clause, got %s", p.curTok.Literal)
		}
		p.nextToken() // consume )

		fc := &ast.FunctionCall{
			CallTarget: &ast.MultiPartIdentifierCallTarget{
				MultiPartIdentifier: &ast.MultiPartIdentifier{
					Count:       len(targetIds),
					Identifiers: targetIds,
				},
			},
			FunctionName:     funcName,
			Parameters:       params,
			UniqueRowFilter:  "NotSpecified",
			WithArrayWrapper: false,
		}
		p.spanFrom(astStart, fc)

		return spanned(p, &ast.FunctionCallSetClause{MutatorFunction: fc}, astStart), nil
	}

	// Otherwise, it's an assignment set clause
	// Convert identifiers to ColumnReferenceExpression
	clause := &ast.AssignmentSetClause{
		AssignmentKind: "Equals",
		Column: &ast.ColumnReferenceExpression{
			ColumnType: "Regular",
			MultiPartIdentifier: &ast.MultiPartIdentifier{
				Count:       len(identifiers),
				Identifiers: identifiers,
			},
		},
	}

	if p.isCompoundAssignment() {
		clause.AssignmentKind = p.getAssignmentKind()
		p.nextToken()
	} else {
		return nil, fmt.Errorf("expected =, got %s", p.curTok.Literal)
	}

	val, err := p.parseScalarExpression()
	if err != nil {
		return nil, err
	}
	clause.NewValue = val

	return spanned(p, clause, astStart), nil
}

// isCompoundAssignment checks if the current token is a compound assignment operator
func (p *Parser) isCompoundAssignment() bool {
	switch p.curTok.Type {
	case TokenEquals, TokenConcatEquals, TokenPlusEquals, TokenMinusEquals,
		TokenStarEquals, TokenSlashEquals, TokenModuloEquals,
		TokenAndEquals, TokenOrEquals, TokenXorEquals:
		return true
	}
	return false
}

// getAssignmentKind returns the AssignmentKind for the current compound assignment token
func (p *Parser) getAssignmentKind() string {
	switch p.curTok.Type {
	case TokenEquals:
		return "Equals"
	case TokenConcatEquals:
		return "ConcatEquals"
	case TokenPlusEquals:
		return "AddEquals"
	case TokenMinusEquals:
		return "SubtractEquals"
	case TokenStarEquals:
		return "MultiplyEquals"
	case TokenSlashEquals:
		return "DivideEquals"
	case TokenModuloEquals:
		return "ModEquals"
	case TokenAndEquals:
		return "BitwiseAndEquals"
	case TokenOrEquals:
		return "BitwiseOrEquals"
	case TokenXorEquals:
		return "BitwiseXorEquals"
	}
	return "Equals"
}

func (p *Parser) parseAssignmentSetClause() (*ast.AssignmentSetClause, error) {
	astStart := p.curTok

	clause := &ast.AssignmentSetClause{AssignmentKind: "Equals"}

	// Could be @var = col = value, @var = value, @var ||= value, or col = value, col ||= value
	if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
		varNameTok := p.curTok
		p.nextToken()
		if p.isCompoundAssignment() {
			clause.AssignmentKind = p.getAssignmentKind()
			clause.Variable = p.varRefFromToken(varNameTok)
			p.nextToken()

			// Check if next is column = value or column ||= value (SET @a = col = value)
			if p.curTok.Type == TokenIdent && !strings.HasPrefix(p.curTok.Literal, "@") {
				// Could be @a = col = value, @a = col ||= value or @a = expr
				savedTok := p.curTok
				col, err := p.parseMultiPartIdentifierAsColumn()
				if err != nil {
					return nil, err
				}
				if p.isCompoundAssignment() {
					clause.AssignmentKind = p.getAssignmentKind()
					clause.Column = col
					p.nextToken()
					val, err := p.parseScalarExpression()
					if err != nil {
						return nil, err
					}
					clause.NewValue = val
					return spanned(p, clause, astStart), nil
				}
				// Restore and parse as expression - need different approach
				// The column was actually the value expression
				_ = savedTok
				clause.NewValue = &ast.ColumnReferenceExpression{
					ColumnType:          col.ColumnType,
					MultiPartIdentifier: col.MultiPartIdentifier,
				}
				return spanned(p, clause, astStart), nil
			}

			// Just @var = value or @var ||= value
			val, err := p.parseScalarExpression()
			if err != nil {
				return nil, err
			}
			clause.NewValue = val
			return spanned(p, clause, astStart), nil
		}
	}

	// Check for $ROWGUID pseudo-column
	if p.curTok.Type == TokenIdent && strings.EqualFold(p.curTok.Literal, "$ROWGUID") {
		clause.Column = &ast.ColumnReferenceExpression{
			ColumnType: "PseudoColumnRowGuid",
		}
		p.tokSpan(clause.Column, p.curTok)
		p.nextToken()
	} else {
		// col = value or col ||= value
		col, err := p.parseMultiPartIdentifierAsColumn()
		if err != nil {
			return nil, err
		}
		clause.Column = col
	}

	if p.isCompoundAssignment() {
		clause.AssignmentKind = p.getAssignmentKind()
		p.nextToken()
	} else {
		return nil, fmt.Errorf("expected =, got %s", p.curTok.Literal)
	}

	val, err := p.parseScalarExpression()
	if err != nil {
		return nil, err
	}
	clause.NewValue = val

	return spanned(p, clause, astStart), nil
}

func (p *Parser) parseDeleteStatement() (*ast.DeleteStatement, error) {
	astStart := p.curTok

	// Consume DELETE
	p.nextToken()

	stmt := &ast.DeleteStatement{
		DeleteSpecification: &ast.DeleteSpecification{},
	}

	// Parse optional TOP clause
	if p.curTok.Type == TokenTop {
		topRowFilter, err := p.parseTopRowFilter()
		if err != nil {
			return nil, err
		}
		stmt.DeleteSpecification.TopRowFilter = topRowFilter
	}

	// Skip optional FROM
	if p.curTok.Type == TokenFrom {
		p.nextToken()
	}

	// Parse target
	target, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	stmt.DeleteSpecification.Target = target

	// Parse OUTPUT clauses (can have OUTPUT INTO followed by OUTPUT)
	for p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "OUTPUT" {
		outputClause, outputIntoClause, err := p.parseOutputClause()
		if err != nil {
			return nil, err
		}
		if outputIntoClause != nil {
			stmt.DeleteSpecification.OutputIntoClause = outputIntoClause
		}
		if outputClause != nil {
			stmt.DeleteSpecification.OutputClause = outputClause
		}
	}

	// Parse optional FROM clause
	if p.curTok.Type == TokenFrom {
		fromClause, err := p.parseFromClause()
		if err != nil {
			return nil, err
		}
		stmt.DeleteSpecification.FromClause = fromClause
	}

	// Parse optional WHERE clause
	if p.curTok.Type == TokenWhere {
		whereClause, err := p.parseDeleteWhereClause()
		if err != nil {
			return nil, err
		}
		stmt.DeleteSpecification.WhereClause = whereClause
	}

	p.spanFrom(astStart, stmt.DeleteSpecification)

	// Parse optional OPTION clause
	if p.curTok.Type == TokenOption {
		hints, err := p.parseOptionClause()
		if err != nil {
			return nil, err
		}
		stmt.OptimizerHints = hints
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

// parseDeleteSpecification parses a DELETE specification (used in DataModificationTableReference)
func (p *Parser) parseDeleteSpecification() (*ast.DeleteSpecification, error) {
	astStart := p.curTok

	// Consume DELETE
	p.nextToken()

	spec := &ast.DeleteSpecification{}

	// Parse optional TOP clause
	if p.curTok.Type == TokenTop {
		topRowFilter, err := p.parseTopRowFilter()
		if err != nil {
			return nil, err
		}
		spec.TopRowFilter = topRowFilter
	}

	// Skip optional FROM
	if p.curTok.Type == TokenFrom {
		p.nextToken()
	}

	// Parse target
	target, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	spec.Target = target

	// Parse OUTPUT clauses (can have OUTPUT INTO followed by OUTPUT)
	for p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "OUTPUT" {
		outputClause, outputIntoClause, err := p.parseOutputClause()
		if err != nil {
			return nil, err
		}
		if outputIntoClause != nil {
			spec.OutputIntoClause = outputIntoClause
		}
		if outputClause != nil {
			spec.OutputClause = outputClause
		}
	}

	// Parse optional FROM clause
	if p.curTok.Type == TokenFrom {
		fromClause, err := p.parseFromClause()
		if err != nil {
			return nil, err
		}
		spec.FromClause = fromClause
	}

	// Parse optional WHERE clause
	if p.curTok.Type == TokenWhere {
		whereClause, err := p.parseDeleteWhereClause()
		if err != nil {
			return nil, err
		}
		spec.WhereClause = whereClause
	}

	return spanned(p, spec, astStart), nil
}

func (p *Parser) parseDeleteWhereClause() (*ast.WhereClause, error) {
	astStart := p.curTok

	// Consume WHERE
	p.nextToken()

	// Check for CURRENT OF cursor_name
	if p.curTok.Type == TokenCurrent {
		p.nextToken()
		if p.curTok.Type != TokenOf {
			return nil, fmt.Errorf("expected OF after CURRENT, got %s", p.curTok.Literal)
		}
		p.nextToken()

		// Parse cursor name
		nameTok := p.curTok
		cursorName := p.curTok.Literal
		ident := p.spanIdent(cursorName, "NotQuoted")
		p.tokSpan(ident, nameTok)
		iove := &ast.IdentifierOrValueExpression{
			Value:      cursorName,
			Identifier: ident,
		}
		p.tokSpan(iove, nameTok)
		cursorId := &ast.CursorId{
			IsGlobal: false,
			Name:     iove,
		}
		p.tokSpan(cursorId, nameTok)
		p.nextToken()

		return spanned(p, &ast.WhereClause{
			Cursor: cursorId,
		}, astStart), nil
	}

	condition, err := p.parseBooleanExpression()
	if err != nil {
		return nil, err
	}

	return spanned(p, &ast.WhereClause{SearchCondition: condition}, astStart), nil
}

func (p *Parser) parseInsertBulkStatement() (*ast.InsertBulkStatement, error) {
	astStart := p.curTok

	// Consume BULK
	p.nextToken()

	stmt := &ast.InsertBulkStatement{}

	// Parse table name
	son, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}
	stmt.To = son

	// Parse optional column definitions (col type [NULL|NOT NULL], ...)
	if p.curTok.Type == TokenLParen {
		colDefs, err := p.parseInsertBulkColumnDefinitions()
		if err != nil {
			return nil, err
		}
		stmt.ColumnDefinitions = colDefs
	}

	// Parse optional WITH clause
	if p.curTok.Type == TokenWith {
		options, err := p.parseBulkInsertOptions()
		if err != nil {
			return nil, err
		}
		stmt.Options = options
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

func (p *Parser) parseInsertBulkColumnDefinitions() ([]*ast.InsertBulkColumnDefinition, error) {
	// Consume (
	p.nextToken()

	var colDefs []*ast.InsertBulkColumnDefinition
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		colDef, err := p.parseInsertBulkColumnDefinition()
		if err != nil {
			return nil, err
		}
		colDefs = append(colDefs, colDef)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	if p.curTok.Type == TokenRParen {
		p.nextToken()
	}

	return colDefs, nil
}

func (p *Parser) parseInsertBulkColumnDefinition() (*ast.InsertBulkColumnDefinition, error) {
	astStart := p.curTok

	colDef := &ast.InsertBulkColumnDefinition{
		Column:      &ast.ColumnDefinitionBase{},
		NullNotNull: "Unspecified",
	}

	// Parse column name
	if p.curTok.Type != TokenIdent {
		return nil, fmt.Errorf("expected column name, got %s", p.curTok.Literal)
	}
	colDef.Column.ColumnIdentifier = p.parseIdentifier()

	// Check for data type or timestamp keyword
	if p.curTok.Type == TokenIdent {
		upperLit := strings.ToUpper(p.curTok.Literal)
		if upperLit == "TIMESTAMP" {
			// timestamp is a special case - no data type
			p.nextToken()
		} else {
			// Parse data type
			dataType, err := p.parseDataTypeReference()
			if err != nil {
				return nil, err
			}
			colDef.Column.DataType = dataType
		}
	} else if colDef.Column.DataType == nil {
		// If no data type was parsed, check if the column name is TIMESTAMP
		// This is a special case where TIMESTAMP alone is both the column name and type indicator
		if strings.ToUpper(colDef.Column.ColumnIdentifier.Value) == "TIMESTAMP" {
			colDef.Column.ColumnIdentifier.Value = "TIMESTAMP"
		}
	}

	// Check for NULL or NOT NULL
	if p.curTok.Type == TokenNull {
		colDef.NullNotNull = "Null"
		p.nextToken()
	} else if p.curTok.Type == TokenNot {
		p.nextToken()
		if p.curTok.Type == TokenNull {
			colDef.NullNotNull = "NotNull"
			p.nextToken()
		}
	}

	return spanned(p, colDef, astStart), nil
}

func (p *Parser) parseBulkInsertOptions() ([]ast.BulkInsertOption, error) {
	// Consume WITH
	p.nextToken()

	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( after WITH, got %s", p.curTok.Literal)
	}
	p.nextToken()

	var options []ast.BulkInsertOption
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		opt, err := p.parseBulkInsertOption()
		if err != nil {
			return nil, err
		}
		options = append(options, opt)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	if p.curTok.Type == TokenRParen {
		p.nextToken()
	}

	return options, nil
}

func (p *Parser) parseBulkInsertOption() (ast.BulkInsertOption, error) {
	astStart := p.curTok

	if p.curTok.Type != TokenIdent && p.curTok.Type != TokenOrder {
		return nil, fmt.Errorf("expected option name, got %s", p.curTok.Literal)
	}

	optionName := strings.ToUpper(p.curTok.Literal)
	p.nextToken()

	// Handle ORDER option specially
	if optionName == "ORDER" {
		spanV92, spanErr92 := p.parseOrderBulkInsertOption()
		return spanned(p, spanV92, astStart), spanErr92
	}

	// Map option names to OptionKind values
	optionKindMap := map[string]string{
		"CHECK_CONSTRAINTS":   "CheckConstraints",
		"FIRE_TRIGGERS":       "FireTriggers",
		"KEEPNULLS":           "KeepNulls",
		"TABLOCK":             "TabLock",
		"NO_TRIGGERS":         "NoTriggers",
		"KEEPIDENTITY":        "KeepIdentity",
		"INCLUDE_HIDDEN":      "IncludeHidden",
		"BATCHSIZE":           "BatchSize",
		"CODEPAGE":            "CodePage",
		"DATAFILETYPE":        "DataFileType",
		"FIELDTERMINATOR":     "FieldTerminator",
		"FIRSTROW":            "FirstRow",
		"FORMATFILE":          "FormatFile",
		"KILOBYTES_PER_BATCH": "KilobytesPerBatch",
		"LASTROW":             "LastRow",
		"MAXERRORS":           "MaxErrors",
		"ROWTERMINATOR":       "RowTerminator",
		"ROWS_PER_BATCH":      "RowsPerBatch",
		"ERRORFILE":           "ErrorFile",
		"FORMAT":              "DataFileFormat",
		"ESCAPECHAR":          "EscapeChar",
		"FIELDQUOTE":          "FieldQuote",
	}

	optionKind := optionKindMap[optionName]
	if optionKind == "" {
		optionKind = optionName
	}

	// Check for = value
	if p.curTok.Type == TokenEquals {
		p.nextToken()
		value, err := p.parseScalarExpression()
		if err != nil {
			return nil, err
		}
		lbo := spanned(p, &ast.LiteralBulkInsertOption{
			OptionKind: optionKind,
			Value:      value,
		}, astStart)
		// ScriptDom spans HEADER_ROW and ROWSET_OPTIONS on the keyword only.
		if optionKind == "HeaderRow" || optionKind == "RowsetOptions" {
			p.tokSpan(lbo, astStart)
		}
		return lbo, nil
	}

	// Simple option without value
	return spanned(p, &ast.BulkInsertOptionBase{
		OptionKind: optionKind,
	}, astStart), nil
}

func (p *Parser) parseOrderBulkInsertOption() (*ast.OrderBulkInsertOption, error) {
	astStart := p.curTok

	opt := &ast.OrderBulkInsertOption{
		OptionKind: "Order",
	}

	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( after ORDER, got %s", p.curTok.Literal)
	}
	p.nextToken()

	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		colStart := p.curTok
		col, err := p.parseMultiPartIdentifierAsColumn()
		if err != nil {
			return nil, err
		}

		sortOrder := ast.SortOrderNotSpecified
		if p.curTok.Type == TokenAsc {
			sortOrder = ast.SortOrderAscending
			p.nextToken()
		} else if p.curTok.Type == TokenDesc {
			sortOrder = ast.SortOrderDescending
			p.nextToken()
		}

		cws := &ast.ColumnWithSortOrder{
			Column:    col,
			SortOrder: sortOrder,
		}
		p.spanFrom(colStart, cws)
		opt.Columns = append(opt.Columns, cws)

		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}

	if p.curTok.Type == TokenRParen {
		p.nextToken()
	}

	return spanned(p, opt, astStart), nil
}

func (p *Parser) parseBulkInsertStatement() (*ast.BulkInsertStatement, error) {
	astStart := p.curTok

	// BULK has already been consumed, now we expect INSERT
	if p.curTok.Type != TokenInsert {
		return nil, fmt.Errorf("expected INSERT after BULK, got %s", p.curTok.Literal)
	}
	p.nextToken()

	stmt := &ast.BulkInsertStatement{}

	// Parse table name
	son, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}
	stmt.To = son

	// Expect FROM
	if p.curTok.Type != TokenFrom {
		return nil, fmt.Errorf("expected FROM, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// Parse FROM expression (string or identifier)
	fromExpr, err := p.parseIdentifierOrValueExpression()
	if err != nil {
		return nil, err
	}
	stmt.From = fromExpr

	// Parse optional WITH clause
	if p.curTok.Type == TokenWith {
		options, err := p.parseBulkInsertOptions()
		if err != nil {
			return nil, err
		}
		stmt.Options = options
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

func (p *Parser) parseIdentifierOrValueExpression() (*ast.IdentifierOrValueExpression, error) {
	astStart := p.curTok

	result := &ast.IdentifierOrValueExpression{}

	if p.curTok.Type == TokenString || p.curTok.Type == TokenNationalString {
		// String literal
		strLit, _ := p.parseStringLiteral()
		result.Value = strLit.Value
		result.ValueExpression = strLit
	} else if p.curTok.Type == TokenNumber {
		// Integer literal
		result.Value = p.curTok.Literal
		result.ValueExpression = p.intLitFromToken(p.curTok)
		p.nextToken()
	} else if p.curTok.Type == TokenBinary {
		// Binary/hex literal
		result.Value = p.curTok.Literal
		bl := &ast.BinaryLiteral{
			LiteralType:   "Binary",
			IsLargeObject: false,
			Value:         p.curTok.Literal,
		}
		p.tokSpan(bl, p.curTok)
		result.ValueExpression = bl
		p.nextToken()
	} else if p.curTok.Type == TokenIdent {
		// Identifier - use parseIdentifier to handle bracketed identifiers properly
		ident := p.parseIdentifier()
		result.Value = ident.Value
		result.Identifier = ident
	} else if p.curTok.Type == TokenEOF {
		// Handle incomplete statement - return empty identifier
		result.Value = ""
		result.Identifier = p.spanIdent("", "NotQuoted")
	} else {
		return nil, fmt.Errorf("expected identifier or value, got %s", p.curTok.Literal)
	}

	return spanned(p, result, astStart), nil
}

// parseUpdateOrUpdateStatisticsStatement routes to UPDATE or UPDATE STATISTICS.
func (p *Parser) parseUpdateOrUpdateStatisticsStatement() (ast.Statement, error) {
	astStart := p.curTok

	// Consume UPDATE
	p.nextToken()

	// Check for UPDATE STATISTICS
	if p.curTok.Type == TokenStats || strings.ToUpper(p.curTok.Literal) == "STATISTICS" {
		spanV93, spanErr93 := p.parseUpdateStatisticsStatementContinued()
		return spanned(p, spanV93, astStart), spanErr93
	}

	// Otherwise, parse normal UPDATE statement
	stmt := &ast.UpdateStatement{
		UpdateSpecification: &ast.UpdateSpecification{},
	}

	// Check for TOP clause
	if p.curTok.Type == TokenTop {
		top, err := p.parseTopRowFilter()
		if err != nil {
			return nil, err
		}
		stmt.UpdateSpecification.TopRowFilter = top
	}

	// Parse target
	target, err := p.parseDMLTarget()
	if err != nil {
		return nil, err
	}
	stmt.UpdateSpecification.Target = target

	// Expect SET
	if p.curTok.Type != TokenSet {
		return nil, fmt.Errorf("expected SET, got %s", p.curTok.Literal)
	}
	p.nextToken()

	// Parse SET clauses
	setClauses, err := p.parseSetClauses()
	if err != nil {
		return nil, err
	}
	stmt.UpdateSpecification.SetClauses = setClauses

	// Parse OUTPUT clauses (can have OUTPUT INTO followed by OUTPUT)
	for p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "OUTPUT" {
		outputClause, outputIntoClause, err := p.parseOutputClause()
		if err != nil {
			return nil, err
		}
		if outputIntoClause != nil {
			stmt.UpdateSpecification.OutputIntoClause = outputIntoClause
		}
		if outputClause != nil {
			stmt.UpdateSpecification.OutputClause = outputClause
		}
	}

	// Parse optional FROM clause
	if p.curTok.Type == TokenFrom {
		fromClause, err := p.parseFromClause()
		if err != nil {
			return nil, err
		}
		stmt.UpdateSpecification.FromClause = fromClause
	}

	// Parse optional WHERE clause
	if p.curTok.Type == TokenWhere {
		whereClause, err := p.parseWhereClause()
		if err != nil {
			return nil, err
		}
		stmt.UpdateSpecification.WhereClause = whereClause
	}

	p.spanFrom(astStart, stmt.UpdateSpecification)

	// Parse optional OPTION clause
	if p.curTok.Type == TokenOption {
		hints, err := p.parseOptionClause()
		if err != nil {
			return nil, err
		}
		stmt.OptimizerHints = hints
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

// parseUpdateStatisticsStatementContinued parses UPDATE STATISTICS after consuming UPDATE.
func (p *Parser) parseUpdateStatisticsStatementContinued() (*ast.UpdateStatisticsStatement, error) {
	astStart := p.curTok

	// Consume STATISTICS
	p.nextToken()

	stmt := &ast.UpdateStatisticsStatement{}

	// Parse table name
	schemaObjectName, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}
	stmt.SchemaObjectName = schemaObjectName

	// Parse optional SubElements (stat/index names)
	// Can be either in parentheses: (c1, c2, c3) or a single identifier: st1
	if p.curTok.Type == TokenLParen {
		p.nextToken() // consume (
		for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
			ident := p.parseIdentifier()
			stmt.SubElements = append(stmt.SubElements, ident)
			if p.curTok.Type == TokenComma {
				p.nextToken()
			}
		}
		if p.curTok.Type == TokenRParen {
			p.nextToken() // consume )
		}
	} else if p.curTok.Type == TokenIdent {
		// Single identifier without parentheses
		ident := p.parseIdentifier()
		stmt.SubElements = append(stmt.SubElements, ident)
	}

	// Parse optional WITH clause
	if p.curTok.Type == TokenWith {
		p.nextToken() // consume WITH

		for p.curTok.Type != TokenSemicolon && p.curTok.Type != TokenEOF {
			optTok := p.curTok
			lenBefore := len(stmt.StatisticsOptions)
			optionName := strings.ToUpper(p.curTok.Literal)
			p.nextToken() // consume option name

			switch optionName {
			case "ALL":
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.SimpleStatisticsOption{
					OptionKind: "All",
				})
			case "FULLSCAN":
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.SimpleStatisticsOption{
					OptionKind: "FullScan",
				})
			case "NORECOMPUTE":
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.SimpleStatisticsOption{
					OptionKind: "NoRecompute",
				})
			case "COLUMNS":
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.SimpleStatisticsOption{
					OptionKind: "Columns",
				})
			case "INDEX":
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.SimpleStatisticsOption{
					OptionKind: "Index",
				})
			case "ROWCOUNT":
				// Parse = value
				if p.curTok.Type == TokenEquals {
					p.nextToken()
				}
				val := p.curTok.Literal
				valTok := p.curTok
				p.nextToken()
				// Use NumericLiteral for very large numbers, IntegerLiteral otherwise
				var literal ast.ScalarExpression
				if len(val) > 18 { // Numbers > 18 digits are likely > MaxInt64
					nl := &ast.NumericLiteral{LiteralType: "Numeric", Value: val}
					p.tokSpan(nl, valTok)
					literal = nl
				} else {
					il := &ast.IntegerLiteral{LiteralType: "Integer", Value: val}
					p.tokSpan(il, valTok)
					literal = il
				}
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.LiteralStatisticsOption{
					OptionKind: "RowCount",
					Literal:    literal,
				})
			case "PAGECOUNT":
				// Parse = value
				if p.curTok.Type == TokenEquals {
					p.nextToken()
				}
				val := p.curTok.Literal
				valTok := p.curTok
				p.nextToken()
				// Use NumericLiteral for very large numbers, IntegerLiteral otherwise
				var literal ast.ScalarExpression
				if len(val) > 18 { // Numbers > 18 digits are likely > MaxInt64
					nl := &ast.NumericLiteral{LiteralType: "Numeric", Value: val}
					p.tokSpan(nl, valTok)
					literal = nl
				} else {
					il := &ast.IntegerLiteral{LiteralType: "Integer", Value: val}
					p.tokSpan(il, valTok)
					literal = il
				}
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.LiteralStatisticsOption{
					OptionKind: "PageCount",
					Literal:    literal,
				})
			case "SAMPLE":
				// Parse number PERCENT/ROWS
				value, err := p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
				mode := strings.ToUpper(p.curTok.Literal)
				p.nextToken() // consume PERCENT or ROWS
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.LiteralStatisticsOption{
					OptionKind: "Sample" + strings.Title(strings.ToLower(mode)),
					Literal:    value,
				})
			case "RESAMPLE":
				resampleOpt := &ast.ResampleStatisticsOption{
					OptionKind: "Resample",
				}
				// Check for ON PARTITIONS
				if p.curTok.Type == TokenOn {
					p.nextToken() // consume ON
					if p.curTok.Type == TokenIdent && strings.ToUpper(p.curTok.Literal) == "PARTITIONS" {
						p.nextToken() // consume PARTITIONS
						if p.curTok.Type == TokenLParen {
							p.nextToken() // consume (
							for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
								// Parse partition range: number or number TO number
								// Just parse the literal value directly
								fromVal := p.intLitFromToken(p.curTok)
								p.nextToken() // consume the number
								partRange := &ast.StatisticsPartitionRange{
									From: fromVal,
								}
								// Check for TO (TokenTo)
								if p.curTok.Type == TokenTo {
									p.nextToken() // consume TO
									toVal := p.intLitFromToken(p.curTok)
									p.nextToken() // consume the number
									partRange.To = toVal
								}
								resampleOpt.Partitions = append(resampleOpt.Partitions, partRange)
								if p.curTok.Type == TokenComma {
									p.nextToken()
								}
							}
							if p.curTok.Type == TokenRParen {
								p.nextToken() // consume )
							}
						}
					}
				}
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, resampleOpt)
			case "PERSIST_SAMPLE_PERCENT":
				if p.curTok.Type == TokenEquals {
					p.nextToken()
					state := strings.ToUpper(p.curTok.Literal)
					optionState := "On"
					if state == "OFF" {
						optionState = "Off"
					}
					p.nextToken()
					stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.OnOffStatisticsOption{
						OptionKind:  "PersistSamplePercent",
						OptionState: optionState,
					})
				} else {
					stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.OnOffStatisticsOption{
						OptionKind:  "PersistSamplePercent",
						OptionState: "On",
					})
				}
			case "INCREMENTAL":
				if p.curTok.Type == TokenEquals {
					p.nextToken()
					state := strings.ToUpper(p.curTok.Literal)
					optionState := "On"
					if state == "OFF" {
						optionState = "Off"
					}
					p.nextToken()
					stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.OnOffStatisticsOption{
						OptionKind:  "Incremental",
						OptionState: optionState,
					})
				} else {
					stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.OnOffStatisticsOption{
						OptionKind:  "Incremental",
						OptionState: "On",
					})
				}
			case "STATS_STREAM":
				// Parse = value (binary literal)
				if p.curTok.Type == TokenEquals {
					p.nextToken()
				}
				val := p.curTok.Literal
				bl := &ast.BinaryLiteral{
					LiteralType:   "Binary",
					Value:         val,
					IsLargeObject: false,
				}
				p.tokSpan(bl, p.curTok)
				p.nextToken()
				stmt.StatisticsOptions = append(stmt.StatisticsOptions, &ast.LiteralStatisticsOption{
					OptionKind: "StatsStream",
					Literal:    bl,
				})
			default:
				// Unknown option, skip
			}

			if len(stmt.StatisticsOptions) > lenBefore {
				last := stmt.StatisticsOptions[len(stmt.StatisticsOptions)-1]
				switch o := last.(type) {
				case *ast.SimpleStatisticsOption:
					// ScriptDom spans keyword-only options on their keyword.
					p.tokSpan(o, optTok)
				case *ast.LiteralStatisticsOption:
					if o.OptionKind == "RowCount" || o.OptionKind == "PageCount" {
						p.spanFrom(optTok, o)
					} else {
						// SAMPLE n PERCENT/ROWS and STATS_STREAM span from the value.
						p.spanFromChild(o, o.Literal)
					}
				default:
					if sp, ok := last.(spannable); ok {
						p.spanFrom(optTok, sp)
					}
				}
			}

			if p.curTok.Type == TokenComma {
				p.nextToken()
			} else {
				break
			}
		}
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

// parseOutputClause parses an OUTPUT clause (with optional INTO).
// Returns (outputClause, outputIntoClause, error).
// If INTO is present, outputIntoClause is set; otherwise outputClause is set.
func (p *Parser) parseOutputClause() (*ast.OutputClause, *ast.OutputIntoClause, error) {
	outputTok := p.curTok
	// Consume OUTPUT
	p.nextToken()

	// Parse select columns
	var selectColumns []ast.SelectElement
	for {
		elem, err := p.parseSelectElement()
		if err != nil {
			return nil, nil, err
		}
		selectColumns = append(selectColumns, elem)

		if p.curTok.Type == TokenComma {
			p.nextToken()
		} else {
			break
		}
	}

	// Check for INTO
	if p.curTok.Type == TokenInto {
		p.nextToken() // consume INTO

		// Parse target table (variable or table name)
		var intoTable ast.TableReference
		if p.curTok.Type == TokenIdent && strings.HasPrefix(p.curTok.Literal, "@") {
			nameTok := p.curTok
			p.nextToken()
			vtr := &ast.VariableTableReference{
				Variable: p.varRefFromToken(nameTok),
				ForPath:  false,
			}
			p.tokSpan(vtr, nameTok)
			intoTable = vtr
		} else {
			son, err := p.parseSchemaObjectName()
			if err != nil {
				return nil, nil, err
			}
			intoTable = &ast.NamedTableReference{
				SchemaObject: son,
				ForPath:      false,
			}
		}

		// Parse optional column list
		var intoColumns []*ast.ColumnReferenceExpression
		if p.curTok.Type == TokenLParen {
			p.nextToken() // consume (
			for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
				colRef := &ast.ColumnReferenceExpression{
					ColumnType: "Regular",
					MultiPartIdentifier: &ast.MultiPartIdentifier{
						Identifiers: []*ast.Identifier{p.parseIdentifier()},
					},
				}
				colRef.MultiPartIdentifier.Count = len(colRef.MultiPartIdentifier.Identifiers)
				intoColumns = append(intoColumns, colRef)

				if p.curTok.Type == TokenComma {
					p.nextToken()
				} else {
					break
				}
			}
			if p.curTok.Type == TokenRParen {
				p.nextToken()
			}
		}

		oic := &ast.OutputIntoClause{
			SelectColumns:    selectColumns,
			IntoTable:        intoTable,
			IntoTableColumns: intoColumns,
		}
		p.spanFrom(outputTok, oic)
		return nil, oic, nil
	}

	oc := &ast.OutputClause{
		SelectColumns: selectColumns,
	}
	p.spanFrom(outputTok, oc)
	return oc, nil, nil
}

// parseCopyStatement parses COPY INTO statement for Azure Synapse Analytics
func (p *Parser) parseCopyStatement() (*ast.CopyStatement, error) {
	astStart := p.curTok

	// Consume COPY
	p.nextToken()

	stmt := &ast.CopyStatement{}

	// Expect INTO
	if strings.ToUpper(p.curTok.Literal) == "INTO" {
		p.nextToken() // consume INTO
	}

	// Parse target table name
	tableName, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}
	stmt.Into = tableName

	// Parse optional column list with defaults: (col1 DEFAULT 'value' 1, col2 DEFAULT 2 3)
	if p.curTok.Type == TokenLParen {
		p.nextToken() // consume (
		columnOpts := &ast.ListTypeCopyOption{}
		firstColTok := p.curTok
		for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
			colTok := p.curTok
			colOpt := &ast.CopyColumnOption{}
			colOpt.ColumnName = p.parseIdentifier()

			// Check for DEFAULT
			if strings.ToUpper(p.curTok.Literal) == "DEFAULT" {
				p.nextToken() // consume DEFAULT
				defValue, err := p.parseScalarExpression()
				if err != nil {
					return nil, err
				}
				colOpt.DefaultValue = defValue
			}

			// Parse field number (integer)
			if p.curTok.Type == TokenNumber {
				colOpt.FieldNumber = p.intLitFromToken(p.curTok)
				p.nextToken()
			}

			p.spanFrom(colTok, colOpt)
			columnOpts.Options = append(columnOpts.Options, colOpt)

			if p.curTok.Type == TokenComma {
				p.nextToken()
			} else {
				break
			}
		}
		if p.curTok.Type == TokenRParen {
			p.nextToken() // consume )
		}
		// Add column options as an option
		if len(columnOpts.Options) > 0 {
			// ScriptDom spans the option over the list contents, excluding
			// the parens.
			p.spanFrom(firstColTok, columnOpts)
			if last, ok := any(columnOpts.Options[len(columnOpts.Options)-1]).(spannable); ok && last.Frag().HasSpan() && columnOpts.Frag().HasSpan() {
				columnOpts.Frag().FragmentLength = last.Frag().EndOffset() - columnOpts.Frag().StartOffset
			}
			colCopyOpt := &ast.CopyOption{
				Kind:  "ColumnOptions",
				Value: columnOpts,
			}
			*colCopyOpt.Frag() = *columnOpts.Frag()
			colCopyOpt.Frag().Pin()
			stmt.Options = append(stmt.Options, colCopyOpt)
		}
	}

	// Expect FROM
	if strings.ToUpper(p.curTok.Literal) == "FROM" {
		p.nextToken() // consume FROM
	}

	// Parse source URLs (comma-separated string literals)
	for {
		if p.curTok.Type == TokenString || p.curTok.Type == TokenNationalString {
			strLit, err := p.parseStringLiteral()
			if err != nil {
				return nil, err
			}
			stmt.From = append(stmt.From, strLit)
		}
		if p.curTok.Type == TokenComma {
			p.nextToken()
		} else {
			break
		}
	}

	// Parse WITH clause if present
	if p.curTok.Type == TokenWith {
		p.nextToken() // consume WITH
		if p.curTok.Type == TokenLParen {
			p.nextToken() // consume (
		}

		for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF && p.curTok.Type != TokenSemicolon {
			opt, err := p.parseCopyOption()
			if err != nil {
				return nil, err
			}
			if opt != nil {
				stmt.Options = append(stmt.Options, opt)
			}

			if p.curTok.Type == TokenComma {
				p.nextToken()
			} else {
				break
			}
		}

		if p.curTok.Type == TokenRParen {
			p.nextToken() // consume )
		}
	}

	// Skip optional semicolon
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}

	return spanned(p, stmt, astStart), nil
}

// parseCopyOption parses a single COPY option
func (p *Parser) parseCopyOption() (*ast.CopyOption, error) {
	astStart := p.curTok

	opt := &ast.CopyOption{}

	// Get option name
	optName := p.curTok.Literal
	opt.Kind = optName
	p.nextToken()

	// Handle = sign
	if p.curTok.Type == TokenEquals {
		p.nextToken() // consume =
	}

	// Check for credential option (Identity = ..., Secret = ...)
	if strings.ToUpper(optName) == "CREDENTIAL" || strings.ToUpper(optName) == "ERRORFILE_CREDENTIAL" {
		credOpt := &ast.CopyCredentialOption{}
		// Expect (
		if p.curTok.Type == TokenLParen {
			p.nextToken() // consume (
		}
		// Parse Identity = '...'
		for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
			keyName := strings.ToUpper(p.curTok.Literal)
			p.nextToken()
			if p.curTok.Type == TokenEquals {
				p.nextToken() // consume =
			}
			if keyName == "IDENTITY" {
				strLit, _ := p.parseStringLiteral()
				credOpt.Identity = strLit
			} else if keyName == "SECRET" {
				strLit, _ := p.parseStringLiteral()
				credOpt.Secret = strLit
			}
			if p.curTok.Type == TokenComma {
				p.nextToken()
			} else {
				break
			}
		}
		if p.curTok.Type == TokenRParen {
			p.nextToken() // consume )
		}
		// ScriptDom spans credential options from the identity value through
		// the last value token (excluding the parens).
		first, ok1 := any(credOpt.Identity).(spannable)
		lastExpr := credOpt.Secret
		if lastExpr == nil {
			lastExpr = credOpt.Identity
		}
		last, ok2 := any(lastExpr).(spannable)
		if ok1 && ok2 && first != nil && last != nil && first.Frag().HasSpan() && last.Frag().HasSpan() {
			ff, lf := first.Frag(), last.Frag()
			credOpt.SetSpan(ff.StartOffset, lf.EndOffset()-ff.StartOffset, ff.StartLine, ff.StartColumn)
			*opt.Frag() = *credOpt.Frag()
			opt.Frag().Pin()
		}
		opt.Value = credOpt
	} else {
		// Single value option
		singleOpt := &ast.SingleValueTypeCopyOption{}
		idOrVal := &ast.IdentifierOrValueExpression{}

		if p.curTok.Type == TokenString || p.curTok.Type == TokenNationalString {
			strLit, _ := p.parseStringLiteral()
			// Extract value without quotes
			val := strLit.Value
			idOrVal.Value = val
			idOrVal.ValueExpression = strLit
		} else if p.curTok.Type == TokenNumber {
			val := p.curTok.Literal
			idOrVal.Value = val
			idOrVal.ValueExpression = p.intLitFromToken(p.curTok)
			p.nextToken()
		} else {
			// Identifier value (like FILEFORMAT, GZIP, etc.)
			val := p.curTok.Literal
			idOrVal.Value = val
			idOrVal.Identifier = p.spanIdent(val, "NotQuoted")
			p.nextToken()
		}
		singleOpt.SingleValue = idOrVal
		opt.Value = singleOpt
	}

	// ScriptDom positions COPY options on their value.
	switch v := opt.Value.(type) {
	case *ast.SingleValueTypeCopyOption:
		if v.SingleValue != nil {
			if ve, ok := any(v.SingleValue.ValueExpression).(spannable); ok && ve != nil && ve.Frag().HasSpan() {
				*opt.Frag() = *ve.Frag()
			} else if v.SingleValue.Identifier != nil && v.SingleValue.Identifier.Frag().HasSpan() {
				*opt.Frag() = *v.SingleValue.Identifier.Frag()
			}
			if opt.Frag().HasSpan() {
				*v.Frag() = *opt.Frag()
				*v.SingleValue.Frag() = *opt.Frag()
			}
		}
	}
	if opt.Frag().HasSpan() {
		opt.Frag().Pin()
		return opt, nil
	}
	return spanned(p, opt, astStart), nil
}

// parseWithCtesAndXmlNamespaces parses a WITH clause (XMLNAMESPACES,
// CHANGE_TRACKING_CONTEXT and common table expressions). The current token
// must be WITH.
func (p *Parser) parseWithCtesAndXmlNamespaces() (*ast.WithCtesAndXmlNamespaces, error) {
	astStart := p.curTok

	// Consume WITH
	p.nextToken()

	withClause := &ast.WithCtesAndXmlNamespaces{}

	// Parse XMLNAMESPACES, CHANGE_TRACKING_CONTEXT or CTEs
	for {
		if strings.ToUpper(p.curTok.Literal) == "XMLNAMESPACES" {
			p.nextToken() // consume XMLNAMESPACES
			xmlNs := &ast.XmlNamespaces{}
			if p.curTok.Type == TokenLParen {
				p.nextToken() // consume (
				// ScriptDom spans XMLNAMESPACES from the first element
				// through the closing paren.
				firstElemTok := p.curTok
				for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
					elemTok := p.curTok
					// Check for DEFAULT element
					if strings.ToUpper(p.curTok.Literal) == "DEFAULT" {
						p.nextToken() // consume DEFAULT
						strLit, _ := p.parseStringLiteral()
						elem := &ast.XmlNamespacesDefaultElement{String: strLit}
						p.spanFrom(elemTok, elem)
						xmlNs.XmlNamespacesElements = append(xmlNs.XmlNamespacesElements, elem)
					} else {
						// Alias element: string AS identifier
						strLit, _ := p.parseStringLiteral()
						elem := &ast.XmlNamespacesAliasElement{String: strLit}
						if p.curTok.Type == TokenAs {
							p.nextToken() // consume AS
							elem.Identifier = p.parseIdentifier()
						}
						p.spanFrom(elemTok, elem)
						xmlNs.XmlNamespacesElements = append(xmlNs.XmlNamespacesElements, elem)
					}
					if p.curTok.Type == TokenComma {
						p.nextToken()
					} else {
						break
					}
				}
				if p.curTok.Type == TokenRParen {
					p.nextToken() // consume )
				}
				p.spanFrom(firstElemTok, xmlNs)
			}
			withClause.XmlNamespaces = xmlNs
		} else if strings.ToUpper(p.curTok.Literal) == "CHANGE_TRACKING_CONTEXT" {
			p.nextToken() // consume CHANGE_TRACKING_CONTEXT
			if p.curTok.Type == TokenLParen {
				p.nextToken() // consume (
				expr, _ := p.parseScalarExpression()
				withClause.ChangeTrackingContext = expr
				if p.curTok.Type == TokenRParen {
					p.nextToken() // consume )
				}
			}
		} else if p.curTok.Type == TokenIdent || p.curTok.Type == TokenLBracket {
			// Parse CTE: name (columns) AS (query)
			cteTok := p.curTok
			cte := &ast.CommonTableExpression{
				ExpressionName: p.parseIdentifier(),
			}

			// Parse optional column list
			if p.curTok.Type == TokenLParen {
				p.nextToken() // consume (
				for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
					cte.Columns = append(cte.Columns, p.parseIdentifier())
					if p.curTok.Type == TokenComma {
						p.nextToken()
					}
				}
				if p.curTok.Type == TokenRParen {
					p.nextToken() // consume )
				}
			}

			// Expect AS
			if p.curTok.Type == TokenAs {
				p.nextToken() // consume AS
			}

			// Parse query in parentheses
			if p.curTok.Type == TokenLParen {
				p.nextToken() // consume (
				// A CTE body may itself start with a WITH clause (nested
				// CTEs, Fabric DW).
				if p.curTok.Type == TokenWith {
					nested, err := p.parseWithCtesAndXmlNamespaces()
					if err != nil {
						return nil, err
					}
					cte.WithCtesAndXmlNamespaces = nested
				}
				queryExpr, err := p.parseQueryExpression()
				if err != nil {
					return nil, err
				}
				cte.QueryExpression = queryExpr
				if p.curTok.Type == TokenRParen {
					p.nextToken() // consume )
				}
			}

			p.spanFrom(cteTok, cte)
			withClause.CommonTableExpressions = append(withClause.CommonTableExpressions, cte)
		} else {
			break
		}

		// Check for comma (more CTEs or XMLNAMESPACES followed by CTEs)
		if p.curTok.Type == TokenComma {
			p.nextToken()
		} else {
			break
		}
	}

	// The WITH clause spans from the WITH keyword through the last CTE.
	p.spanFrom(astStart, withClause)

	return withClause, nil
}
