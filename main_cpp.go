package main

//
//import (
//	"antlr-adapter-go/analyzers/antlr4/cpp"
//)
//
//// 自定义监听器
//type CPPAnalyzer struct {
//	*cpp.BaseCPP14ParserListener
//	Functions []FunctionInfo
//}
//
//type FunctionInfo struct {
//	Name      string
//	StartLine int
//	EndLine   int
//}
//
//func (a *CPPAnalyzer) EnterFunctionDefinition(ctx *cpp.FunctionDefinitionContext) {
//	// 获取函数名（处理普通函数和成员函数）
//	var functionName string
//	if declarator := ctx.Declarator(); declarator != nil {
//		if ptrDecl := declarator.NoptrDeclarator(); ptrDecl != nil {
//			if id := ptrDecl.DeclaratorId(); id != nil {
//				functionName = id.GetText()
//			}
//		}
//	}
//
//	if functionName != "" {
//		a.Functions = append(a.Functions, FunctionInfo{
//			Name:      functionName,
//			StartLine: ctx.GetStart().GetLine(),
//			EndLine:   ctx.GetStop().GetLine(),
//		})
//	}
//}
//
////func main() {
////	input, _ := antlr.NewFileStream("test.cpp")
////	lexer := cpp.NewCPP14Lexer(input)
////	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
////	parser := cpp.NewCPP14Parser(stream)
////
////	tree := parser.TranslationUnit()
////	analyzer := &CPPAnalyzer{}
////	antlr.ParseTreeWalkerDefault.Walk(analyzer, tree)
////
////	// 按照指定格式打印结果
////	for _, fn := range analyzer.Functions {
////		fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n",
////			fn.Name,
////			fn.StartLine,
////			fn.EndLine)
////	}
////}
