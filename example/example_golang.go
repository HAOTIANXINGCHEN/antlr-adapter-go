package example

import (
	"antlr-adapter-go/analyzers/antlr4/golang"
	"github.com/antlr4-go/antlr/v4"
)

// FunctionExtractor 监听器结构体
type GoFunctionExtractor struct {
	*golang.BaseGoParserListener
	Functions []FunctionInfo
}

// EnterFunctionDecl 进入函数声明时的回调
func (e *GoFunctionExtractor) EnterFunctionDecl(ctx *golang.FunctionDeclContext) {
	name := ctx.IDENTIFIER().GetText()
	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()
	e.Functions = append(e.Functions, FunctionInfo{name, start, end})
}

// 从字符串中提取 Go 函数定义
func extractGoFunctionsFromString(code string) []FunctionInfo {
	input := antlr.NewInputStream(code)
	lexer := golang.NewGoLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := golang.NewGoParser(stream)
	tree := parser.SourceFile()

	extractor := &GoFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)
	return extractor.Functions
}

// 从文件中提取 Go 函数定义
func extractGoFunctionsFromFile(path string) ([]FunctionInfo, error) {
	input, err := antlr.NewFileStream(path)
	if err != nil {
		return nil, err
	}
	lexer := golang.NewGoLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := golang.NewGoParser(stream)
	tree := parser.SourceFile()

	extractor := &GoFunctionExtractor{}
	antlr.NewParseTreeWalker().Walk(extractor, tree)
	return extractor.Functions, nil
}

// // 你也可以使用下面的 main 函数来测试
// func main() {
// 	code := `
// package main
//
// import "fmt"
//
// func Add(a int, b int) int {
//     return a + b
// }
//
// func main() {
//     fmt.Println(Add(1, 2))
// }
// `
//
// 	functions := extractGoFunctionsFromString(code)
// 	for _, fn := range functions {
// 		log.Printf("函数名: %s, 起始行: %d, 结束行: %d\n", fn.Name, fn.StartLine, fn.EndLine)
// 	}
// }
