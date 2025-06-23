// Code generated from CSharpPreprocessorParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpPreprocessorParser
import "github.com/antlr4-go/antlr/v4"

type BaseCSharpPreprocessorParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessorDeclaration(ctx *PreprocessorDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessorConditional(ctx *PreprocessorConditionalContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessorLine(ctx *PreprocessorLineContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessorDiagnostic(ctx *PreprocessorDiagnosticContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessorRegion(ctx *PreprocessorRegionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessorPragma(ctx *PreprocessorPragmaContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessorNullable(ctx *PreprocessorNullableContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitDirective_new_line_or_sharp(ctx *Directive_new_line_or_sharpContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpPreprocessorParserVisitor) VisitPreprocessor_expression(ctx *Preprocessor_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}
