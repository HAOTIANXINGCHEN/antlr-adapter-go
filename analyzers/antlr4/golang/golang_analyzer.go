package golang

import (
	"antlr-adapter-go/common"
	"github.com/antlr4-go/antlr/v4"
)

type GoFunctionExtractor struct {
	*BaseGoParserListener
	Functions []common.CodeFileAnalyzerVO
}

// 监听普通函数声明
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

// 监听方法声明（带接收者）
func (e *GoFunctionExtractor) EnterMethodDecl(ctx *MethodDeclContext) {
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

	tree := parser.SourceFile() // Go入口节点
	extractor := &GoFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions
}

// 进入函数声明，提取函数名和参数，拼接成完整签名
//func (e *GoFunctionExtractor) EnterFunctionDecl(ctx *FunctionDeclContext) {
//	funcName := ""
//	paramsAndReturns := ""
//
//	// 获取函数名
//	if ctx.GetChildCount() > 1 {
//		if nameNode, ok := ctx.GetChild(1).(antlr.TerminalNode); ok {
//			funcName = nameNode.GetText()
//		}
//	}
//
//	// 获取参数和返回值字符串（Child 2）
//	if ctx.GetChildCount() > 2 {
//		if paramNode, ok := ctx.GetChild(2).(antlr.ParserRuleContext); ok {
//			paramsAndReturns = paramNode.GetText()
//		}
//	}
//
//	// 组合函数声明
//	paramsAndReturnsWithSpaces := strings.ReplaceAll(paramsAndReturns, ",", ", ")
//	fullSignature := funcName + common.FormatParameters(paramsAndReturnsWithSpaces)
//
//	start := ctx.GetStart().GetLine()
//	end := ctx.GetStop().GetLine()
//
//	e.Functions = append(e.Functions, common.CodeFileAnalyzerVO{
//		MethodName:      fullSignature,
//		MethodStartLine: start,
//		MethodEndLine:   end,
//	})
//}
