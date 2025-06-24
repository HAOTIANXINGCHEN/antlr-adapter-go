# antlr-adapter-go

本项目基于 [ANTLR](https://www.antlr.org/) + [Gin](https://github.com/gin-gonic/gin) 实现了多语言代码解析服务，支持上传源代码并提取函数信息。

目前支持以下语言：

- ✅ C
- ✅ C++
- ✅ C#
- ✅ Java
- ✅ Go

---

## 🚀 项目构建

### 1. 安装依赖

```bash
go mod tidy
```

### 2. 构建可执行文件

```bash
go build -o ./build/goAnalyze.exe main.go
```

---

## 🏁 启动服务

默认端口为 `8989`，可通过三种方式设置端口，优先级如下：

### ✅ 方法 1：环境变量（优先级最高）

```bash
set PORT=9090
goAnalyze.exe
```

### ✅ 方法 2：命令行参数

```bash
goAnalyze.exe -port=9090
```

### ✅ 方法 3：使用默认端口（8989）

```bash
goAnalyze.exe
```

---

## 📮 接口说明

### 1. 基于代码文本的分析接口

- **接口地址**：`POST /analyze/analyzeCode`
- **请求类型**：`application/json`

#### 示例请求体：

```json
{
  "fileName": "Demo.java",
  "fileSource": "public class Demo { public void hello() {} }"
}
```

#### 示例返回：

```json
{
  "code": "200",
  "msg": "success",
  "data": [
    {
      "className": "",
      "methodName": "hello()",
      "methodStartLine": 1,
      "methodEndLine": 1
    }
  ]
}
```

---

### 2. 基于上传文件的分析接口

- **接口地址**：`POST /analyze/analyzeFile`
- **请求类型**：`multipart/form-data`
- **字段名**：`file`

#### 示例请求（使用 curl）：

```bash
curl -X POST http://localhost:8989/analyze/analyzeFile \
-F "file=@test.cpp"
```

---

## 🧪 支持语言示例

### ✅ C 示例

```c
#include <stdio.h>

void hello() {
    printf("Hello from C!\n");
}

int add(int a, int b) {
    return a + b;
}
```

---

### ✅ C++ 示例

```cpp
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
```

---

### ✅ C# 示例

```csharp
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
```

---

### ✅ Java 示例

```java
public class Demo {
    public void greet() {
        System.out.println("Hello from Java!");
    }

    public int add(int a, int b) {
        return a + b;
    }

    public static void main(String[] args) {
        new Demo().greet();
    }
}
```

---

### ✅ Go 示例

```go
package main

import "fmt"

type Calculator struct{}

func (c *Calculator) Add(a int, b int) int {
    return a + b
}

func (c *Calculator) Greet(name string) {
    fmt.Printf("Hello, %s!\n", name)
}

func main() {
    calc := &Calculator{}
    calc.Greet("Gopher")
    sum := calc.Add(7, 8)
    fmt.Printf("Sum: %d\n", sum)
}
```

---

## 📁 项目结构概览

```bash
antlr-adapter-go/
├── analyzer/              # 封装统一分析入口
├── analyzers/antlr4/      # 各语言适配器（c、cpp、java、csharp、golang 等）
├── common/                # 公共结构定义与工具函数
├── example/               # 示例目录，演示如何独立调用各语言的解析器提取函数
│   ├── example_c.go           # C 示例
│   ├── example_cpp.go         # C++ 示例
│   ├── example_csharp.go      # C# 示例
│   ├── example_golang.go      # go 示例
│   ├── example_java.go        # Java 示例
├── web/                   # HTTP 接口路由与处理
├── main.go                # 启动入口
```

---
