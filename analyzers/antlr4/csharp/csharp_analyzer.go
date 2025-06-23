package csharp

import (
	"antlr-adapter-go/common"
	"github.com/antlr4-go/antlr/v4"
)

// 自定义监听器
type CSharpFunctionExtractor struct {
	*BaseCSharpParserListener
	Functions []common.CodeFileAnalyzerVO
}

// 进入方法声明
func (e *CSharpFunctionExtractor) EnterMethod_declaration(ctx *Method_declarationContext) {
	var methodName string

	// 获取方法名更稳定的方式：先尝试 TerminalNode，再尝试 RuleContext
	if child := ctx.GetChild(0); child != nil {
		switch node := child.(type) {
		case antlr.TerminalNode:
			methodName = node.GetText()
		case antlr.RuleContext:
			methodName = node.GetText()
		}
	}

	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()

	e.Functions = append(e.Functions, common.CodeFileAnalyzerVO{
		MethodName:      methodName,
		MethodStartLine: start,
		MethodEndLine:   end,
	})
}

// 对外暴露的分析方法（字符串）
func AnalyzeFromString(code string) []common.CodeFileAnalyzerVO {
	input := antlr.NewInputStream(code)
	lexer := NewCSharpLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := NewCSharpParser(stream)

	tree := parser.Compilation_unit()
	extractor := &CSharpFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions
}
