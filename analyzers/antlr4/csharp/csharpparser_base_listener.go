// Code generated from CSharpParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpParser
import "github.com/antlr4-go/antlr/v4"

// BaseCSharpParserListener is a complete listener for a parse tree produced by CSharpParser.
type BaseCSharpParserListener struct{}

var _ CSharpParserListener = &BaseCSharpParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BaseCSharpParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BaseCSharpParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BaseCSharpParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BaseCSharpParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterCompilation_unit is called when production compilation_unit is entered.
func (s *BaseCSharpParserListener) EnterCompilation_unit(ctx *Compilation_unitContext) {}

// ExitCompilation_unit is called when production compilation_unit is exited.
func (s *BaseCSharpParserListener) ExitCompilation_unit(ctx *Compilation_unitContext) {}

// EnterNamespace_or_type_name is called when production namespace_or_type_name is entered.
func (s *BaseCSharpParserListener) EnterNamespace_or_type_name(ctx *Namespace_or_type_nameContext) {}

// ExitNamespace_or_type_name is called when production namespace_or_type_name is exited.
func (s *BaseCSharpParserListener) ExitNamespace_or_type_name(ctx *Namespace_or_type_nameContext) {}

// EnterType_ is called when production type_ is entered.
func (s *BaseCSharpParserListener) EnterType_(ctx *Type_Context) {}

// ExitType_ is called when production type_ is exited.
func (s *BaseCSharpParserListener) ExitType_(ctx *Type_Context) {}

// EnterBase_type is called when production base_type is entered.
func (s *BaseCSharpParserListener) EnterBase_type(ctx *Base_typeContext) {}

// ExitBase_type is called when production base_type is exited.
func (s *BaseCSharpParserListener) ExitBase_type(ctx *Base_typeContext) {}

// EnterTuple_type is called when production tuple_type is entered.
func (s *BaseCSharpParserListener) EnterTuple_type(ctx *Tuple_typeContext) {}

// ExitTuple_type is called when production tuple_type is exited.
func (s *BaseCSharpParserListener) ExitTuple_type(ctx *Tuple_typeContext) {}

// EnterTuple_element is called when production tuple_element is entered.
func (s *BaseCSharpParserListener) EnterTuple_element(ctx *Tuple_elementContext) {}

// ExitTuple_element is called when production tuple_element is exited.
func (s *BaseCSharpParserListener) ExitTuple_element(ctx *Tuple_elementContext) {}

// EnterSimple_type is called when production simple_type is entered.
func (s *BaseCSharpParserListener) EnterSimple_type(ctx *Simple_typeContext) {}

// ExitSimple_type is called when production simple_type is exited.
func (s *BaseCSharpParserListener) ExitSimple_type(ctx *Simple_typeContext) {}

// EnterNumeric_type is called when production numeric_type is entered.
func (s *BaseCSharpParserListener) EnterNumeric_type(ctx *Numeric_typeContext) {}

// ExitNumeric_type is called when production numeric_type is exited.
func (s *BaseCSharpParserListener) ExitNumeric_type(ctx *Numeric_typeContext) {}

// EnterIntegral_type is called when production integral_type is entered.
func (s *BaseCSharpParserListener) EnterIntegral_type(ctx *Integral_typeContext) {}

// ExitIntegral_type is called when production integral_type is exited.
func (s *BaseCSharpParserListener) ExitIntegral_type(ctx *Integral_typeContext) {}

// EnterFloating_point_type is called when production floating_point_type is entered.
func (s *BaseCSharpParserListener) EnterFloating_point_type(ctx *Floating_point_typeContext) {}

// ExitFloating_point_type is called when production floating_point_type is exited.
func (s *BaseCSharpParserListener) ExitFloating_point_type(ctx *Floating_point_typeContext) {}

// EnterClass_type is called when production class_type is entered.
func (s *BaseCSharpParserListener) EnterClass_type(ctx *Class_typeContext) {}

// ExitClass_type is called when production class_type is exited.
func (s *BaseCSharpParserListener) ExitClass_type(ctx *Class_typeContext) {}

// EnterType_argument_list is called when production type_argument_list is entered.
func (s *BaseCSharpParserListener) EnterType_argument_list(ctx *Type_argument_listContext) {}

// ExitType_argument_list is called when production type_argument_list is exited.
func (s *BaseCSharpParserListener) ExitType_argument_list(ctx *Type_argument_listContext) {}

// EnterArgument_list is called when production argument_list is entered.
func (s *BaseCSharpParserListener) EnterArgument_list(ctx *Argument_listContext) {}

// ExitArgument_list is called when production argument_list is exited.
func (s *BaseCSharpParserListener) ExitArgument_list(ctx *Argument_listContext) {}

// EnterArgument is called when production argument is entered.
func (s *BaseCSharpParserListener) EnterArgument(ctx *ArgumentContext) {}

// ExitArgument is called when production argument is exited.
func (s *BaseCSharpParserListener) ExitArgument(ctx *ArgumentContext) {}

// EnterExpression is called when production expression is entered.
func (s *BaseCSharpParserListener) EnterExpression(ctx *ExpressionContext) {}

// ExitExpression is called when production expression is exited.
func (s *BaseCSharpParserListener) ExitExpression(ctx *ExpressionContext) {}

// EnterNon_assignment_expression is called when production non_assignment_expression is entered.
func (s *BaseCSharpParserListener) EnterNon_assignment_expression(ctx *Non_assignment_expressionContext) {
}

// ExitNon_assignment_expression is called when production non_assignment_expression is exited.
func (s *BaseCSharpParserListener) ExitNon_assignment_expression(ctx *Non_assignment_expressionContext) {
}

// EnterAssignment is called when production assignment is entered.
func (s *BaseCSharpParserListener) EnterAssignment(ctx *AssignmentContext) {}

// ExitAssignment is called when production assignment is exited.
func (s *BaseCSharpParserListener) ExitAssignment(ctx *AssignmentContext) {}

// EnterAssignment_operator is called when production assignment_operator is entered.
func (s *BaseCSharpParserListener) EnterAssignment_operator(ctx *Assignment_operatorContext) {}

// ExitAssignment_operator is called when production assignment_operator is exited.
func (s *BaseCSharpParserListener) ExitAssignment_operator(ctx *Assignment_operatorContext) {}

// EnterConditional_expression is called when production conditional_expression is entered.
func (s *BaseCSharpParserListener) EnterConditional_expression(ctx *Conditional_expressionContext) {}

// ExitConditional_expression is called when production conditional_expression is exited.
func (s *BaseCSharpParserListener) ExitConditional_expression(ctx *Conditional_expressionContext) {}

// EnterNull_coalescing_expression is called when production null_coalescing_expression is entered.
func (s *BaseCSharpParserListener) EnterNull_coalescing_expression(ctx *Null_coalescing_expressionContext) {
}

// ExitNull_coalescing_expression is called when production null_coalescing_expression is exited.
func (s *BaseCSharpParserListener) ExitNull_coalescing_expression(ctx *Null_coalescing_expressionContext) {
}

// EnterConditional_or_expression is called when production conditional_or_expression is entered.
func (s *BaseCSharpParserListener) EnterConditional_or_expression(ctx *Conditional_or_expressionContext) {
}

// ExitConditional_or_expression is called when production conditional_or_expression is exited.
func (s *BaseCSharpParserListener) ExitConditional_or_expression(ctx *Conditional_or_expressionContext) {
}

// EnterConditional_and_expression is called when production conditional_and_expression is entered.
func (s *BaseCSharpParserListener) EnterConditional_and_expression(ctx *Conditional_and_expressionContext) {
}

// ExitConditional_and_expression is called when production conditional_and_expression is exited.
func (s *BaseCSharpParserListener) ExitConditional_and_expression(ctx *Conditional_and_expressionContext) {
}

// EnterInclusive_or_expression is called when production inclusive_or_expression is entered.
func (s *BaseCSharpParserListener) EnterInclusive_or_expression(ctx *Inclusive_or_expressionContext) {
}

// ExitInclusive_or_expression is called when production inclusive_or_expression is exited.
func (s *BaseCSharpParserListener) ExitInclusive_or_expression(ctx *Inclusive_or_expressionContext) {}

// EnterExclusive_or_expression is called when production exclusive_or_expression is entered.
func (s *BaseCSharpParserListener) EnterExclusive_or_expression(ctx *Exclusive_or_expressionContext) {
}

// ExitExclusive_or_expression is called when production exclusive_or_expression is exited.
func (s *BaseCSharpParserListener) ExitExclusive_or_expression(ctx *Exclusive_or_expressionContext) {}

// EnterAnd_expression is called when production and_expression is entered.
func (s *BaseCSharpParserListener) EnterAnd_expression(ctx *And_expressionContext) {}

// ExitAnd_expression is called when production and_expression is exited.
func (s *BaseCSharpParserListener) ExitAnd_expression(ctx *And_expressionContext) {}

// EnterEquality_expression is called when production equality_expression is entered.
func (s *BaseCSharpParserListener) EnterEquality_expression(ctx *Equality_expressionContext) {}

// ExitEquality_expression is called when production equality_expression is exited.
func (s *BaseCSharpParserListener) ExitEquality_expression(ctx *Equality_expressionContext) {}

// EnterRelational_expression is called when production relational_expression is entered.
func (s *BaseCSharpParserListener) EnterRelational_expression(ctx *Relational_expressionContext) {}

// ExitRelational_expression is called when production relational_expression is exited.
func (s *BaseCSharpParserListener) ExitRelational_expression(ctx *Relational_expressionContext) {}

// EnterShift_expression is called when production shift_expression is entered.
func (s *BaseCSharpParserListener) EnterShift_expression(ctx *Shift_expressionContext) {}

// ExitShift_expression is called when production shift_expression is exited.
func (s *BaseCSharpParserListener) ExitShift_expression(ctx *Shift_expressionContext) {}

// EnterAdditive_expression is called when production additive_expression is entered.
func (s *BaseCSharpParserListener) EnterAdditive_expression(ctx *Additive_expressionContext) {}

// ExitAdditive_expression is called when production additive_expression is exited.
func (s *BaseCSharpParserListener) ExitAdditive_expression(ctx *Additive_expressionContext) {}

// EnterMultiplicative_expression is called when production multiplicative_expression is entered.
func (s *BaseCSharpParserListener) EnterMultiplicative_expression(ctx *Multiplicative_expressionContext) {
}

// ExitMultiplicative_expression is called when production multiplicative_expression is exited.
func (s *BaseCSharpParserListener) ExitMultiplicative_expression(ctx *Multiplicative_expressionContext) {
}

// EnterSwitch_expression is called when production switch_expression is entered.
func (s *BaseCSharpParserListener) EnterSwitch_expression(ctx *Switch_expressionContext) {}

// ExitSwitch_expression is called when production switch_expression is exited.
func (s *BaseCSharpParserListener) ExitSwitch_expression(ctx *Switch_expressionContext) {}

// EnterSwitch_expression_arms is called when production switch_expression_arms is entered.
func (s *BaseCSharpParserListener) EnterSwitch_expression_arms(ctx *Switch_expression_armsContext) {}

// ExitSwitch_expression_arms is called when production switch_expression_arms is exited.
func (s *BaseCSharpParserListener) ExitSwitch_expression_arms(ctx *Switch_expression_armsContext) {}

// EnterSwitch_expression_arm is called when production switch_expression_arm is entered.
func (s *BaseCSharpParserListener) EnterSwitch_expression_arm(ctx *Switch_expression_armContext) {}

