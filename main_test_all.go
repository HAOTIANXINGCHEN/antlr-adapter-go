package main

import (
	"antlr-adapter-go/analyzer"
	"antlr-adapter-go/common"
	"fmt"
)

// func main() {
func mainAll() {
	cases := []struct {
		fileName string
		code     string
	}{
		{
			fileName: "test.c",
			code: `
#include <stdio.h>

void hello() {
    printf("Hello, C!\n");
}

int add(int a, int b) {
    return a + b;
}

int main() {
    hello();
    int result = add(3, 4);
    printf("Result: %d\n", result);
    return 0;
}
`,
		},
		{
			fileName: "test.cpp",
			code: `
#include <iostream>

class MyClass {
public:
    void sayHello() {
        std::cout << "Hello from C++!" << std::endl;
    }
};

int add(int x, int y) {
    return x + y;
}

int main() {
    MyClass obj;
    obj.sayHello();
    std::cout << "Add: " << add(5, 7) << std::endl;
    return 0;
}
`,
		},
		{
			fileName: "Demo.java",
			code: `
public class Demo {
    public void greet() {
        System.out.println("Hello from Java!");
    }

    public int add(int a, int b) {
        return a + b;
    }

    public static void main(String[] args) {
        Demo d = new Demo();
        d.greet();
        System.out.println("Add: " + d.add(1, 2));
    }
}
`,
		},
		{
			fileName: "Program.cs",
			code: `
using System;

namespace DemoApp {
    class Program {
        static void Main(string[] args) {
            Console.WriteLine("Hello from C#!");
        }

        public int Subtract(int x, int y) {
            return x - y;
        }
    }
}
`,
		},
		{
			fileName: "example.go",
			code: `
package main

import (
	"context"
	"fmt"
)

type WsClient interface {}

type Task struct {}

func newTask(ctx context.Context, client WsClient, request_id uint64) *Task {
    return &Task{}
}

func main() {
    fmt.Println("Hello from Go!")
}
`,
		},
	}

	for _, item := range cases {
		fmt.Printf("=== 分析文件: %s ===\n", item.fileName)
		result, err := analyzer.AnalyzeCodeFromString(item.code, item.fileName)
		if err != nil {
			fmt.Printf("❌ 解析失败: %v\n\n", err)
			continue
		}
		printResults(result)
	}
}

// 打印结果
func printResults(results []common.CodeFileAnalyzerVO) {
	for _, fn := range results {
		fmt.Printf("函数名: %s\n起始行: %d\n结束行: %d\n\n",
			fn.MethodName, fn.MethodStartLine, fn.MethodEndLine)
	}
}
