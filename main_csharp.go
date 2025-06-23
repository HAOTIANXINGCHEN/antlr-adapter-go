package main

import (
	"antlr-adapter-go/analyzers/antlr4/csharp" // 替换为你的实际路径
	"fmt"
	"github.com/antlr4-go/antlr/v4"
)

// CSharp 的自定义监听器
type CSharpFunctionExtractor struct {
	*csharp.BaseCSharpParserListener
	Functions []FunctionInfo
}

// 进入方法声明（可处理类中的方法）
func (e *CSharpFunctionExtractor) EnterMethod_declaration(ctx *csharp.Method_declarationContext) {
	// 尝试断言第一个子节点为 TerminalNode 或 ParserRuleContext
	if child, ok := ctx.GetChild(0).(antlr.TerminalNode); ok {
		methodName := child.GetText()
		start := ctx.GetStart().GetLine()
		end := ctx.GetStop().GetLine()
		e.Functions = append(e.Functions, FunctionInfo{
			Name:      methodName,
			StartLine: start,
			EndLine:   end,
		})
	} else {
		// 如果不是TerminalNode，比如是ParserRuleContext，则可以这样
		methodName := ctx.GetChild(0).(antlr.RuleContext).GetText()
		start := ctx.GetStart().GetLine()
		end := ctx.GetStop().GetLine()
		e.Functions = append(e.Functions, FunctionInfo{
			Name:      methodName,
			StartLine: start,
			EndLine:   end,
		})
	}
}

// ✅ 从字符串中提取 C# 函数定义
func extractCSharpFunctionsFromString(code string) []FunctionInfo {
	input := antlr.NewInputStream(code)
	lexer := csharp.NewCSharpLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := csharp.NewCSharpParser(stream)

	tree := parser.Compilation_unit() // C# 的顶层结构
	extractor := &CSharpFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions
}

// ✅ 从文件中提取 C# 函数定义
func extractCSharpFunctionsFromFile(path string) ([]FunctionInfo, error) {
	input, err := antlr.NewFileStream(path)
	if err != nil {
		return nil, err
	}
	lexer := csharp.NewCSharpLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := csharp.NewCSharpParser(stream)

	tree := parser.Compilation_unit()
	extractor := &CSharpFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)

	return extractor.Functions, nil
}

func main() {
	code := `
using System;

namespace DemoApp {
    class Program {
        static void Main(string[] args) {
            Console.WriteLine("Hello from C#");
        }

        public int Add(int a, int b) {
            return a + b;
        }

        private static double Multiply(double x, double y) {
            return x * y;
        }
    }
}
`

	fmt.Println("从字符串提取 C# 函数信息：")
	functions := extractCSharpFunctionsFromString(code)
	for _, fn := range functions {
		fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", fn.Name, fn.StartLine, fn.EndLine)
	}

	// ✅ 示例：从文件中提取（可启用）
	/*
		functions, err := extractCSharpFunctionsFromFile("E:\\All_Code_Project\\CSharp\\Program.cs")
		if err != nil {
			log.Fatalf("提取失败: %v", err)
		}
		for _, fn := range functions {
			fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", fn.Name, fn.StartLine, fn.EndLine)
		}
	*/
}