// ExitSwitch_expression_arm is called when production switch_expression_arm is exited.
func (s *BaseCSharpParserListener) ExitSwitch_expression_arm(ctx *Switch_expression_armContext) {}

// EnterRange_expression is called when production range_expression is entered.
func (s *BaseCSharpParserListener) EnterRange_expression(ctx *Range_expressionContext) {}

// ExitRange_expression is called when production range_expression is exited.
func (s *BaseCSharpParserListener) ExitRange_expression(ctx *Range_expressionContext) {}

// EnterUnary_expression is called when production unary_expression is entered.
func (s *BaseCSharpParserListener) EnterUnary_expression(ctx *Unary_expressionContext) {}

// ExitUnary_expression is called when production unary_expression is exited.
func (s *BaseCSharpParserListener) ExitUnary_expression(ctx *Unary_expressionContext) {}

// EnterCast_expression is called when production cast_expression is entered.
func (s *BaseCSharpParserListener) EnterCast_expression(ctx *Cast_expressionContext) {}

// ExitCast_expression is called when production cast_expression is exited.
func (s *BaseCSharpParserListener) ExitCast_expression(ctx *Cast_expressionContext) {}

// EnterPrimary_expression is called when production primary_expression is entered.
func (s *BaseCSharpParserListener) EnterPrimary_expression(ctx *Primary_expressionContext) {}

// ExitPrimary_expression is called when production primary_expression is exited.
func (s *BaseCSharpParserListener) ExitPrimary_expression(ctx *Primary_expressionContext) {}

// EnterLiteralExpression is called when production literalExpression is entered.
func (s *BaseCSharpParserListener) EnterLiteralExpression(ctx *LiteralExpressionContext) {}

// ExitLiteralExpression is called when production literalExpression is exited.
func (s *BaseCSharpParserListener) ExitLiteralExpression(ctx *LiteralExpressionContext) {}

// EnterSimpleNameExpression is called when production simpleNameExpression is entered.
func (s *BaseCSharpParserListener) EnterSimpleNameExpression(ctx *SimpleNameExpressionContext) {}

// ExitSimpleNameExpression is called when production simpleNameExpression is exited.
func (s *BaseCSharpParserListener) ExitSimpleNameExpression(ctx *SimpleNameExpressionContext) {}

// EnterParenthesisExpressions is called when production parenthesisExpressions is entered.
func (s *BaseCSharpParserListener) EnterParenthesisExpressions(ctx *ParenthesisExpressionsContext) {}

// ExitParenthesisExpressions is called when production parenthesisExpressions is exited.
func (s *BaseCSharpParserListener) ExitParenthesisExpressions(ctx *ParenthesisExpressionsContext) {}

// EnterMemberAccessExpression is called when production memberAccessExpression is entered.
func (s *BaseCSharpParserListener) EnterMemberAccessExpression(ctx *MemberAccessExpressionContext) {}

// ExitMemberAccessExpression is called when production memberAccessExpression is exited.
func (s *BaseCSharpParserListener) ExitMemberAccessExpression(ctx *MemberAccessExpressionContext) {}

// EnterLiteralAccessExpression is called when production literalAccessExpression is entered.
func (s *BaseCSharpParserListener) EnterLiteralAccessExpression(ctx *LiteralAccessExpressionContext) {
}

// ExitLiteralAccessExpression is called when production literalAccessExpression is exited.
func (s *BaseCSharpParserListener) ExitLiteralAccessExpression(ctx *LiteralAccessExpressionContext) {}

// EnterThisReferenceExpression is called when production thisReferenceExpression is entered.
func (s *BaseCSharpParserListener) EnterThisReferenceExpression(ctx *ThisReferenceExpressionContext) {
}

// ExitThisReferenceExpression is called when production thisReferenceExpression is exited.
func (s *BaseCSharpParserListener) ExitThisReferenceExpression(ctx *ThisReferenceExpressionContext) {}

// EnterBaseAccessExpression is called when production baseAccessExpression is entered.
func (s *BaseCSharpParserListener) EnterBaseAccessExpression(ctx *BaseAccessExpressionContext) {}

// ExitBaseAccessExpression is called when production baseAccessExpression is exited.
func (s *BaseCSharpParserListener) ExitBaseAccessExpression(ctx *BaseAccessExpressionContext) {}

// EnterObjectCreationExpression is called when production objectCreationExpression is entered.
func (s *BaseCSharpParserListener) EnterObjectCreationExpression(ctx *ObjectCreationExpressionContext) {
}

// ExitObjectCreationExpression is called when production objectCreationExpression is exited.
func (s *BaseCSharpParserListener) ExitObjectCreationExpression(ctx *ObjectCreationExpressionContext) {
}

// EnterTupleExpression is called when production tupleExpression is entered.
func (s *BaseCSharpParserListener) EnterTupleExpression(ctx *TupleExpressionContext) {}

// ExitTupleExpression is called when production tupleExpression is exited.
func (s *BaseCSharpParserListener) ExitTupleExpression(ctx *TupleExpressionContext) {}

// EnterTypeofExpression is called when production typeofExpression is entered.
func (s *BaseCSharpParserListener) EnterTypeofExpression(ctx *TypeofExpressionContext) {}

// ExitTypeofExpression is called when production typeofExpression is exited.
func (s *BaseCSharpParserListener) ExitTypeofExpression(ctx *TypeofExpressionContext) {}

// EnterCheckedExpression is called when production checkedExpression is entered.
func (s *BaseCSharpParserListener) EnterCheckedExpression(ctx *CheckedExpressionContext) {}

// ExitCheckedExpression is called when production checkedExpression is exited.
func (s *BaseCSharpParserListener) ExitCheckedExpression(ctx *CheckedExpressionContext) {}

// EnterUncheckedExpression is called when production uncheckedExpression is entered.
func (s *BaseCSharpParserListener) EnterUncheckedExpression(ctx *UncheckedExpressionContext) {}

// ExitUncheckedExpression is called when production uncheckedExpression is exited.
func (s *BaseCSharpParserListener) ExitUncheckedExpression(ctx *UncheckedExpressionContext) {}

// EnterDefaultValueExpression is called when production defaultValueExpression is entered.
func (s *BaseCSharpParserListener) EnterDefaultValueExpression(ctx *DefaultValueExpressionContext) {}

// ExitDefaultValueExpression is called when production defaultValueExpression is exited.
func (s *BaseCSharpParserListener) ExitDefaultValueExpression(ctx *DefaultValueExpressionContext) {}

// EnterAnonymousMethodExpression is called when production anonymousMethodExpression is entered.
func (s *BaseCSharpParserListener) EnterAnonymousMethodExpression(ctx *AnonymousMethodExpressionContext) {
}

// ExitAnonymousMethodExpression is called when production anonymousMethodExpression is exited.
func (s *BaseCSharpParserListener) ExitAnonymousMethodExpression(ctx *AnonymousMethodExpressionContext) {
}

// EnterSizeofExpression is called when production sizeofExpression is entered.
func (s *BaseCSharpParserListener) EnterSizeofExpression(ctx *SizeofExpressionContext) {}

// ExitSizeofExpression is called when production sizeofExpression is exited.
func (s *BaseCSharpParserListener) ExitSizeofExpression(ctx *SizeofExpressionContext) {}

// EnterNameofExpression is called when production nameofExpression is entered.
func (s *BaseCSharpParserListener) EnterNameofExpression(ctx *NameofExpressionContext) {}

// ExitNameofExpression is called when production nameofExpression is exited.
func (s *BaseCSharpParserListener) ExitNameofExpression(ctx *NameofExpressionContext) {}

// EnterThrowable_expression is called when production throwable_expression is entered.
func (s *BaseCSharpParserListener) EnterThrowable_expression(ctx *Throwable_expressionContext) {}

// ExitThrowable_expression is called when production throwable_expression is exited.
func (s *BaseCSharpParserListener) ExitThrowable_expression(ctx *Throwable_expressionContext) {}

// EnterThrow_expression is called when production throw_expression is entered.
func (s *BaseCSharpParserListener) EnterThrow_expression(ctx *Throw_expressionContext) {}

// ExitThrow_expression is called when production throw_expression is exited.
func (s *BaseCSharpParserListener) ExitThrow_expression(ctx *Throw_expressionContext) {}

// EnterMember_access is called when production member_access is entered.
func (s *BaseCSharpParserListener) EnterMember_access(ctx *Member_accessContext) {}

// ExitMember_access is called when production member_access is exited.
func (s *BaseCSharpParserListener) ExitMember_access(ctx *Member_accessContext) {}

// EnterBracket_expression is called when production bracket_expression is entered.
func (s *BaseCSharpParserListener) EnterBracket_expression(ctx *Bracket_expressionContext) {}

// ExitBracket_expression is called when production bracket_expression is exited.
func (s *BaseCSharpParserListener) ExitBracket_expression(ctx *Bracket_expressionContext) {}

// EnterIndexer_argument is called when production indexer_argument is entered.
func (s *BaseCSharpParserListener) EnterIndexer_argument(ctx *Indexer_argumentContext) {}

// ExitIndexer_argument is called when production indexer_argument is exited.
func (s *BaseCSharpParserListener) ExitIndexer_argument(ctx *Indexer_argumentContext) {}

// EnterPredefined_type is called when production predefined_type is entered.
func (s *BaseCSharpParserListener) EnterPredefined_type(ctx *Predefined_typeContext) {}

// ExitPredefined_type is called when production predefined_type is exited.
func (s *BaseCSharpParserListener) ExitPredefined_type(ctx *Predefined_typeContext) {}

// EnterExpression_list is called when production expression_list is entered.
func (s *BaseCSharpParserListener) EnterExpression_list(ctx *Expression_listContext) {}

// ExitExpression_list is called when production expression_list is exited.
func (s *BaseCSharpParserListener) ExitExpression_list(ctx *Expression_listContext) {}

// EnterObject_or_collection_initializer is called when production object_or_collection_initializer is entered.
func (s *BaseCSharpParserListener) EnterObject_or_collection_initializer(ctx *Object_or_collection_initializerContext) {
}

// ExitObject_or_collection_initializer is called when production object_or_collection_initializer is exited.
func (s *BaseCSharpParserListener) ExitObject_or_collection_initializer(ctx *Object_or_collection_initializerContext) {
}

// EnterObject_initializer is called when production object_initializer is entered.
func (s *BaseCSharpParserListener) EnterObject_initializer(ctx *Object_initializerContext) {}

// ExitObject_initializer is called when production object_initializer is exited.
func (s *BaseCSharpParserListener) ExitObject_initializer(ctx *Object_initializerContext) {}

// EnterMember_initializer_list is called when production member_initializer_list is entered.
func (s *BaseCSharpParserListener) EnterMember_initializer_list(ctx *Member_initializer_listContext) {
}

// ExitMember_initializer_list is called when production member_initializer_list is exited.
func (s *BaseCSharpParserListener) ExitMember_initializer_list(ctx *Member_initializer_listContext) {}

// EnterMember_initializer is called when production member_initializer is entered.
func (s *BaseCSharpParserListener) EnterMember_initializer(ctx *Member_initializerContext) {}

// ExitMember_initializer is called when production member_initializer is exited.
func (s *BaseCSharpParserListener) ExitMember_initializer(ctx *Member_initializerContext) {}

