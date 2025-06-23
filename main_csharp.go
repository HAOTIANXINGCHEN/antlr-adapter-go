package main

//import (
//	"antlr-adapter-go/analyzers/antlr4/csharp"
//	"fmt"
//	"github.com/antlr4-go/antlr/v4"
//)
//
//// 自定义监听器
//type CSharpAnalyzer struct {
//	*csharp.BaseCSharpParserListener
//	Classes []ClassInfo
//}
//
//type ClassInfo struct {
//	Name      string
//	Methods   []MethodInfo
//	StartLine int
//	EndLine   int
//}
//
//type MethodInfo struct {
//	Name      string
//	StartLine int
//	EndLine   int
//}
//
//func (a *CSharpAnalyzer) EnterClass_definition(ctx *csharp.Class_definitionContext) {
//	className := ctx.Identifier().GetText()
//	classInfo := ClassInfo{
//		Name:      className,
//		StartLine: ctx.GetStart().GetLine(),
//		EndLine:   ctx.GetStop().GetLine(),
//	}
//	a.Classes = append(a.Classes, classInfo)
//}
//
//func (a *CSharpAnalyzer) EnterMethod_declaration(ctx *csharp.Method_declarationContext) {
//	if len(a.Classes) == 0 {
//		return
//	}
//
//	methodName := ctx.Identifier().GetText()
//	currentClass := &a.Classes[len(a.Classes)-1]
//	currentClass.Methods = append(currentClass.Methods, MethodInfo{
//		Name:      methodName,
//		StartLine: ctx.GetStart().GetLine(),
//		EndLine:   ctx.GetStop().GetLine(),
//	})
//}
//
//func main() {
//	input, _ := antlr.NewFileStream("Example.cs")
//	lexer := csharp.NewCSharpLexer(input)
//	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
//	parser := csharp.NewCSharpParser(stream)
//
//	tree := parser.Compilation_unit()
//	analyzer := &CSharpAnalyzer{}
//	antlr.ParseTreeWalkerDefault.Walk(analyzer, tree)
//
//	// 按照指定格式打印结果
//	for _, class := range analyzer.Classes {
//		fmt.Printf("类名: %s (Lines: %d-%d)\n", class.Name, class.StartLine, class.EndLine)
//		for _, method := range class.Methods {
//			fmt.Printf("  方法名: %s (Lines: %d-%d)\n",
//				method.Name,
//				method.StartLine,
//				method.EndLine)
//		}
//		fmt.Println() // 类之间空行分隔
//	}
//}
