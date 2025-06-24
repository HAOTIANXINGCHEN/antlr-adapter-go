package example

import (
	"antlr-adapter-go/analyzers/antlr4/c" // 替换为实际生成的解析器包路径
	"github.com/antlr4-go/antlr/v4"
)

// 监听器结构体
type CFunctionExtractor struct {
	*c.BaseCListener
	Functions []FunctionInfo
}

// 进入函数定义时回调
func (e *CFunctionExtractor) EnterFunctionDefinition(ctx *c.FunctionDefinitionContext) {
	// 获取函数名（可根据实际 grammar 精细化）
	name := ctx.Declarator().GetText()
	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()
	e.Functions = append(e.Functions, FunctionInfo{name, start, end})
}

// ✅ 从字符串中提取函数定义
func extractCFunctionsFromString(code string) []FunctionInfo {
	input := antlr.NewInputStream(code)
	lexer := c.NewCLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := c.NewCParser(stream)
	tree := parser.CompilationUnit()

	extractor := &CFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)
	return extractor.Functions
}

// ✅ 从文件中提取函数定义
func extractCFunctionsFromFile(path string) ([]FunctionInfo, error) {
	input, err := antlr.NewFileStream(path)
	if err != nil {
		return nil, err
	}
	lexer := c.NewCLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := c.NewCParser(stream)
	tree := parser.CompilationUnit()

	extractor := &CFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)
	return extractor.Functions, nil
}

//func main() {
//	// 示例代码
//	code := `
//#include <stdio.h>
//
//void hello() {
//    printf("Hello, World!\\n");
//}
//
//int add(int a, int b) {
//    return a + b;
//}
//`
//
//	fmt.Println("从字符串提取函数信息：")
//	functions := extractCFunctionsFromString(code)
//	for _, fn := range functions {
//		fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", fn.Name, fn.StartLine, fn.EndLine)
//	}
//
//	// ✅ 示例：从文件提取（可启用）
//	/*
//		functions, err := extractCFunctionsFromFile ("E:\\All_Code_Project\\C\\student.c")
//		if err != nil {
//			log.Fatalf("提取失败: %v", err)
//		}
//		for _, fn := range functions {
//			fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", fn.Name, fn.StartLine, fn.EndLine)
//		}
//	*/
//}