// EnterInitializer_value is called when production initializer_value is entered.
func (s *BaseCSharpParserListener) EnterInitializer_value(ctx *Initializer_valueContext) {}

// ExitInitializer_value is called when production initializer_value is exited.
func (s *BaseCSharpParserListener) ExitInitializer_value(ctx *Initializer_valueContext) {}

// EnterCollection_initializer is called when production collection_initializer is entered.
func (s *BaseCSharpParserListener) EnterCollection_initializer(ctx *Collection_initializerContext) {}

// ExitCollection_initializer is called when production collection_initializer is exited.
func (s *BaseCSharpParserListener) ExitCollection_initializer(ctx *Collection_initializerContext) {}

// EnterElement_initializer is called when production element_initializer is entered.
func (s *BaseCSharpParserListener) EnterElement_initializer(ctx *Element_initializerContext) {}

// ExitElement_initializer is called when production element_initializer is exited.
func (s *BaseCSharpParserListener) ExitElement_initializer(ctx *Element_initializerContext) {}

// EnterAnonymous_object_initializer is called when production anonymous_object_initializer is entered.
func (s *BaseCSharpParserListener) EnterAnonymous_object_initializer(ctx *Anonymous_object_initializerContext) {
}

// ExitAnonymous_object_initializer is called when production anonymous_object_initializer is exited.
func (s *BaseCSharpParserListener) ExitAnonymous_object_initializer(ctx *Anonymous_object_initializerContext) {
}

// EnterMember_declarator_list is called when production member_declarator_list is entered.
func (s *BaseCSharpParserListener) EnterMember_declarator_list(ctx *Member_declarator_listContext) {}

// ExitMember_declarator_list is called when production member_declarator_list is exited.
func (s *BaseCSharpParserListener) ExitMember_declarator_list(ctx *Member_declarator_listContext) {}

// EnterMember_declarator is called when production member_declarator is entered.
func (s *BaseCSharpParserListener) EnterMember_declarator(ctx *Member_declaratorContext) {}

// ExitMember_declarator is called when production member_declarator is exited.
func (s *BaseCSharpParserListener) ExitMember_declarator(ctx *Member_declaratorContext) {}

// EnterUnbound_type_name is called when production unbound_type_name is entered.
func (s *BaseCSharpParserListener) EnterUnbound_type_name(ctx *Unbound_type_nameContext) {}

// ExitUnbound_type_name is called when production unbound_type_name is exited.
func (s *BaseCSharpParserListener) ExitUnbound_type_name(ctx *Unbound_type_nameContext) {}

// EnterGeneric_dimension_specifier is called when production generic_dimension_specifier is entered.
func (s *BaseCSharpParserListener) EnterGeneric_dimension_specifier(ctx *Generic_dimension_specifierContext) {
}

// ExitGeneric_dimension_specifier is called when production generic_dimension_specifier is exited.
func (s *BaseCSharpParserListener) ExitGeneric_dimension_specifier(ctx *Generic_dimension_specifierContext) {
}

// EnterIsType is called when production isType is entered.
func (s *BaseCSharpParserListener) EnterIsType(ctx *IsTypeContext) {}

// ExitIsType is called when production isType is exited.
func (s *BaseCSharpParserListener) ExitIsType(ctx *IsTypeContext) {}

// EnterIsTypePatternArms is called when production isTypePatternArms is entered.
func (s *BaseCSharpParserListener) EnterIsTypePatternArms(ctx *IsTypePatternArmsContext) {}

// ExitIsTypePatternArms is called when production isTypePatternArms is exited.
func (s *BaseCSharpParserListener) ExitIsTypePatternArms(ctx *IsTypePatternArmsContext) {}

// EnterIsTypePatternArm is called when production isTypePatternArm is entered.
func (s *BaseCSharpParserListener) EnterIsTypePatternArm(ctx *IsTypePatternArmContext) {}

// ExitIsTypePatternArm is called when production isTypePatternArm is exited.
func (s *BaseCSharpParserListener) ExitIsTypePatternArm(ctx *IsTypePatternArmContext) {}

// EnterLambda_expression is called when production lambda_expression is entered.
func (s *BaseCSharpParserListener) EnterLambda_expression(ctx *Lambda_expressionContext) {}

// ExitLambda_expression is called when production lambda_expression is exited.
func (s *BaseCSharpParserListener) ExitLambda_expression(ctx *Lambda_expressionContext) {}

// EnterAnonymous_function_signature is called when production anonymous_function_signature is entered.
func (s *BaseCSharpParserListener) EnterAnonymous_function_signature(ctx *Anonymous_function_signatureContext) {
}

// ExitAnonymous_function_signature is called when production anonymous_function_signature is exited.
func (s *BaseCSharpParserListener) ExitAnonymous_function_signature(ctx *Anonymous_function_signatureContext) {
}

// EnterExplicit_anonymous_function_parameter_list is called when production explicit_anonymous_function_parameter_list is entered.
func (s *BaseCSharpParserListener) EnterExplicit_anonymous_function_parameter_list(ctx *Explicit_anonymous_function_parameter_listContext) {
}

// ExitExplicit_anonymous_function_parameter_list is called when production explicit_anonymous_function_parameter_list is exited.
func (s *BaseCSharpParserListener) ExitExplicit_anonymous_function_parameter_list(ctx *Explicit_anonymous_function_parameter_listContext) {
}

// EnterExplicit_anonymous_function_parameter is called when production explicit_anonymous_function_parameter is entered.
func (s *BaseCSharpParserListener) EnterExplicit_anonymous_function_parameter(ctx *Explicit_anonymous_function_parameterContext) {
}

// ExitExplicit_anonymous_function_parameter is called when production explicit_anonymous_function_parameter is exited.
func (s *BaseCSharpParserListener) ExitExplicit_anonymous_function_parameter(ctx *Explicit_anonymous_function_parameterContext) {
}

// EnterImplicit_anonymous_function_parameter_list is called when production implicit_anonymous_function_parameter_list is entered.
func (s *BaseCSharpParserListener) EnterImplicit_anonymous_function_parameter_list(ctx *Implicit_anonymous_function_parameter_listContext) {
}

// ExitImplicit_anonymous_function_parameter_list is called when production implicit_anonymous_function_parameter_list is exited.
func (s *BaseCSharpParserListener) ExitImplicit_anonymous_function_parameter_list(ctx *Implicit_anonymous_function_parameter_listContext) {
}

// EnterAnonymous_function_body is called when production anonymous_function_body is entered.
func (s *BaseCSharpParserListener) EnterAnonymous_function_body(ctx *Anonymous_function_bodyContext) {
}

// ExitAnonymous_function_body is called when production anonymous_function_body is exited.
func (s *BaseCSharpParserListener) ExitAnonymous_function_body(ctx *Anonymous_function_bodyContext) {}

// EnterQuery_expression is called when production query_expression is entered.
func (s *BaseCSharpParserListener) EnterQuery_expression(ctx *Query_expressionContext) {}

// ExitQuery_expression is called when production query_expression is exited.
func (s *BaseCSharpParserListener) ExitQuery_expression(ctx *Query_expressionContext) {}

// EnterFrom_clause is called when production from_clause is entered.
func (s *BaseCSharpParserListener) EnterFrom_clause(ctx *From_clauseContext) {}

// ExitFrom_clause is called when production from_clause is exited.
func (s *BaseCSharpParserListener) ExitFrom_clause(ctx *From_clauseContext) {}

// EnterQuery_body is called when production query_body is entered.
func (s *BaseCSharpParserListener) EnterQuery_body(ctx *Query_bodyContext) {}

// ExitQuery_body is called when production query_body is exited.
func (s *BaseCSharpParserListener) ExitQuery_body(ctx *Query_bodyContext) {}

// EnterQuery_body_clause is called when production query_body_clause is entered.
func (s *BaseCSharpParserListener) EnterQuery_body_clause(ctx *Query_body_clauseContext) {}

// ExitQuery_body_clause is called when production query_body_clause is exited.
func (s *BaseCSharpParserListener) ExitQuery_body_clause(ctx *Query_body_clauseContext) {}

// EnterLet_clause is called when production let_clause is entered.
func (s *BaseCSharpParserListener) EnterLet_clause(ctx *Let_clauseContext) {}

// ExitLet_clause is called when production let_clause is exited.
func (s *BaseCSharpParserListener) ExitLet_clause(ctx *Let_clauseContext) {}

// EnterWhere_clause is called when production where_clause is entered.
func (s *BaseCSharpParserListener) EnterWhere_clause(ctx *Where_clauseContext) {}

// ExitWhere_clause is called when production where_clause is exited.
func (s *BaseCSharpParserListener) ExitWhere_clause(ctx *Where_clauseContext) {}

// EnterCombined_join_clause is called when production combined_join_clause is entered.
func (s *BaseCSharpParserListener) EnterCombined_join_clause(ctx *Combined_join_clauseContext) {}

// ExitCombined_join_clause is called when production combined_join_clause is exited.
func (s *BaseCSharpParserListener) ExitCombined_join_clause(ctx *Combined_join_clauseContext) {}

// EnterOrderby_clause is called when production orderby_clause is entered.
func (s *BaseCSharpParserListener) EnterOrderby_clause(ctx *Orderby_clauseContext) {}

// ExitOrderby_clause is called when production orderby_clause is exited.
func (s *BaseCSharpParserListener) ExitOrderby_clause(ctx *Orderby_clauseContext) {}

// EnterOrdering is called when production ordering is entered.
func (s *BaseCSharpParserListener) EnterOrdering(ctx *OrderingContext) {}

// ExitOrdering is called when production ordering is exited.
func (s *BaseCSharpParserListener) ExitOrdering(ctx *OrderingContext) {}

// EnterSelect_or_group_clause is called when production select_or_group_clause is entered.
func (s *BaseCSharpParserListener) EnterSelect_or_group_clause(ctx *Select_or_group_clauseContext) {}

// ExitSelect_or_group_clause is called when production select_or_group_clause is exited.
func (s *BaseCSharpParserListener) ExitSelect_or_group_clause(ctx *Select_or_group_clauseContext) {}

// EnterQuery_continuation is called when production query_continuation is entered.
func (s *BaseCSharpParserListener) EnterQuery_continuation(ctx *Query_continuationContext) {}

// ExitQuery_continuation is called when production query_continuation is exited.
func (s *BaseCSharpParserListener) ExitQuery_continuation(ctx *Query_continuationContext) {}

// EnterStatement is called when production statement is entered.
func (s *BaseCSharpParserListener) EnterStatement(ctx *StatementContext) {}

// ExitStatement is called when production statement is exited.
func (s *BaseCSharpParserListener) ExitStatement(ctx *StatementContext) {}

// EnterDeclarationStatement is called when production declarationStatement is entered.
func (s *BaseCSharpParserListener) EnterDeclarationStatement(ctx *DeclarationStatementContext) {}

// ExitDeclarationStatement is called when production declarationStatement is exited.
func (s *BaseCSharpParserListener) ExitDeclarationStatement(ctx *DeclarationStatementContext) {}

// EnterLocal_function_declaration is called when production local_function_declaration is entered.
func (s *BaseCSharpParserListener) EnterLocal_function_declaration(ctx *Local_function_declarationContext) {
}

// ExitLocal_function_declaration is called when production local_function_declaration is exited.
func (s *BaseCSharpParserListener) ExitLocal_function_declaration(ctx *Local_function_declarationContext) {
}

