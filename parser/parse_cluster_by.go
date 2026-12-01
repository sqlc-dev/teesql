package parser

import (
	"fmt"

	"github.com/sqlc-dev/teesql/ast"
)

// parseClusterByTableOption parses BY (col, ...) after CLUSTER; clusterTok is
// the CLUSTER token.
func (p *Parser) parseClusterByTableOption(clusterTok Token) (*ast.ClusterByTableOption, error) {
	p.nextToken() // BY
	if p.curTok.Type != TokenLParen {
		return nil, fmt.Errorf("expected ( after CLUSTER BY, got %s", p.curTok.Literal)
	}
	p.nextToken()
	opt := &ast.ClusterByTableOption{OptionKind: "LockEscalation"}
	for p.curTok.Type != TokenRParen && p.curTok.Type != TokenEOF {
		col, err := p.parseColumnReference()
		if err != nil {
			return nil, err
		}
		opt.Columns = append(opt.Columns, col)
		if p.curTok.Type != TokenComma {
			break
		}
		p.nextToken()
	}
	p.nextToken() // )
	p.spanFrom(clusterTok, opt)
	return opt, nil
}

func alterTableAddClusterByStatementToJSON(s *ast.AlterTableAddClusterByStatement) jsonNode {
	node := jsonNode{"$type": "AlterTableAddClusterByStatement"}
	if s.ClusterByOption != nil {
		node["ClusterByOption"] = tableOptionToJSON(s.ClusterByOption)
	}
	if s.SchemaObjectName != nil {
		node["SchemaObjectName"] = schemaObjectNameToJSON(s.SchemaObjectName)
	}
	return node
}
