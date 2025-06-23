package main

import (
	"antlr-adapter-go/analyzers/antlr4/java" // 替换为你生成 Java 语法的实际路径
	"fmt"
	"github.com/antlr4-go/antlr/v4"
)

// Java 方法分析器
type JavaAnalyzer struct {
	*java.BaseJavaParserListener
	Methods []FunctionInfo
}

func (a *JavaAnalyzer) EnterMethodDeclaration(ctx *java.MethodDeclarationContext) {
	methodName := ctx.Identifier().GetText()
	start := ctx.GetStart().GetLine()
	end := ctx.GetStop().GetLine()

	a.Methods = append(a.Methods, FunctionInfo{
		Name:      methodName,
		StartLine: start,
		EndLine:   end,
	})
}

// ✅ 从 Java 源码字符串分析
func analyzeJavaFromString(code string) []FunctionInfo {
	input := antlr.NewInputStream(code)
	lexer := java.NewJavaLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := java.NewJavaParser(stream)
	tree := parser.CompilationUnit()

	analyzer := &JavaAnalyzer{}
	antlr.NewParseTreeWalker().Walk(analyzer, tree)

	return analyzer.Methods
}

// ✅ 可选：从 Java 源码文件分析
func analyzeJavaFromFile(path string) ([]FunctionInfo, error) {
	input, err := antlr.NewFileStream(path)
	if err != nil {
		return nil, err
	}
	lexer := java.NewJavaLexer(input)
	stream := antlr.NewCommonTokenStream(lexer, antlr.TokenDefaultChannel)
	parser := java.NewJavaParser(stream)
	tree := parser.CompilationUnit()

	analyzer := &JavaAnalyzer{}
	antlr.NewParseTreeWalker().Walk(analyzer, tree)

	return analyzer.Methods, nil
}

func main5() {
	// 示例 代码
	code := `
public class Demo {

    public void sayHello() {
        System.out.println("Hello, Java!");
    }

    public int add(int a, int b) {
        return a + b;
    }

    private String greet(String name) {
        return "Hi, " + name;
    }
}
`

	fmt.Println("从字符串中分析 Java 函数信息：")
	methods := analyzeJavaFromString(code)
	for _, m := range methods {
		fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", m.Name, m.StartLine, m.EndLine)
	}

	// ✅ 示例：从文件读取（如需要启用）
	/*
		methods, err := analyzeJavaFromFile("java代码路径")
		if err != nil {
			log.Fatalf("分析失败: %v", err)
		}
		for _, m := range methods {
			fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n", m.Name, m.StartLine, m.EndLine)
		}*/
}