// EnterLocal_function_header is called when production local_function_header is entered.
func (s *BaseCSharpParserListener) EnterLocal_function_header(ctx *Local_function_headerContext) {}

// ExitLocal_function_header is called when production local_function_header is exited.
func (s *BaseCSharpParserListener) ExitLocal_function_header(ctx *Local_function_headerContext) {}

// EnterLocal_function_modifiers is called when production local_function_modifiers is entered.
func (s *BaseCSharpParserListener) EnterLocal_function_modifiers(ctx *Local_function_modifiersContext) {
}

// ExitLocal_function_modifiers is called when production local_function_modifiers is exited.
func (s *BaseCSharpParserListener) ExitLocal_function_modifiers(ctx *Local_function_modifiersContext) {
}

// EnterLocal_function_body is called when production local_function_body is entered.
func (s *BaseCSharpParserListener) EnterLocal_function_body(ctx *Local_function_bodyContext) {}

// ExitLocal_function_body is called when production local_function_body is exited.
func (s *BaseCSharpParserListener) ExitLocal_function_body(ctx *Local_function_bodyContext) {}

// EnterLabeled_Statement is called when production labeled_Statement is entered.
func (s *BaseCSharpParserListener) EnterLabeled_Statement(ctx *Labeled_StatementContext) {}

// ExitLabeled_Statement is called when production labeled_Statement is exited.
func (s *BaseCSharpParserListener) ExitLabeled_Statement(ctx *Labeled_StatementContext) {}

// EnterEmbedded_statement is called when production embedded_statement is entered.
func (s *BaseCSharpParserListener) EnterEmbedded_statement(ctx *Embedded_statementContext) {}

// ExitEmbedded_statement is called when production embedded_statement is exited.
func (s *BaseCSharpParserListener) ExitEmbedded_statement(ctx *Embedded_statementContext) {}

// EnterTheEmptyStatement is called when production theEmptyStatement is entered.
func (s *BaseCSharpParserListener) EnterTheEmptyStatement(ctx *TheEmptyStatementContext) {}

// ExitTheEmptyStatement is called when production theEmptyStatement is exited.
func (s *BaseCSharpParserListener) ExitTheEmptyStatement(ctx *TheEmptyStatementContext) {}

// EnterExpressionStatement is called when production expressionStatement is entered.
func (s *BaseCSharpParserListener) EnterExpressionStatement(ctx *ExpressionStatementContext) {}

// ExitExpressionStatement is called when production expressionStatement is exited.
func (s *BaseCSharpParserListener) ExitExpressionStatement(ctx *ExpressionStatementContext) {}

// EnterIfStatement is called when production ifStatement is entered.
func (s *BaseCSharpParserListener) EnterIfStatement(ctx *IfStatementContext) {}

// ExitIfStatement is called when production ifStatement is exited.
func (s *BaseCSharpParserListener) ExitIfStatement(ctx *IfStatementContext) {}

// EnterSwitchStatement is called when production switchStatement is entered.
func (s *BaseCSharpParserListener) EnterSwitchStatement(ctx *SwitchStatementContext) {}

// ExitSwitchStatement is called when production switchStatement is exited.
func (s *BaseCSharpParserListener) ExitSwitchStatement(ctx *SwitchStatementContext) {}

// EnterWhileStatement is called when production whileStatement is entered.
func (s *BaseCSharpParserListener) EnterWhileStatement(ctx *WhileStatementContext) {}

// ExitWhileStatement is called when production whileStatement is exited.
func (s *BaseCSharpParserListener) ExitWhileStatement(ctx *WhileStatementContext) {}

// EnterDoStatement is called when production doStatement is entered.
func (s *BaseCSharpParserListener) EnterDoStatement(ctx *DoStatementContext) {}

// ExitDoStatement is called when production doStatement is exited.
func (s *BaseCSharpParserListener) ExitDoStatement(ctx *DoStatementContext) {}

// EnterForStatement is called when production forStatement is entered.
func (s *BaseCSharpParserListener) EnterForStatement(ctx *ForStatementContext) {}

// ExitForStatement is called when production forStatement is exited.
func (s *BaseCSharpParserListener) ExitForStatement(ctx *ForStatementContext) {}

// EnterForeachStatement is called when production foreachStatement is entered.
func (s *BaseCSharpParserListener) EnterForeachStatement(ctx *ForeachStatementContext) {}

// ExitForeachStatement is called when production foreachStatement is exited.
func (s *BaseCSharpParserListener) ExitForeachStatement(ctx *ForeachStatementContext) {}

// EnterBreakStatement is called when production breakStatement is entered.
func (s *BaseCSharpParserListener) EnterBreakStatement(ctx *BreakStatementContext) {}

// ExitBreakStatement is called when production breakStatement is exited.
func (s *BaseCSharpParserListener) ExitBreakStatement(ctx *BreakStatementContext) {}

// EnterContinueStatement is called when production continueStatement is entered.
func (s *BaseCSharpParserListener) EnterContinueStatement(ctx *ContinueStatementContext) {}

// ExitContinueStatement is called when production continueStatement is exited.
func (s *BaseCSharpParserListener) ExitContinueStatement(ctx *ContinueStatementContext) {}

// EnterGotoStatement is called when production gotoStatement is entered.
func (s *BaseCSharpParserListener) EnterGotoStatement(ctx *GotoStatementContext) {}

// ExitGotoStatement is called when production gotoStatement is exited.
func (s *BaseCSharpParserListener) ExitGotoStatement(ctx *GotoStatementContext) {}

// EnterReturnStatement is called when production returnStatement is entered.
func (s *BaseCSharpParserListener) EnterReturnStatement(ctx *ReturnStatementContext) {}

// ExitReturnStatement is called when production returnStatement is exited.
func (s *BaseCSharpParserListener) ExitReturnStatement(ctx *ReturnStatementContext) {}

// EnterThrowStatement is called when production throwStatement is entered.
func (s *BaseCSharpParserListener) EnterThrowStatement(ctx *ThrowStatementContext) {}

// ExitThrowStatement is called when production throwStatement is exited.
func (s *BaseCSharpParserListener) ExitThrowStatement(ctx *ThrowStatementContext) {}

// EnterTryStatement is called when production tryStatement is entered.
func (s *BaseCSharpParserListener) EnterTryStatement(ctx *TryStatementContext) {}

// ExitTryStatement is called when production tryStatement is exited.
func (s *BaseCSharpParserListener) ExitTryStatement(ctx *TryStatementContext) {}

// EnterCheckedStatement is called when production checkedStatement is entered.
func (s *BaseCSharpParserListener) EnterCheckedStatement(ctx *CheckedStatementContext) {}

// ExitCheckedStatement is called when production checkedStatement is exited.
func (s *BaseCSharpParserListener) ExitCheckedStatement(ctx *CheckedStatementContext) {}

// EnterUncheckedStatement is called when production uncheckedStatement is entered.
func (s *BaseCSharpParserListener) EnterUncheckedStatement(ctx *UncheckedStatementContext) {}

// ExitUncheckedStatement is called when production uncheckedStatement is exited.
func (s *BaseCSharpParserListener) ExitUncheckedStatement(ctx *UncheckedStatementContext) {}

// EnterLockStatement is called when production lockStatement is entered.
func (s *BaseCSharpParserListener) EnterLockStatement(ctx *LockStatementContext) {}

// ExitLockStatement is called when production lockStatement is exited.
func (s *BaseCSharpParserListener) ExitLockStatement(ctx *LockStatementContext) {}

// EnterUsingStatement is called when production usingStatement is entered.
func (s *BaseCSharpParserListener) EnterUsingStatement(ctx *UsingStatementContext) {}

// ExitUsingStatement is called when production usingStatement is exited.
func (s *BaseCSharpParserListener) ExitUsingStatement(ctx *UsingStatementContext) {}

// EnterYieldStatement is called when production yieldStatement is entered.
func (s *BaseCSharpParserListener) EnterYieldStatement(ctx *YieldStatementContext) {}

// ExitYieldStatement is called when production yieldStatement is exited.
func (s *BaseCSharpParserListener) ExitYieldStatement(ctx *YieldStatementContext) {}

// EnterUnsafeStatement is called when production unsafeStatement is entered.
func (s *BaseCSharpParserListener) EnterUnsafeStatement(ctx *UnsafeStatementContext) {}

// ExitUnsafeStatement is called when production unsafeStatement is exited.
func (s *BaseCSharpParserListener) ExitUnsafeStatement(ctx *UnsafeStatementContext) {}

// EnterFixedStatement is called when production fixedStatement is entered.
func (s *BaseCSharpParserListener) EnterFixedStatement(ctx *FixedStatementContext) {}

// ExitFixedStatement is called when production fixedStatement is exited.
func (s *BaseCSharpParserListener) ExitFixedStatement(ctx *FixedStatementContext) {}

// EnterBlock is called when production block is entered.
func (s *BaseCSharpParserListener) EnterBlock(ctx *BlockContext) {}

// ExitBlock is called when production block is exited.
func (s *BaseCSharpParserListener) ExitBlock(ctx *BlockContext) {}

// EnterLocal_variable_declaration is called when production local_variable_declaration is entered.
func (s *BaseCSharpParserListener) EnterLocal_variable_declaration(ctx *Local_variable_declarationContext) {
}

// ExitLocal_variable_declaration is called when production local_variable_declaration is exited.
func (s *BaseCSharpParserListener) ExitLocal_variable_declaration(ctx *Local_variable_declarationContext) {
}

// EnterLocal_variable_type is called when production local_variable_type is entered.
func (s *BaseCSharpParserListener) EnterLocal_variable_type(ctx *Local_variable_typeContext) {}

// ExitLocal_variable_type is called when production local_variable_type is exited.
func (s *BaseCSharpParserListener) ExitLocal_variable_type(ctx *Local_variable_typeContext) {}

// EnterLocal_variable_declarator is called when production local_variable_declarator is entered.
func (s *BaseCSharpParserListener) EnterLocal_variable_declarator(ctx *Local_variable_declaratorContext) {
}

// ExitLocal_variable_declarator is called when production local_variable_declarator is exited.
func (s *BaseCSharpParserListener) ExitLocal_variable_declarator(ctx *Local_variable_declaratorContext) {
}

// EnterLocal_variable_initializer is called when production local_variable_initializer is entered.
func (s *BaseCSharpParserListener) EnterLocal_variable_initializer(ctx *Local_variable_initializerContext) {
}

// ExitLocal_variable_initializer is called when production local_variable_initializer is exited.
func (s *BaseCSharpParserListener) ExitLocal_variable_initializer(ctx *Local_variable_initializerContext) {
}

// EnterLocal_constant_declaration is called when production local_constant_declaration is entered.
func (s *BaseCSharpParserListener) EnterLocal_constant_declaration(ctx *Local_constant_declarationContext) {
}

// ExitLocal_constant_declaration is called when production local_constant_declaration is exited.
func (s *BaseCSharpParserListener) ExitLocal_constant_declaration(ctx *Local_constant_declarationContext) {
}

// EnterIf_body is called when production if_body is entered.
func (s *BaseCSharpParserListener) EnterIf_body(ctx *If_bodyContext) {}

// ExitIf_body is called when production if_body is exited.
func (s *BaseCSharpParserListener) ExitIf_body(ctx *If_bodyContext) {}

// EnterSwitch_section is called when production switch_section is entered.
func (s *BaseCSharpParserListener) EnterSwitch_section(ctx *Switch_sectionContext) {}

