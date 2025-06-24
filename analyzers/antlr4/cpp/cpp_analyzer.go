package cpp

import (
	"antlr-adapter-go/common"
	"github.com/antlr4-go/antlr/v4"
)

type CPPFunctionExtractor struct {
	*BaseCPP14ParserListener
	Functions []common.CodeFileAnalyzerVO
}

func (e *CPPFunctionExtractor) EnterFunctionDefinition(ctx *FunctionDefinitionContext) {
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
	lexer := NewCPP14Lexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := NewCPP14Parser(stream)
	tree := parser.TranslationUnit()

	extractor := &CPPFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions
}
