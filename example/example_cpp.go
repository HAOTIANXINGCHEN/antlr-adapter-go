package example

import (
	"antlr-adapter-go/analyzers/antlr4/cpp" // 替换为你的实际包名
	"github.com/antlr4-go/antlr/v4"
)

// 自定义监听器提取函数定义
type CPPFunctionExtractor struct {
	*cpp.BaseCPP14ParserListener
	Functions []FunctionInfo
}

// 进入函数定义
func (e *CPPFunctionExtractor) EnterFunctionDefinition(ctx *cpp.FunctionDefinitionContext) {
	// 这里根据 CPP14.g4 的结构，找到 declarator 的标识符（函数名）
	declarator := ctx.Declarator()
	if declarator == nil {
		return
	}
	name := declarator.GetText()
	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()
	e.Functions = append(e.Functions, FunctionInfo{name, start, end})
}

// ✅ 从字符串中提取函数定义
func extractCppFunctionsFromString(code string) []FunctionInfo {
	input := antlr.NewInputStream(code)
	lexer := cpp.NewCPP14Lexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := cpp.NewCPP14Parser(stream)

	tree := parser.TranslationUnit() // 对应 C++ 顶层入口
	extractor := &CPPFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)
	return extractor.Functions
}

// ✅ 从文件中提取函数定义
func extractcPPFunctionsFromFile(path string) ([]FunctionInfo, error) {
	input, err := antlr.NewFileStream(path)
	if err != nil {
		return nil, err
	}
	lexer := cpp.NewCPP14Lexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := cpp.NewCPP14Parser(stream)

	tree := parser.TranslationUnit()
	extractor := &CPPFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)
	return extractor.Functions, nil
}

//func main() {
//	// 示例 C++ 代码
//	code := `
//#include <iostream>
//
//class MyClass {
//public:
//    void hello() {
//        std::cout << "Hello, C++!" << std::endl;
//    }
//};
//
//int add(int a, int b) {
//    return a + b;
//}
//
//static double multiply(double x, double y) {
//    return x * y;
//}
//`
//
//	fmt.Println("从字符串提取函数信息：")
//	functions := extractCppFunctionsFromString(code)
//	for _, fn := range functions {
//		fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", fn.Name, fn.StartLine, fn.EndLine)
//	}
//
//	// ✅ 示例：从文件提取（可启用）
//	/*
//		functions, err := extractcPPFunctionsFromFile("E:\\All_Code_Project\\CPP\\example.cpp")
//		if err != nil {
//			log.Fatalf("提取失败: %v", err)
//		}
//		for _, fn := range functions {
//			fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", fn.Name, fn.StartLine, fn.EndLine)
//		}
//	*/
//}