// ExitSwitch_section is called when production switch_section is exited.
func (s *BaseCSharpParserListener) ExitSwitch_section(ctx *Switch_sectionContext) {}

// EnterSwitch_label is called when production switch_label is entered.
func (s *BaseCSharpParserListener) EnterSwitch_label(ctx *Switch_labelContext) {}

// ExitSwitch_label is called when production switch_label is exited.
func (s *BaseCSharpParserListener) ExitSwitch_label(ctx *Switch_labelContext) {}

// EnterCase_guard is called when production case_guard is entered.
func (s *BaseCSharpParserListener) EnterCase_guard(ctx *Case_guardContext) {}

// ExitCase_guard is called when production case_guard is exited.
func (s *BaseCSharpParserListener) ExitCase_guard(ctx *Case_guardContext) {}

// EnterStatement_list is called when production statement_list is entered.
func (s *BaseCSharpParserListener) EnterStatement_list(ctx *Statement_listContext) {}

// ExitStatement_list is called when production statement_list is exited.
func (s *BaseCSharpParserListener) ExitStatement_list(ctx *Statement_listContext) {}

// EnterFor_initializer is called when production for_initializer is entered.
func (s *BaseCSharpParserListener) EnterFor_initializer(ctx *For_initializerContext) {}

// ExitFor_initializer is called when production for_initializer is exited.
func (s *BaseCSharpParserListener) ExitFor_initializer(ctx *For_initializerContext) {}

// EnterFor_iterator is called when production for_iterator is entered.
func (s *BaseCSharpParserListener) EnterFor_iterator(ctx *For_iteratorContext) {}

// ExitFor_iterator is called when production for_iterator is exited.
func (s *BaseCSharpParserListener) ExitFor_iterator(ctx *For_iteratorContext) {}

// EnterCatch_clauses is called when production catch_clauses is entered.
func (s *BaseCSharpParserListener) EnterCatch_clauses(ctx *Catch_clausesContext) {}

// ExitCatch_clauses is called when production catch_clauses is exited.
func (s *BaseCSharpParserListener) ExitCatch_clauses(ctx *Catch_clausesContext) {}

// EnterSpecific_catch_clause is called when production specific_catch_clause is entered.
func (s *BaseCSharpParserListener) EnterSpecific_catch_clause(ctx *Specific_catch_clauseContext) {}

// ExitSpecific_catch_clause is called when production specific_catch_clause is exited.
func (s *BaseCSharpParserListener) ExitSpecific_catch_clause(ctx *Specific_catch_clauseContext) {}

// EnterGeneral_catch_clause is called when production general_catch_clause is entered.
func (s *BaseCSharpParserListener) EnterGeneral_catch_clause(ctx *General_catch_clauseContext) {}

// ExitGeneral_catch_clause is called when production general_catch_clause is exited.
func (s *BaseCSharpParserListener) ExitGeneral_catch_clause(ctx *General_catch_clauseContext) {}

// EnterException_filter is called when production exception_filter is entered.
func (s *BaseCSharpParserListener) EnterException_filter(ctx *Exception_filterContext) {}

// ExitException_filter is called when production exception_filter is exited.
func (s *BaseCSharpParserListener) ExitException_filter(ctx *Exception_filterContext) {}

// EnterFinally_clause is called when production finally_clause is entered.
func (s *BaseCSharpParserListener) EnterFinally_clause(ctx *Finally_clauseContext) {}

// ExitFinally_clause is called when production finally_clause is exited.
func (s *BaseCSharpParserListener) ExitFinally_clause(ctx *Finally_clauseContext) {}

// EnterResource_acquisition is called when production resource_acquisition is entered.
func (s *BaseCSharpParserListener) EnterResource_acquisition(ctx *Resource_acquisitionContext) {}

// ExitResource_acquisition is called when production resource_acquisition is exited.
func (s *BaseCSharpParserListener) ExitResource_acquisition(ctx *Resource_acquisitionContext) {}

// EnterNamespace_declaration is called when production namespace_declaration is entered.
func (s *BaseCSharpParserListener) EnterNamespace_declaration(ctx *Namespace_declarationContext) {}

// ExitNamespace_declaration is called when production namespace_declaration is exited.
func (s *BaseCSharpParserListener) ExitNamespace_declaration(ctx *Namespace_declarationContext) {}

// EnterQualified_identifier is called when production qualified_identifier is entered.
func (s *BaseCSharpParserListener) EnterQualified_identifier(ctx *Qualified_identifierContext) {}

// ExitQualified_identifier is called when production qualified_identifier is exited.
func (s *BaseCSharpParserListener) ExitQualified_identifier(ctx *Qualified_identifierContext) {}

// EnterNamespace_body is called when production namespace_body is entered.
func (s *BaseCSharpParserListener) EnterNamespace_body(ctx *Namespace_bodyContext) {}

// ExitNamespace_body is called when production namespace_body is exited.
func (s *BaseCSharpParserListener) ExitNamespace_body(ctx *Namespace_bodyContext) {}

// EnterExtern_alias_directives is called when production extern_alias_directives is entered.
func (s *BaseCSharpParserListener) EnterExtern_alias_directives(ctx *Extern_alias_directivesContext) {
}

// ExitExtern_alias_directives is called when production extern_alias_directives is exited.
func (s *BaseCSharpParserListener) ExitExtern_alias_directives(ctx *Extern_alias_directivesContext) {}

// EnterExtern_alias_directive is called when production extern_alias_directive is entered.
func (s *BaseCSharpParserListener) EnterExtern_alias_directive(ctx *Extern_alias_directiveContext) {}

// ExitExtern_alias_directive is called when production extern_alias_directive is exited.
func (s *BaseCSharpParserListener) ExitExtern_alias_directive(ctx *Extern_alias_directiveContext) {}

// EnterUsing_directives is called when production using_directives is entered.
func (s *BaseCSharpParserListener) EnterUsing_directives(ctx *Using_directivesContext) {}

// ExitUsing_directives is called when production using_directives is exited.
func (s *BaseCSharpParserListener) ExitUsing_directives(ctx *Using_directivesContext) {}

// EnterUsingAliasDirective is called when production usingAliasDirective is entered.
func (s *BaseCSharpParserListener) EnterUsingAliasDirective(ctx *UsingAliasDirectiveContext) {}

// ExitUsingAliasDirective is called when production usingAliasDirective is exited.
func (s *BaseCSharpParserListener) ExitUsingAliasDirective(ctx *UsingAliasDirectiveContext) {}

// EnterUsingNamespaceDirective is called when production usingNamespaceDirective is entered.
func (s *BaseCSharpParserListener) EnterUsingNamespaceDirective(ctx *UsingNamespaceDirectiveContext) {
}

// ExitUsingNamespaceDirective is called when production usingNamespaceDirective is exited.
func (s *BaseCSharpParserListener) ExitUsingNamespaceDirective(ctx *UsingNamespaceDirectiveContext) {}

// EnterUsingStaticDirective is called when production usingStaticDirective is entered.
func (s *BaseCSharpParserListener) EnterUsingStaticDirective(ctx *UsingStaticDirectiveContext) {}

// ExitUsingStaticDirective is called when production usingStaticDirective is exited.
func (s *BaseCSharpParserListener) ExitUsingStaticDirective(ctx *UsingStaticDirectiveContext) {}

// EnterNamespace_member_declarations is called when production namespace_member_declarations is entered.
func (s *BaseCSharpParserListener) EnterNamespace_member_declarations(ctx *Namespace_member_declarationsContext) {
}

// ExitNamespace_member_declarations is called when production namespace_member_declarations is exited.
func (s *BaseCSharpParserListener) ExitNamespace_member_declarations(ctx *Namespace_member_declarationsContext) {
}

// EnterNamespace_member_declaration is called when production namespace_member_declaration is entered.
func (s *BaseCSharpParserListener) EnterNamespace_member_declaration(ctx *Namespace_member_declarationContext) {
}

// ExitNamespace_member_declaration is called when production namespace_member_declaration is exited.
func (s *BaseCSharpParserListener) ExitNamespace_member_declaration(ctx *Namespace_member_declarationContext) {
}

// EnterType_declaration is called when production type_declaration is entered.
func (s *BaseCSharpParserListener) EnterType_declaration(ctx *Type_declarationContext) {}

// ExitType_declaration is called when production type_declaration is exited.
func (s *BaseCSharpParserListener) ExitType_declaration(ctx *Type_declarationContext) {}

// EnterQualified_alias_member is called when production qualified_alias_member is entered.
func (s *BaseCSharpParserListener) EnterQualified_alias_member(ctx *Qualified_alias_memberContext) {}

// ExitQualified_alias_member is called when production qualified_alias_member is exited.
func (s *BaseCSharpParserListener) ExitQualified_alias_member(ctx *Qualified_alias_memberContext) {}

// EnterType_parameter_list is called when production type_parameter_list is entered.
func (s *BaseCSharpParserListener) EnterType_parameter_list(ctx *Type_parameter_listContext) {}

// ExitType_parameter_list is called when production type_parameter_list is exited.
func (s *BaseCSharpParserListener) ExitType_parameter_list(ctx *Type_parameter_listContext) {}

// EnterType_parameter is called when production type_parameter is entered.
func (s *BaseCSharpParserListener) EnterType_parameter(ctx *Type_parameterContext) {}

// ExitType_parameter is called when production type_parameter is exited.
func (s *BaseCSharpParserListener) ExitType_parameter(ctx *Type_parameterContext) {}

// EnterClass_base is called when production class_base is entered.
func (s *BaseCSharpParserListener) EnterClass_base(ctx *Class_baseContext) {}

// ExitClass_base is called when production class_base is exited.
func (s *BaseCSharpParserListener) ExitClass_base(ctx *Class_baseContext) {}

// EnterInterface_type_list is called when production interface_type_list is entered.
func (s *BaseCSharpParserListener) EnterInterface_type_list(ctx *Interface_type_listContext) {}

// ExitInterface_type_list is called when production interface_type_list is exited.
func (s *BaseCSharpParserListener) ExitInterface_type_list(ctx *Interface_type_listContext) {}

// EnterType_parameter_constraints_clauses is called when production type_parameter_constraints_clauses is entered.
func (s *BaseCSharpParserListener) EnterType_parameter_constraints_clauses(ctx *Type_parameter_constraints_clausesContext) {
}

// ExitType_parameter_constraints_clauses is called when production type_parameter_constraints_clauses is exited.
func (s *BaseCSharpParserListener) ExitType_parameter_constraints_clauses(ctx *Type_parameter_constraints_clausesContext) {
}

// EnterType_parameter_constraints_clause is called when production type_parameter_constraints_clause is entered.
func (s *BaseCSharpParserListener) EnterType_parameter_constraints_clause(ctx *Type_parameter_constraints_clauseContext) {
}

// ExitType_parameter_constraints_clause is called when production type_parameter_constraints_clause is exited.
func (s *BaseCSharpParserListener) ExitType_parameter_constraints_clause(ctx *Type_parameter_constraints_clauseContext) {
}

// EnterType_parameter_constraints is called when production type_parameter_constraints is entered.
func (s *BaseCSharpParserListener) EnterType_parameter_constraints(ctx *Type_parameter_constraintsContext) {
}

// ExitType_parameter_constraints is called when production type_parameter_constraints is exited.
func (s *BaseCSharpParserListener) ExitType_parameter_constraints(ctx *Type_parameter_constraintsContext) {
}

