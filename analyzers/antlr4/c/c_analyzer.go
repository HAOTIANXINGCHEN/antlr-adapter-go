package c

import (
	"antlr-adapter-go/common"
	"github.com/antlr4-go/antlr/v4"
)

type FunctionExtractor struct {
	*BaseCListener
	Functions []common.CodeFileAnalyzerVO
}

func (e *FunctionExtractor) EnterFunctionDefinition(ctx *FunctionDefinitionContext) {
	declarator := ctx.Declarator()
	if declarator == nil {
		return
	}
	name := common.FormatDeclarator(ctx.Declarator().GetText())
	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()

	e.Functions = append(e.Functions, common.CodeFileAnalyzerVO{
		MethodName:      name,
		MethodStartLine: start,
		MethodEndLine:   end,
	})
}

func AnalyzeFromString(code string) []common.CodeFileAnalyzerVO {
	input := antlr.NewInputStream(code)
	lexer := NewCLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := NewCParser(stream)
	tree := parser.CompilationUnit()

	extractor := &FunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions
}
