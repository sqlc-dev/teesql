package parser

import "github.com/sqlc-dev/teesql/ast"

// aiFunctionCallToJSON marshals the AI built-in function calls.
func aiFunctionCallToJSON(expr ast.ScalarExpression) (jsonNode, bool) {
	switch e := expr.(type) {
	case *ast.AIAnalyzeSentimentFunctionCall:
		node := jsonNode{"$type": "AIAnalyzeSentimentFunctionCall"}
		if e.Input != nil {
			node["Input"] = scalarExpressionToJSON(e.Input)
		}
		if e.OnErrorClause != nil {
			node["OnErrorClause"] = aiOnErrorClauseToJSON(e.OnErrorClause)
		}
		return addSpan(node, frag(expr)), true
	case *ast.AIFixGrammarFunctionCall:
		node := jsonNode{"$type": "AIFixGrammarFunctionCall"}
		if e.Input != nil {
			node["Input"] = scalarExpressionToJSON(e.Input)
		}
		if e.OnErrorClause != nil {
			node["OnErrorClause"] = aiOnErrorClauseToJSON(e.OnErrorClause)
		}
		return addSpan(node, frag(expr)), true
	case *ast.AISummarizeFunctionCall:
		node := jsonNode{"$type": "AISummarizeFunctionCall"}
		if e.Input != nil {
			node["Input"] = scalarExpressionToJSON(e.Input)
		}
		if e.OnErrorClause != nil {
			node["OnErrorClause"] = aiOnErrorClauseToJSON(e.OnErrorClause)
		}
		return addSpan(node, frag(expr)), true
	case *ast.AIClassifyFunctionCall:
		node := jsonNode{"$type": "AIClassifyFunctionCall"}
		if e.Input != nil {
			node["Input"] = scalarExpressionToJSON(e.Input)
		}
		if len(e.Labels) > 0 {
			items := make([]jsonNode, len(e.Labels))
			for i, x := range e.Labels {
				items[i] = scalarExpressionToJSON(x)
			}
			node["Labels"] = items
		}
		if e.OnErrorClause != nil {
			node["OnErrorClause"] = aiOnErrorClauseToJSON(e.OnErrorClause)
		}
		return addSpan(node, frag(expr)), true
	case *ast.AIExtractFunctionCall:
		node := jsonNode{"$type": "AIExtractFunctionCall"}
		if e.Input != nil {
			node["Input"] = scalarExpressionToJSON(e.Input)
		}
		if len(e.Labels) > 0 {
			items := make([]jsonNode, len(e.Labels))
			for i, x := range e.Labels {
				items[i] = scalarExpressionToJSON(x)
			}
			node["Labels"] = items
		}
		if e.OnErrorClause != nil {
			node["OnErrorClause"] = aiOnErrorClauseToJSON(e.OnErrorClause)
		}
		return addSpan(node, frag(expr)), true
	case *ast.AITranslateFunctionCall:
		node := jsonNode{"$type": "AITranslateFunctionCall"}
		if e.Input != nil {
			node["Input"] = scalarExpressionToJSON(e.Input)
		}
		if e.Language != nil {
			node["Language"] = scalarExpressionToJSON(e.Language)
		}
		if e.OnErrorClause != nil {
			node["OnErrorClause"] = aiOnErrorClauseToJSON(e.OnErrorClause)
		}
		return addSpan(node, frag(expr)), true
	case *ast.AIGenerateResponseFunctionCall:
		node := jsonNode{"$type": "AIGenerateResponseFunctionCall"}
		if e.PromptPart1 != nil {
			node["PromptPart1"] = scalarExpressionToJSON(e.PromptPart1)
		}
		if e.PromptPart2 != nil {
			node["PromptPart2"] = scalarExpressionToJSON(e.PromptPart2)
		}
		if e.OnErrorClause != nil {
			node["OnErrorClause"] = aiOnErrorClauseToJSON(e.OnErrorClause)
		}
		return addSpan(node, frag(expr)), true
	case *ast.AIGenerateEmbeddingsFunctionCall:
		node := jsonNode{"$type": "AIGenerateEmbeddingsFunctionCall"}
		if e.Input != nil {
			node["Input"] = scalarExpressionToJSON(e.Input)
		}
		if e.ModelName != nil {
			node["ModelName"] = schemaObjectNameToJSON(e.ModelName)
		}
		if e.OptionalParameters != nil {
			node["OptionalParameters"] = scalarExpressionToJSON(e.OptionalParameters)
		}
		return addSpan(node, frag(expr)), true
	case *ast.InvokeExternalApiFunctionCall:
		node := jsonNode{"$type": "InvokeExternalApiFunctionCall"}
		if e.FunctionSetName != nil {
			node["FunctionSetName"] = stringLiteralToJSON(e.FunctionSetName)
		}
		if e.FunctionName != nil {
			node["FunctionName"] = stringLiteralToJSON(e.FunctionName)
		}
		if len(e.Arguments) > 0 {
			items := make([]jsonNode, len(e.Arguments))
			for i, x := range e.Arguments {
				items[i] = scalarExpressionToJSON(x)
			}
			node["Arguments"] = items
		}
		return addSpan(node, frag(expr)), true
	}
	return nil, false
}

func aiOnErrorClauseToJSON(c ast.AIOnErrorClause) jsonNode {
	switch o := c.(type) {
	case *ast.AIErrorOnErrorClause:
		return addSpan(jsonNode{"$type": "AIErrorOnErrorClause"}, frag(c))
	case *ast.AINullOnErrorClause:
		return addSpan(jsonNode{"$type": "AINullOnErrorClause"}, frag(c))
	case *ast.AIDefaultOnErrorClause:
		node := jsonNode{"$type": "AIDefaultOnErrorClause"}
		if o.Value != nil {
			node["Value"] = stringLiteralToJSON(o.Value)
		}
		return addSpan(node, frag(c))
	}
	return jsonNode{"$type": "UnknownAIOnErrorClause"}
}

func externalModelStatementToJSON(typ string, owner *ast.Identifier, s *ast.ExternalModelStatement) jsonNode {
	node := jsonNode{"$type": typ}
	if owner != nil {
		node["Owner"] = identifierToJSON(owner)
	}
	if s.Name != nil {
		node["Name"] = identifierToJSON(s.Name)
	}
	if s.Location != nil {
		node["Location"] = scalarExpressionToJSON(s.Location)
	}
	if s.ApiFormat != nil {
		node["ApiFormat"] = scalarExpressionToJSON(s.ApiFormat)
	}
	if s.ModelType != "" {
		node["ModelType"] = s.ModelType
	}
	if s.ModelTypeSpecification != nil {
		node["ModelTypeSpecification"] = addSpan(jsonNode{
			"$type":      "ExternalModelTypeSpecification",
			"OptionKind": s.ModelTypeSpecification.OptionKind,
		}, frag(s.ModelTypeSpecification))
	}
	if s.ModelName != nil {
		node["ModelName"] = scalarExpressionToJSON(s.ModelName)
	}
	if s.Credential != nil {
		node["Credential"] = identifierToJSON(s.Credential)
	}
	if s.Parameters != nil {
		node["Parameters"] = scalarExpressionToJSON(s.Parameters)
	}
	if s.LocalRuntimePath != nil {
		node["LocalRuntimePath"] = scalarExpressionToJSON(s.LocalRuntimePath)
	}
	return node
}