// EnterPrimary_constraint is called when production primary_constraint is entered.
func (s *BaseCSharpParserListener) EnterPrimary_constraint(ctx *Primary_constraintContext) {}

// ExitPrimary_constraint is called when production primary_constraint is exited.
func (s *BaseCSharpParserListener) ExitPrimary_constraint(ctx *Primary_constraintContext) {}

// EnterSecondary_constraints is called when production secondary_constraints is entered.
func (s *BaseCSharpParserListener) EnterSecondary_constraints(ctx *Secondary_constraintsContext) {}

// ExitSecondary_constraints is called when production secondary_constraints is exited.
func (s *BaseCSharpParserListener) ExitSecondary_constraints(ctx *Secondary_constraintsContext) {}

// EnterConstructor_constraint is called when production constructor_constraint is entered.
func (s *BaseCSharpParserListener) EnterConstructor_constraint(ctx *Constructor_constraintContext) {}

// ExitConstructor_constraint is called when production constructor_constraint is exited.
func (s *BaseCSharpParserListener) ExitConstructor_constraint(ctx *Constructor_constraintContext) {}

// EnterClass_body is called when production class_body is entered.
func (s *BaseCSharpParserListener) EnterClass_body(ctx *Class_bodyContext) {}

// ExitClass_body is called when production class_body is exited.
func (s *BaseCSharpParserListener) ExitClass_body(ctx *Class_bodyContext) {}

// EnterClass_member_declarations is called when production class_member_declarations is entered.
func (s *BaseCSharpParserListener) EnterClass_member_declarations(ctx *Class_member_declarationsContext) {
}

// ExitClass_member_declarations is called when production class_member_declarations is exited.
func (s *BaseCSharpParserListener) ExitClass_member_declarations(ctx *Class_member_declarationsContext) {
}

// EnterClass_member_declaration is called when production class_member_declaration is entered.
func (s *BaseCSharpParserListener) EnterClass_member_declaration(ctx *Class_member_declarationContext) {
}

// ExitClass_member_declaration is called when production class_member_declaration is exited.
func (s *BaseCSharpParserListener) ExitClass_member_declaration(ctx *Class_member_declarationContext) {
}

// EnterAll_member_modifiers is called when production all_member_modifiers is entered.
func (s *BaseCSharpParserListener) EnterAll_member_modifiers(ctx *All_member_modifiersContext) {}

// ExitAll_member_modifiers is called when production all_member_modifiers is exited.
func (s *BaseCSharpParserListener) ExitAll_member_modifiers(ctx *All_member_modifiersContext) {}

// EnterAll_member_modifier is called when production all_member_modifier is entered.
func (s *BaseCSharpParserListener) EnterAll_member_modifier(ctx *All_member_modifierContext) {}

// ExitAll_member_modifier is called when production all_member_modifier is exited.
func (s *BaseCSharpParserListener) ExitAll_member_modifier(ctx *All_member_modifierContext) {}

// EnterCommon_member_declaration is called when production common_member_declaration is entered.
func (s *BaseCSharpParserListener) EnterCommon_member_declaration(ctx *Common_member_declarationContext) {
}

// ExitCommon_member_declaration is called when production common_member_declaration is exited.
func (s *BaseCSharpParserListener) ExitCommon_member_declaration(ctx *Common_member_declarationContext) {
}

// EnterTyped_member_declaration is called when production typed_member_declaration is entered.
func (s *BaseCSharpParserListener) EnterTyped_member_declaration(ctx *Typed_member_declarationContext) {
}

// ExitTyped_member_declaration is called when production typed_member_declaration is exited.
func (s *BaseCSharpParserListener) ExitTyped_member_declaration(ctx *Typed_member_declarationContext) {
}

// EnterConstant_declarators is called when production constant_declarators is entered.
func (s *BaseCSharpParserListener) EnterConstant_declarators(ctx *Constant_declaratorsContext) {}

// ExitConstant_declarators is called when production constant_declarators is exited.
func (s *BaseCSharpParserListener) ExitConstant_declarators(ctx *Constant_declaratorsContext) {}

// EnterConstant_declarator is called when production constant_declarator is entered.
func (s *BaseCSharpParserListener) EnterConstant_declarator(ctx *Constant_declaratorContext) {}

// ExitConstant_declarator is called when production constant_declarator is exited.
func (s *BaseCSharpParserListener) ExitConstant_declarator(ctx *Constant_declaratorContext) {}

// EnterVariable_declarators is called when production variable_declarators is entered.
func (s *BaseCSharpParserListener) EnterVariable_declarators(ctx *Variable_declaratorsContext) {}

// ExitVariable_declarators is called when production variable_declarators is exited.
func (s *BaseCSharpParserListener) ExitVariable_declarators(ctx *Variable_declaratorsContext) {}

// EnterVariable_declarator is called when production variable_declarator is entered.
func (s *BaseCSharpParserListener) EnterVariable_declarator(ctx *Variable_declaratorContext) {}

// ExitVariable_declarator is called when production variable_declarator is exited.
func (s *BaseCSharpParserListener) ExitVariable_declarator(ctx *Variable_declaratorContext) {}

// EnterVariable_initializer is called when production variable_initializer is entered.
func (s *BaseCSharpParserListener) EnterVariable_initializer(ctx *Variable_initializerContext) {}

// ExitVariable_initializer is called when production variable_initializer is exited.
func (s *BaseCSharpParserListener) ExitVariable_initializer(ctx *Variable_initializerContext) {}

// EnterReturn_type is called when production return_type is entered.
func (s *BaseCSharpParserListener) EnterReturn_type(ctx *Return_typeContext) {}

// ExitReturn_type is called when production return_type is exited.
func (s *BaseCSharpParserListener) ExitReturn_type(ctx *Return_typeContext) {}

// EnterMember_name is called when production member_name is entered.
func (s *BaseCSharpParserListener) EnterMember_name(ctx *Member_nameContext) {}

// ExitMember_name is called when production member_name is exited.
func (s *BaseCSharpParserListener) ExitMember_name(ctx *Member_nameContext) {}

// EnterMethod_body is called when production method_body is entered.
func (s *BaseCSharpParserListener) EnterMethod_body(ctx *Method_bodyContext) {}

// ExitMethod_body is called when production method_body is exited.
func (s *BaseCSharpParserListener) ExitMethod_body(ctx *Method_bodyContext) {}

// EnterFormal_parameter_list is called when production formal_parameter_list is entered.
func (s *BaseCSharpParserListener) EnterFormal_parameter_list(ctx *Formal_parameter_listContext) {}

// ExitFormal_parameter_list is called when production formal_parameter_list is exited.
func (s *BaseCSharpParserListener) ExitFormal_parameter_list(ctx *Formal_parameter_listContext) {}

// EnterFixed_parameters is called when production fixed_parameters is entered.
func (s *BaseCSharpParserListener) EnterFixed_parameters(ctx *Fixed_parametersContext) {}

// ExitFixed_parameters is called when production fixed_parameters is exited.
func (s *BaseCSharpParserListener) ExitFixed_parameters(ctx *Fixed_parametersContext) {}

// EnterFixed_parameter is called when production fixed_parameter is entered.
func (s *BaseCSharpParserListener) EnterFixed_parameter(ctx *Fixed_parameterContext) {}

// ExitFixed_parameter is called when production fixed_parameter is exited.
func (s *BaseCSharpParserListener) ExitFixed_parameter(ctx *Fixed_parameterContext) {}

// EnterParameter_modifier is called when production parameter_modifier is entered.
func (s *BaseCSharpParserListener) EnterParameter_modifier(ctx *Parameter_modifierContext) {}

// ExitParameter_modifier is called when production parameter_modifier is exited.
func (s *BaseCSharpParserListener) ExitParameter_modifier(ctx *Parameter_modifierContext) {}

// EnterParameter_array is called when production parameter_array is entered.
func (s *BaseCSharpParserListener) EnterParameter_array(ctx *Parameter_arrayContext) {}

// ExitParameter_array is called when production parameter_array is exited.
func (s *BaseCSharpParserListener) ExitParameter_array(ctx *Parameter_arrayContext) {}

// EnterAccessor_declarations is called when production accessor_declarations is entered.
func (s *BaseCSharpParserListener) EnterAccessor_declarations(ctx *Accessor_declarationsContext) {}

// ExitAccessor_declarations is called when production accessor_declarations is exited.
func (s *BaseCSharpParserListener) ExitAccessor_declarations(ctx *Accessor_declarationsContext) {}

// EnterGet_accessor_declaration is called when production get_accessor_declaration is entered.
func (s *BaseCSharpParserListener) EnterGet_accessor_declaration(ctx *Get_accessor_declarationContext) {
}

// ExitGet_accessor_declaration is called when production get_accessor_declaration is exited.
func (s *BaseCSharpParserListener) ExitGet_accessor_declaration(ctx *Get_accessor_declarationContext) {
}

// EnterSet_accessor_declaration is called when production set_accessor_declaration is entered.
func (s *BaseCSharpParserListener) EnterSet_accessor_declaration(ctx *Set_accessor_declarationContext) {
}

// ExitSet_accessor_declaration is called when production set_accessor_declaration is exited.
func (s *BaseCSharpParserListener) ExitSet_accessor_declaration(ctx *Set_accessor_declarationContext) {
}

// EnterAccessor_modifier is called when production accessor_modifier is entered.
func (s *BaseCSharpParserListener) EnterAccessor_modifier(ctx *Accessor_modifierContext) {}

// ExitAccessor_modifier is called when production accessor_modifier is exited.
func (s *BaseCSharpParserListener) ExitAccessor_modifier(ctx *Accessor_modifierContext) {}

// EnterAccessor_body is called when production accessor_body is entered.
func (s *BaseCSharpParserListener) EnterAccessor_body(ctx *Accessor_bodyContext) {}

// ExitAccessor_body is called when production accessor_body is exited.
func (s *BaseCSharpParserListener) ExitAccessor_body(ctx *Accessor_bodyContext) {}

// EnterEvent_accessor_declarations is called when production event_accessor_declarations is entered.
func (s *BaseCSharpParserListener) EnterEvent_accessor_declarations(ctx *Event_accessor_declarationsContext) {
}

// ExitEvent_accessor_declarations is called when production event_accessor_declarations is exited.
func (s *BaseCSharpParserListener) ExitEvent_accessor_declarations(ctx *Event_accessor_declarationsContext) {
}

// EnterAdd_accessor_declaration is called when production add_accessor_declaration is entered.
func (s *BaseCSharpParserListener) EnterAdd_accessor_declaration(ctx *Add_accessor_declarationContext) {
}

// ExitAdd_accessor_declaration is called when production add_accessor_declaration is exited.
func (s *BaseCSharpParserListener) ExitAdd_accessor_declaration(ctx *Add_accessor_declarationContext) {
}

// EnterRemove_accessor_declaration is called when production remove_accessor_declaration is entered.
func (s *BaseCSharpParserListener) EnterRemove_accessor_declaration(ctx *Remove_accessor_declarationContext) {
}

// ExitRemove_accessor_declaration is called when production remove_accessor_declaration is exited.
func (s *BaseCSharpParserListener) ExitRemove_accessor_declaration(ctx *Remove_accessor_declarationContext) {
}

// EnterOverloadable_operator is called when production overloadable_operator is entered.
func (s *BaseCSharpParserListener) EnterOverloadable_operator(ctx *Overloadable_operatorContext) {}

