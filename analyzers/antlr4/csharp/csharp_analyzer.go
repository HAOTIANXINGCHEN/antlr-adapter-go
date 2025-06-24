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
	var methodName, params string

	// 获取方法名，先断言第一个子节点类型
	if child := ctx.GetChild(0); child != nil {
		switch node := child.(type) {
		case antlr.TerminalNode:
			methodName = node.GetText()
		case antlr.RuleContext:
			methodName = node.GetText()
		}
	}

	// 寻找参数列表，遍历子节点并尝试断言为 RuleContext 或 TerminalNode
	for i := 0; i < ctx.GetChildCount(); i++ {
		child := ctx.GetChild(i)

		// 断言 child 为 RuleContext 或 TerminalNode，才能调用 GetText
		switch node := child.(type) {
		case antlr.TerminalNode:
			// 如果是 "(" 直接记录，参数列表后续拼接
			if node.GetText() == "(" && i+2 < ctx.GetChildCount() {
				// 拿到 "("、参数体、")" 三个子节点
				openParenNode, ok1 := ctx.GetChild(i).(antlr.TerminalNode)
				paramNode, ok2 := ctx.GetChild(i + 1).(antlr.Tree) // 参数体节点，通常是 RuleContext
				closeParenNode, ok3 := ctx.GetChild(i + 2).(antlr.TerminalNode)
				if ok1 && ok2 && ok3 {
					params = openParenNode.GetText() + paramNode.(interface{ GetText() string }).GetText() + closeParenNode.GetText()
				}
			}
		case antlr.RuleContext:
			// 如果参数节点在 RuleContext 子树中，也可以递归处理，简单打印测试即可
			// 这里示例不递归，按需求添加
		}
	}

	// 格式化参数字符串
	formattedParams := common.FormatParameters(params)

	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()

	e.Functions = append(e.Functions, common.CodeFileAnalyzerVO{
		MethodName:      methodName + formattedParams,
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
