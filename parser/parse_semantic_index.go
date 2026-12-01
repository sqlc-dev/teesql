package parser

import (
	"fmt"
	"strings"

	"github.com/sqlc-dev/teesql/ast"
)

// spanToByte spans n from start through endByte (a byte offset one past the
// last character).
func (p *Parser) spanToByte(start Token, endByte int, n spannable) {
	if endByte <= start.Pos {
		return
	}
	su, sl, sc := p.srcMap.at(start.Pos)
	eu, _, _ := p.srcMap.at(endByte)
	n.SetSpan(su, eu-su, sl, sc)
}

// parseCreateSemanticIndexStatement parses CREATE SEMANTIC INDEX. The current
// token is SEMANTIC.
func (p *Parser) parseCreateSemanticIndexStatement() (*ast.CreateSemanticIndexStatement, error) {
	p.nextToken() // SEMANTIC
	p.nextToken() // INDEX
	stmt := &ast.CreateSemanticIndexStatement{Name: p.parseIdentifier()}
	if p.curTok.Type != TokenOn {
		return nil, fmt.Errorf("expected ON in CREATE SEMANTIC INDEX, got %s", p.curTok.Literal)
	}
	p.nextToken()
	onName, err := p.parseSchemaObjectName()
	if err != nil {
		return nil, err
	}
	stmt.OnName = onName
	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( in CREATE SEMANTIC INDEX, got %s", p.curTok.Literal)
	}
	p.nextToken()
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		col, err := p.parseSemanticIndexColumn()
		if err != nil {
			return nil, err
		}
		stmt.Columns = append(stmt.Columns, col)
		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}
	p.nextToken() // )

	if p.curTok.Type == TokenWith && p.peekTok.Type == TokenLParen {
		p.nextToken() // WITH
		p.nextToken() // (
		for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
			if err := p.parseSemanticIndexOption(stmt); err != nil {
				return nil, err
			}
			if p.curTok.Type != TokenComma {
				break
			}
			p.nextToken()
		}
		p.nextToken() // )
	}

	if p.curTok.Type == TokenOn {
		p.nextToken()
		fg, err := p.parseFileGroupOrPartitionScheme()
		if err != nil {
			return nil, err
		}
		stmt.OnFileGroupOrPartitionScheme = fg
	}
	if p.curTok.Type == TokenSemicolon {
		p.nextToken()
	}
	return stmt, nil
}

func (p *Parser) parseSemanticIndexColumn() (*ast.SemanticIndexColumn, error) {
	startTok := p.curTok
	col := &ast.SemanticIndexColumn{ColumnName: p.parseIdentifier(), SearchType: "NotSpecified"}
	lastChildEnd := p.prevEndByte
	for {
		switch strings.ToUpper(p.curTok.Literal) {
		case "SEARCH_TYPE":
			p.nextToken()
			if p.curTok.Type == TokenEquals {
				p.nextToken()
			}
			switch strings.ToUpper(p.curTok.Literal) {
			case "VECTOR":
				col.SearchType = "Vector"
			case "FULLTEXT":
				col.SearchType = "Fulltext"
			case "HYBRID":
				col.SearchType = "Hybrid"
			}
			p.nextToken()
			continue
		case "TYPE":
			p.nextToken() // TYPE
			p.nextToken() // COLUMN
			col.TypeColumnName = p.parseIdentifier()
			lastChildEnd = p.prevEndByte
			continue
		case "LANGUAGE":
			p.nextToken()
			lang, err := p.parseIdentifierOrValueExpression()
			if err != nil {
				return nil, err
			}
			col.Language = lang
			lastChildEnd = p.prevEndByte
			continue
		case "CHUNK_USING":
			p.nextToken()
			if p.curTok.Type != TokenLParen {
				return nil, fmt.Errorf("expected ( after CHUNK_USING, got %s", p.curTok.Literal)
			}
			p.nextToken()
			for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
				kind := strings.ToUpper(p.curTok.Literal)
				p.nextToken()
				if p.curTok.Type == TokenEquals {
					p.nextToken()
				}
				valTok := p.curTok
				val, err := p.parseIdentifierOrValueExpression()
				if err != nil {
					return nil, err
				}
				opt := &ast.SemanticIndexChunkOption{Value: val}
				switch kind {
				case "TYPE":
					opt.OptionKind = "Type"
				case "SIZE":
					opt.OptionKind = "Size"
				case "OVERLAP":
					opt.OptionKind = "Overlap"
				default:
					opt.OptionKind = kind
				}
				p.spanFrom(valTok, opt)
				col.ChunkOptions = append(col.ChunkOptions, opt)
				lastChildEnd = p.prevEndByte
				if p.curTok.Type != TokenComma {
					break
				}
				p.nextToken()
			}
			p.nextToken() // )
			continue
		}
		break
	}
	p.spanToByte(startTok, lastChildEnd, col)
	return col, nil
}