// ExitOverloadable_operator is called when production overloadable_operator is exited.
func (s *BaseCSharpParserListener) ExitOverloadable_operator(ctx *Overloadable_operatorContext) {}

// EnterConversion_operator_declarator is called when production conversion_operator_declarator is entered.
func (s *BaseCSharpParserListener) EnterConversion_operator_declarator(ctx *Conversion_operator_declaratorContext) {
}

// ExitConversion_operator_declarator is called when production conversion_operator_declarator is exited.
func (s *BaseCSharpParserListener) ExitConversion_operator_declarator(ctx *Conversion_operator_declaratorContext) {
}

// EnterConstructor_initializer is called when production constructor_initializer is entered.
func (s *BaseCSharpParserListener) EnterConstructor_initializer(ctx *Constructor_initializerContext) {
}

// ExitConstructor_initializer is called when production constructor_initializer is exited.
func (s *BaseCSharpParserListener) ExitConstructor_initializer(ctx *Constructor_initializerContext) {}

// EnterBody is called when production body is entered.
func (s *BaseCSharpParserListener) EnterBody(ctx *BodyContext) {}

// ExitBody is called when production body is exited.
func (s *BaseCSharpParserListener) ExitBody(ctx *BodyContext) {}

// EnterStruct_interfaces is called when production struct_interfaces is entered.
func (s *BaseCSharpParserListener) EnterStruct_interfaces(ctx *Struct_interfacesContext) {}

// ExitStruct_interfaces is called when production struct_interfaces is exited.
func (s *BaseCSharpParserListener) ExitStruct_interfaces(ctx *Struct_interfacesContext) {}

// EnterStruct_body is called when production struct_body is entered.
func (s *BaseCSharpParserListener) EnterStruct_body(ctx *Struct_bodyContext) {}

// ExitStruct_body is called when production struct_body is exited.
func (s *BaseCSharpParserListener) ExitStruct_body(ctx *Struct_bodyContext) {}

// EnterStruct_member_declaration is called when production struct_member_declaration is entered.
func (s *BaseCSharpParserListener) EnterStruct_member_declaration(ctx *Struct_member_declarationContext) {
}

// ExitStruct_member_declaration is called when production struct_member_declaration is exited.
func (s *BaseCSharpParserListener) ExitStruct_member_declaration(ctx *Struct_member_declarationContext) {
}

// EnterArray_type is called when production array_type is entered.
func (s *BaseCSharpParserListener) EnterArray_type(ctx *Array_typeContext) {}

// ExitArray_type is called when production array_type is exited.
func (s *BaseCSharpParserListener) ExitArray_type(ctx *Array_typeContext) {}

// EnterRank_specifier is called when production rank_specifier is entered.
func (s *BaseCSharpParserListener) EnterRank_specifier(ctx *Rank_specifierContext) {}

// ExitRank_specifier is called when production rank_specifier is exited.
func (s *BaseCSharpParserListener) ExitRank_specifier(ctx *Rank_specifierContext) {}

// EnterArray_initializer is called when production array_initializer is entered.
func (s *BaseCSharpParserListener) EnterArray_initializer(ctx *Array_initializerContext) {}

// ExitArray_initializer is called when production array_initializer is exited.
func (s *BaseCSharpParserListener) ExitArray_initializer(ctx *Array_initializerContext) {}

// EnterVariant_type_parameter_list is called when production variant_type_parameter_list is entered.
func (s *BaseCSharpParserListener) EnterVariant_type_parameter_list(ctx *Variant_type_parameter_listContext) {
}

// ExitVariant_type_parameter_list is called when production variant_type_parameter_list is exited.
func (s *BaseCSharpParserListener) ExitVariant_type_parameter_list(ctx *Variant_type_parameter_listContext) {
}

// EnterVariant_type_parameter is called when production variant_type_parameter is entered.
func (s *BaseCSharpParserListener) EnterVariant_type_parameter(ctx *Variant_type_parameterContext) {}

// ExitVariant_type_parameter is called when production variant_type_parameter is exited.
func (s *BaseCSharpParserListener) ExitVariant_type_parameter(ctx *Variant_type_parameterContext) {}

// EnterVariance_annotation is called when production variance_annotation is entered.
func (s *BaseCSharpParserListener) EnterVariance_annotation(ctx *Variance_annotationContext) {}

// ExitVariance_annotation is called when production variance_annotation is exited.
func (s *BaseCSharpParserListener) ExitVariance_annotation(ctx *Variance_annotationContext) {}

// EnterInterface_base is called when production interface_base is entered.
func (s *BaseCSharpParserListener) EnterInterface_base(ctx *Interface_baseContext) {}

// ExitInterface_base is called when production interface_base is exited.
func (s *BaseCSharpParserListener) ExitInterface_base(ctx *Interface_baseContext) {}

// EnterInterface_body is called when production interface_body is entered.
func (s *BaseCSharpParserListener) EnterInterface_body(ctx *Interface_bodyContext) {}

// ExitInterface_body is called when production interface_body is exited.
func (s *BaseCSharpParserListener) ExitInterface_body(ctx *Interface_bodyContext) {}

// EnterInterface_member_declaration is called when production interface_member_declaration is entered.
func (s *BaseCSharpParserListener) EnterInterface_member_declaration(ctx *Interface_member_declarationContext) {
}

// ExitInterface_member_declaration is called when production interface_member_declaration is exited.
func (s *BaseCSharpParserListener) ExitInterface_member_declaration(ctx *Interface_member_declarationContext) {
}

// EnterInterface_accessors is called when production interface_accessors is entered.
func (s *BaseCSharpParserListener) EnterInterface_accessors(ctx *Interface_accessorsContext) {}

// ExitInterface_accessors is called when production interface_accessors is exited.
func (s *BaseCSharpParserListener) ExitInterface_accessors(ctx *Interface_accessorsContext) {}

// EnterEnum_base is called when production enum_base is entered.
func (s *BaseCSharpParserListener) EnterEnum_base(ctx *Enum_baseContext) {}

// ExitEnum_base is called when production enum_base is exited.
func (s *BaseCSharpParserListener) ExitEnum_base(ctx *Enum_baseContext) {}

// EnterEnum_body is called when production enum_body is entered.
func (s *BaseCSharpParserListener) EnterEnum_body(ctx *Enum_bodyContext) {}

// ExitEnum_body is called when production enum_body is exited.
func (s *BaseCSharpParserListener) ExitEnum_body(ctx *Enum_bodyContext) {}

// EnterEnum_member_declaration is called when production enum_member_declaration is entered.
func (s *BaseCSharpParserListener) EnterEnum_member_declaration(ctx *Enum_member_declarationContext) {
}

// ExitEnum_member_declaration is called when production enum_member_declaration is exited.
func (s *BaseCSharpParserListener) ExitEnum_member_declaration(ctx *Enum_member_declarationContext) {}

// EnterGlobal_attribute_section is called when production global_attribute_section is entered.
func (s *BaseCSharpParserListener) EnterGlobal_attribute_section(ctx *Global_attribute_sectionContext) {
}

// ExitGlobal_attribute_section is called when production global_attribute_section is exited.
func (s *BaseCSharpParserListener) ExitGlobal_attribute_section(ctx *Global_attribute_sectionContext) {
}

// EnterGlobal_attribute_target is called when production global_attribute_target is entered.
func (s *BaseCSharpParserListener) EnterGlobal_attribute_target(ctx *Global_attribute_targetContext) {
}

// ExitGlobal_attribute_target is called when production global_attribute_target is exited.
func (s *BaseCSharpParserListener) ExitGlobal_attribute_target(ctx *Global_attribute_targetContext) {}

// EnterAttributes is called when production attributes is entered.
func (s *BaseCSharpParserListener) EnterAttributes(ctx *AttributesContext) {}

// ExitAttributes is called when production attributes is exited.
func (s *BaseCSharpParserListener) ExitAttributes(ctx *AttributesContext) {}

// EnterAttribute_section is called when production attribute_section is entered.
func (s *BaseCSharpParserListener) EnterAttribute_section(ctx *Attribute_sectionContext) {}

// ExitAttribute_section is called when production attribute_section is exited.
func (s *BaseCSharpParserListener) ExitAttribute_section(ctx *Attribute_sectionContext) {}

// EnterAttribute_target is called when production attribute_target is entered.
func (s *BaseCSharpParserListener) EnterAttribute_target(ctx *Attribute_targetContext) {}

// ExitAttribute_target is called when production attribute_target is exited.
func (s *BaseCSharpParserListener) ExitAttribute_target(ctx *Attribute_targetContext) {}

// EnterAttribute_list is called when production attribute_list is entered.
func (s *BaseCSharpParserListener) EnterAttribute_list(ctx *Attribute_listContext) {}

// ExitAttribute_list is called when production attribute_list is exited.
func (s *BaseCSharpParserListener) ExitAttribute_list(ctx *Attribute_listContext) {}

// EnterAttribute is called when production attribute is entered.
func (s *BaseCSharpParserListener) EnterAttribute(ctx *AttributeContext) {}

// ExitAttribute is called when production attribute is exited.
func (s *BaseCSharpParserListener) ExitAttribute(ctx *AttributeContext) {}

// EnterAttribute_argument is called when production attribute_argument is entered.
func (s *BaseCSharpParserListener) EnterAttribute_argument(ctx *Attribute_argumentContext) {}

// ExitAttribute_argument is called when production attribute_argument is exited.
func (s *BaseCSharpParserListener) ExitAttribute_argument(ctx *Attribute_argumentContext) {}

// EnterPointer_type is called when production pointer_type is entered.
func (s *BaseCSharpParserListener) EnterPointer_type(ctx *Pointer_typeContext) {}

// ExitPointer_type is called when production pointer_type is exited.
func (s *BaseCSharpParserListener) ExitPointer_type(ctx *Pointer_typeContext) {}

// EnterFixed_pointer_declarators is called when production fixed_pointer_declarators is entered.
func (s *BaseCSharpParserListener) EnterFixed_pointer_declarators(ctx *Fixed_pointer_declaratorsContext) {
}

// ExitFixed_pointer_declarators is called when production fixed_pointer_declarators is exited.
func (s *BaseCSharpParserListener) ExitFixed_pointer_declarators(ctx *Fixed_pointer_declaratorsContext) {
}

// EnterFixed_pointer_declarator is called when production fixed_pointer_declarator is entered.
func (s *BaseCSharpParserListener) EnterFixed_pointer_declarator(ctx *Fixed_pointer_declaratorContext) {
}

// ExitFixed_pointer_declarator is called when production fixed_pointer_declarator is exited.
func (s *BaseCSharpParserListener) ExitFixed_pointer_declarator(ctx *Fixed_pointer_declaratorContext) {
}

// EnterFixed_pointer_initializer is called when production fixed_pointer_initializer is entered.
func (s *BaseCSharpParserListener) EnterFixed_pointer_initializer(ctx *Fixed_pointer_initializerContext) {
}

// ExitFixed_pointer_initializer is called when production fixed_pointer_initializer is exited.
func (s *BaseCSharpParserListener) ExitFixed_pointer_initializer(ctx *Fixed_pointer_initializerContext) {
}

// EnterFixed_size_buffer_declarator is called when production fixed_size_buffer_declarator is entered.
func (s *BaseCSharpParserListener) EnterFixed_size_buffer_declarator(ctx *Fixed_size_buffer_declaratorContext) {
}

