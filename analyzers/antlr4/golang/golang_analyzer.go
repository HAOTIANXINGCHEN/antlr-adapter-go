package golang

import (
	"antlr-adapter-go/common"
	"github.com/antlr4-go/antlr/v4"
)

type GoFunctionExtractor struct {
	*BaseGoParserListener
	Functions []common.CodeFileAnalyzerVO
}

// 进入函数声明，Go 语言的语法规则可能是 FuncDecl
func (e *GoFunctionExtractor) EnterFunctionDecl(ctx *FunctionDeclContext) {
	name := ctx.IDENTIFIER().GetText()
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
	lexer := NewGoLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := NewGoParser(stream)

	tree := parser.SourceFile() // Go 语法的入口一般是 SourceFile
	extractor := &GoFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions
}