func (p *Parser) parseSemanticIndexOption(stmt *ast.CreateSemanticIndexStatement) error {
	optTok := p.curTok
	name := strings.ToUpper(optTok.Literal)
	p.nextToken()
	if p.curTok.Type == TokenEquals {
		p.nextToken()
	}
	switch name {
	case "EXTERNAL_MODEL":
		paren := p.curTok.Type == TokenLParen
		if paren {
			p.nextToken()
		}
		stmt.ExternalModelName = p.parseIdentifier()
		if paren && p.curTok.Type == TokenRParen {
			p.nextToken()
		}
		if p.curTok.Type == TokenLParen {
			p.nextToken() // (
			p.nextToken() // PARAMETERS
			if p.curTok.Type == TokenEquals {
				p.nextToken()
			}
			val, err := p.parseScalarExpression()
			if err != nil {
				return err
			}
			stmt.ExternalModelParameters = val
			if p.curTok.Type == TokenRParen {
				p.nextToken()
			}
		}
	case "VECTOR_INDEX":
		stmt.VectorIndexOptions = append(stmt.VectorIndexOptions, p.parseCreateIndexOptions()...)
	case "FULLTEXT_STOPLIST":
		opt := &ast.StopListFullTextIndexOption{OptionKind: "StopList"}
		if strings.ToUpper(p.curTok.Literal) == "OFF" {
			opt.IsOff = true
			p.nextToken()
		} else {
			opt.StopListName = p.parseIdentifier()
		}
		p.spanFrom(optTok, opt)
		stmt.FulltextStoplistOption = opt
	case "MAXDOP":
		lit := p.intLitFromToken(p.curTok)
		p.nextToken()
		opt := &ast.IndexExpressionOption{OptionKind: "MaxDop", Expression: lit}
		p.spanFrom(optTok, opt)
		stmt.IndexOptions = append(stmt.IndexOptions, opt)
	default:
		kinds := map[string]string{
			"DROP_EXISTING":  "DropExisting",
			"ONLINE":         "Online",
			"SORT_IN_TEMPDB": "SortInTempDB",
		}
		kind, ok := kinds[name]
		if !ok {
			return fmt.Errorf("unknown SEMANTIC INDEX option %s", name)
		}
		state := "On"
		if strings.ToUpper(p.curTok.Literal) == "OFF" {
			state = "Off"
		}
		p.nextToken()
		opt := &ast.IndexStateOption{OptionKind: kind, OptionState: state}
		p.spanFrom(optTok, opt)
		stmt.IndexOptions = append(stmt.IndexOptions, opt)
	}
	return nil
}

func createSemanticIndexStatementToJSON(s *ast.CreateSemanticIndexStatement) jsonNode {
	node := jsonNode{"$type": "CreateSemanticIndexStatement"}
	if s.Name != nil {
		node["Name"] = identifierToJSON(s.Name)
	}
	if s.OnName != nil {
		node["OnName"] = schemaObjectNameToJSON(s.OnName)
	}
	if len(s.Columns) > 0 {
		cols := make([]jsonNode, len(s.Columns))
		for i, c := range s.Columns {
			cn := jsonNode{"$type": "SemanticIndexColumn", "SearchType": c.SearchType}
			if c.ColumnName != nil {
				cn["ColumnName"] = identifierToJSON(c.ColumnName)
			}
			if c.TypeColumnName != nil {
				cn["TypeColumnName"] = identifierToJSON(c.TypeColumnName)
			}
			if c.Language != nil {
				cn["Language"] = identifierOrValueExpressionToJSON(c.Language)
			}
			if len(c.ChunkOptions) > 0 {
				opts := make([]jsonNode, len(c.ChunkOptions))
				for j, o := range c.ChunkOptions {
					on := jsonNode{"$type": "SemanticIndexChunkOption", "OptionKind": o.OptionKind}
					if o.Value != nil {
						on["Value"] = identifierOrValueExpressionToJSON(o.Value)
					}
					opts[j] = addSpan(on, frag(o))
				}
				cn["ChunkOptions"] = opts
			}
			cols[i] = addSpan(cn, frag(c))
		}
		node["Columns"] = cols
	}
	if s.ExternalModelName != nil {
		node["ExternalModelName"] = identifierToJSON(s.ExternalModelName)
	}
	if s.ExternalModelParameters != nil {
		node["ExternalModelParameters"] = scalarExpressionToJSON(s.ExternalModelParameters)
	}
	if len(s.VectorIndexOptions) > 0 {
		opts := make([]jsonNode, len(s.VectorIndexOptions))
		for i, o := range s.VectorIndexOptions {
			opts[i] = indexOptionToJSON(o)
		}
		node["VectorIndexOptions"] = opts
	}
	if s.FulltextStoplistOption != nil {
		node["FulltextStoplistOption"] = stopListFullTextIndexOptionToJSON(s.FulltextStoplistOption)
	}
	if len(s.IndexOptions) > 0 {
		opts := make([]jsonNode, len(s.IndexOptions))
		for i, o := range s.IndexOptions {
			opts[i] = indexOptionToJSON(o)
		}
		node["IndexOptions"] = opts
	}
	if s.OnFileGroupOrPartitionScheme != nil {
		node["OnFileGroupOrPartitionScheme"] = fileGroupOrPartitionSchemeToJSON(s.OnFileGroupOrPartitionScheme)
	}
	return node
}