// ExitFixed_size_buffer_declarator is called when production fixed_size_buffer_declarator is exited.
func (s *BaseCSharpParserListener) ExitFixed_size_buffer_declarator(ctx *Fixed_size_buffer_declaratorContext) {
}

// EnterStackalloc_initializer is called when production stackalloc_initializer is entered.
func (s *BaseCSharpParserListener) EnterStackalloc_initializer(ctx *Stackalloc_initializerContext) {}

// ExitStackalloc_initializer is called when production stackalloc_initializer is exited.
func (s *BaseCSharpParserListener) ExitStackalloc_initializer(ctx *Stackalloc_initializerContext) {}

// EnterRight_arrow is called when production right_arrow is entered.
func (s *BaseCSharpParserListener) EnterRight_arrow(ctx *Right_arrowContext) {}

// ExitRight_arrow is called when production right_arrow is exited.
func (s *BaseCSharpParserListener) ExitRight_arrow(ctx *Right_arrowContext) {}

// EnterRight_shift is called when production right_shift is entered.
func (s *BaseCSharpParserListener) EnterRight_shift(ctx *Right_shiftContext) {}

// ExitRight_shift is called when production right_shift is exited.
func (s *BaseCSharpParserListener) ExitRight_shift(ctx *Right_shiftContext) {}

// EnterRight_shift_assignment is called when production right_shift_assignment is entered.
func (s *BaseCSharpParserListener) EnterRight_shift_assignment(ctx *Right_shift_assignmentContext) {}

// ExitRight_shift_assignment is called when production right_shift_assignment is exited.
func (s *BaseCSharpParserListener) ExitRight_shift_assignment(ctx *Right_shift_assignmentContext) {}

// EnterLiteral is called when production literal is entered.
func (s *BaseCSharpParserListener) EnterLiteral(ctx *LiteralContext) {}

// ExitLiteral is called when production literal is exited.
func (s *BaseCSharpParserListener) ExitLiteral(ctx *LiteralContext) {}

// EnterBoolean_literal is called when production boolean_literal is entered.
func (s *BaseCSharpParserListener) EnterBoolean_literal(ctx *Boolean_literalContext) {}

// ExitBoolean_literal is called when production boolean_literal is exited.
func (s *BaseCSharpParserListener) ExitBoolean_literal(ctx *Boolean_literalContext) {}

// EnterString_literal is called when production string_literal is entered.
func (s *BaseCSharpParserListener) EnterString_literal(ctx *String_literalContext) {}

// ExitString_literal is called when production string_literal is exited.
func (s *BaseCSharpParserListener) ExitString_literal(ctx *String_literalContext) {}

// EnterInterpolated_regular_string is called when production interpolated_regular_string is entered.
func (s *BaseCSharpParserListener) EnterInterpolated_regular_string(ctx *Interpolated_regular_stringContext) {
}

// ExitInterpolated_regular_string is called when production interpolated_regular_string is exited.
func (s *BaseCSharpParserListener) ExitInterpolated_regular_string(ctx *Interpolated_regular_stringContext) {
}

// EnterInterpolated_verbatium_string is called when production interpolated_verbatium_string is entered.
func (s *BaseCSharpParserListener) EnterInterpolated_verbatium_string(ctx *Interpolated_verbatium_stringContext) {
}

// ExitInterpolated_verbatium_string is called when production interpolated_verbatium_string is exited.
func (s *BaseCSharpParserListener) ExitInterpolated_verbatium_string(ctx *Interpolated_verbatium_stringContext) {
}

// EnterInterpolated_regular_string_part is called when production interpolated_regular_string_part is entered.
func (s *BaseCSharpParserListener) EnterInterpolated_regular_string_part(ctx *Interpolated_regular_string_partContext) {
}

// ExitInterpolated_regular_string_part is called when production interpolated_regular_string_part is exited.
func (s *BaseCSharpParserListener) ExitInterpolated_regular_string_part(ctx *Interpolated_regular_string_partContext) {
}

// EnterInterpolated_verbatium_string_part is called when production interpolated_verbatium_string_part is entered.
func (s *BaseCSharpParserListener) EnterInterpolated_verbatium_string_part(ctx *Interpolated_verbatium_string_partContext) {
}

// ExitInterpolated_verbatium_string_part is called when production interpolated_verbatium_string_part is exited.
func (s *BaseCSharpParserListener) ExitInterpolated_verbatium_string_part(ctx *Interpolated_verbatium_string_partContext) {
}

// EnterInterpolated_string_expression is called when production interpolated_string_expression is entered.
func (s *BaseCSharpParserListener) EnterInterpolated_string_expression(ctx *Interpolated_string_expressionContext) {
}

// ExitInterpolated_string_expression is called when production interpolated_string_expression is exited.
func (s *BaseCSharpParserListener) ExitInterpolated_string_expression(ctx *Interpolated_string_expressionContext) {
}

// EnterKeyword is called when production keyword is entered.
func (s *BaseCSharpParserListener) EnterKeyword(ctx *KeywordContext) {}

// ExitKeyword is called when production keyword is exited.
func (s *BaseCSharpParserListener) ExitKeyword(ctx *KeywordContext) {}

// EnterClass_definition is called when production class_definition is entered.
func (s *BaseCSharpParserListener) EnterClass_definition(ctx *Class_definitionContext) {}

// ExitClass_definition is called when production class_definition is exited.
func (s *BaseCSharpParserListener) ExitClass_definition(ctx *Class_definitionContext) {}

// EnterStruct_definition is called when production struct_definition is entered.
func (s *BaseCSharpParserListener) EnterStruct_definition(ctx *Struct_definitionContext) {}

// ExitStruct_definition is called when production struct_definition is exited.
func (s *BaseCSharpParserListener) ExitStruct_definition(ctx *Struct_definitionContext) {}

// EnterInterface_definition is called when production interface_definition is entered.
func (s *BaseCSharpParserListener) EnterInterface_definition(ctx *Interface_definitionContext) {}

// ExitInterface_definition is called when production interface_definition is exited.
func (s *BaseCSharpParserListener) ExitInterface_definition(ctx *Interface_definitionContext) {}

// EnterEnum_definition is called when production enum_definition is entered.
func (s *BaseCSharpParserListener) EnterEnum_definition(ctx *Enum_definitionContext) {}

// ExitEnum_definition is called when production enum_definition is exited.
func (s *BaseCSharpParserListener) ExitEnum_definition(ctx *Enum_definitionContext) {}

// EnterDelegate_definition is called when production delegate_definition is entered.
func (s *BaseCSharpParserListener) EnterDelegate_definition(ctx *Delegate_definitionContext) {}

// ExitDelegate_definition is called when production delegate_definition is exited.
func (s *BaseCSharpParserListener) ExitDelegate_definition(ctx *Delegate_definitionContext) {}

// EnterEvent_declaration is called when production event_declaration is entered.
func (s *BaseCSharpParserListener) EnterEvent_declaration(ctx *Event_declarationContext) {}

// ExitEvent_declaration is called when production event_declaration is exited.
func (s *BaseCSharpParserListener) ExitEvent_declaration(ctx *Event_declarationContext) {}

// EnterField_declaration is called when production field_declaration is entered.
func (s *BaseCSharpParserListener) EnterField_declaration(ctx *Field_declarationContext) {}

// ExitField_declaration is called when production field_declaration is exited.
func (s *BaseCSharpParserListener) ExitField_declaration(ctx *Field_declarationContext) {}

// EnterProperty_declaration is called when production property_declaration is entered.
func (s *BaseCSharpParserListener) EnterProperty_declaration(ctx *Property_declarationContext) {}

// ExitProperty_declaration is called when production property_declaration is exited.
func (s *BaseCSharpParserListener) ExitProperty_declaration(ctx *Property_declarationContext) {}

// EnterConstant_declaration is called when production constant_declaration is entered.
func (s *BaseCSharpParserListener) EnterConstant_declaration(ctx *Constant_declarationContext) {}

// ExitConstant_declaration is called when production constant_declaration is exited.
func (s *BaseCSharpParserListener) ExitConstant_declaration(ctx *Constant_declarationContext) {}

// EnterIndexer_declaration is called when production indexer_declaration is entered.
func (s *BaseCSharpParserListener) EnterIndexer_declaration(ctx *Indexer_declarationContext) {}

// ExitIndexer_declaration is called when production indexer_declaration is exited.
func (s *BaseCSharpParserListener) ExitIndexer_declaration(ctx *Indexer_declarationContext) {}

// EnterDestructor_definition is called when production destructor_definition is entered.
func (s *BaseCSharpParserListener) EnterDestructor_definition(ctx *Destructor_definitionContext) {}

// ExitDestructor_definition is called when production destructor_definition is exited.
func (s *BaseCSharpParserListener) ExitDestructor_definition(ctx *Destructor_definitionContext) {}

// EnterConstructor_declaration is called when production constructor_declaration is entered.
func (s *BaseCSharpParserListener) EnterConstructor_declaration(ctx *Constructor_declarationContext) {
}

// ExitConstructor_declaration is called when production constructor_declaration is exited.
func (s *BaseCSharpParserListener) ExitConstructor_declaration(ctx *Constructor_declarationContext) {}

// EnterMethod_declaration is called when production method_declaration is entered.
func (s *BaseCSharpParserListener) EnterMethod_declaration(ctx *Method_declarationContext) {}

// ExitMethod_declaration is called when production method_declaration is exited.
func (s *BaseCSharpParserListener) ExitMethod_declaration(ctx *Method_declarationContext) {}

// EnterMethod_member_name is called when production method_member_name is entered.
func (s *BaseCSharpParserListener) EnterMethod_member_name(ctx *Method_member_nameContext) {}

// ExitMethod_member_name is called when production method_member_name is exited.
func (s *BaseCSharpParserListener) ExitMethod_member_name(ctx *Method_member_nameContext) {}

// EnterOperator_declaration is called when production operator_declaration is entered.
func (s *BaseCSharpParserListener) EnterOperator_declaration(ctx *Operator_declarationContext) {}

// ExitOperator_declaration is called when production operator_declaration is exited.
func (s *BaseCSharpParserListener) ExitOperator_declaration(ctx *Operator_declarationContext) {}

// EnterArg_declaration is called when production arg_declaration is entered.
func (s *BaseCSharpParserListener) EnterArg_declaration(ctx *Arg_declarationContext) {}

// ExitArg_declaration is called when production arg_declaration is exited.
func (s *BaseCSharpParserListener) ExitArg_declaration(ctx *Arg_declarationContext) {}

// EnterMethod_invocation is called when production method_invocation is entered.
func (s *BaseCSharpParserListener) EnterMethod_invocation(ctx *Method_invocationContext) {}

// ExitMethod_invocation is called when production method_invocation is exited.
func (s *BaseCSharpParserListener) ExitMethod_invocation(ctx *Method_invocationContext) {}

// EnterObject_creation_expression is called when production object_creation_expression is entered.
func (s *BaseCSharpParserListener) EnterObject_creation_expression(ctx *Object_creation_expressionContext) {
}

// ExitObject_creation_expression is called when production object_creation_expression is exited.
func (s *BaseCSharpParserListener) ExitObject_creation_expression(ctx *Object_creation_expressionContext) {
}

// EnterIdentifier is called when production identifier is entered.
func (s *BaseCSharpParserListener) EnterIdentifier(ctx *IdentifierContext) {}

// ExitIdentifier is called when production identifier is exited.
func (s *BaseCSharpParserListener) ExitIdentifier(ctx *IdentifierContext) {}
