package java

import (
	"antlr-adapter-go/common"
	"github.com/antlr4-go/antlr/v4"
)

type JavaFunctionExtractor struct {
	*BaseJavaParserListener
	Functions []common.CodeFileAnalyzerVO
}

func (e *JavaFunctionExtractor) EnterMethodDeclaration(ctx *MethodDeclarationContext) {
	name := ctx.Identifier().GetText()
	paramStr := ctx.FormalParameters().GetText()
	formattedParams := common.FormatParameters(paramStr)
	fullName := name + formattedParams

	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()

	e.Functions = append(e.Functions, common.CodeFileAnalyzerVO{
		MethodName:      fullName,
		MethodStartLine: start,
		MethodEndLine:   end,
	})
}

func AnalyzeFromString(code string) []common.CodeFileAnalyzerVO {
	input := antlr.NewInputStream(code)
	lexer := NewJavaLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := NewJavaParser(stream)
	tree := parser.CompilationUnit()

	extractor := &JavaFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions
}
