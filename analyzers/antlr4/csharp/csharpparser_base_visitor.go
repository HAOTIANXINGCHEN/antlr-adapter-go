// Code generated from CSharpParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpParser
import "github.com/antlr4-go/antlr/v4"

type BaseCSharpParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseCSharpParserVisitor) VisitCompilation_unit(ctx *Compilation_unitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNamespace_or_type_name(ctx *Namespace_or_type_nameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_(ctx *Type_Context) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitBase_type(ctx *Base_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitTuple_type(ctx *Tuple_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitTuple_element(ctx *Tuple_elementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSimple_type(ctx *Simple_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNumeric_type(ctx *Numeric_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIntegral_type(ctx *Integral_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFloating_point_type(ctx *Floating_point_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitClass_type(ctx *Class_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_argument_list(ctx *Type_argument_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitArgument_list(ctx *Argument_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitArgument(ctx *ArgumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExpression(ctx *ExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNon_assignment_expression(ctx *Non_assignment_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAssignment(ctx *AssignmentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAssignment_operator(ctx *Assignment_operatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConditional_expression(ctx *Conditional_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNull_coalescing_expression(ctx *Null_coalescing_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConditional_or_expression(ctx *Conditional_or_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConditional_and_expression(ctx *Conditional_and_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInclusive_or_expression(ctx *Inclusive_or_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExclusive_or_expression(ctx *Exclusive_or_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAnd_expression(ctx *And_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEquality_expression(ctx *Equality_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitRelational_expression(ctx *Relational_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitShift_expression(ctx *Shift_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAdditive_expression(ctx *Additive_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMultiplicative_expression(ctx *Multiplicative_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSwitch_expression(ctx *Switch_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSwitch_expression_arms(ctx *Switch_expression_armsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSwitch_expression_arm(ctx *Switch_expression_armContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitRange_expression(ctx *Range_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUnary_expression(ctx *Unary_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCast_expression(ctx *Cast_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitPrimary_expression(ctx *Primary_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLiteralExpression(ctx *LiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSimpleNameExpression(ctx *SimpleNameExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitParenthesisExpressions(ctx *ParenthesisExpressionsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMemberAccessExpression(ctx *MemberAccessExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLiteralAccessExpression(ctx *LiteralAccessExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitThisReferenceExpression(ctx *ThisReferenceExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitBaseAccessExpression(ctx *BaseAccessExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitObjectCreationExpression(ctx *ObjectCreationExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitTupleExpression(ctx *TupleExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitTypeofExpression(ctx *TypeofExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCheckedExpression(ctx *CheckedExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUncheckedExpression(ctx *UncheckedExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitDefaultValueExpression(ctx *DefaultValueExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAnonymousMethodExpression(ctx *AnonymousMethodExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSizeofExpression(ctx *SizeofExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNameofExpression(ctx *NameofExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitThrowable_expression(ctx *Throwable_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitThrow_expression(ctx *Throw_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMember_access(ctx *Member_accessContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitBracket_expression(ctx *Bracket_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIndexer_argument(ctx *Indexer_argumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitPredefined_type(ctx *Predefined_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExpression_list(ctx *Expression_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitObject_or_collection_initializer(ctx *Object_or_collection_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitObject_initializer(ctx *Object_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMember_initializer_list(ctx *Member_initializer_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMember_initializer(ctx *Member_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInitializer_value(ctx *Initializer_valueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCollection_initializer(ctx *Collection_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitElement_initializer(ctx *Element_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAnonymous_object_initializer(ctx *Anonymous_object_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMember_declarator_list(ctx *Member_declarator_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMember_declarator(ctx *Member_declaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUnbound_type_name(ctx *Unbound_type_nameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitGeneric_dimension_specifier(ctx *Generic_dimension_specifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIsType(ctx *IsTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIsTypePatternArms(ctx *IsTypePatternArmsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIsTypePatternArm(ctx *IsTypePatternArmContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLambda_expression(ctx *Lambda_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAnonymous_function_signature(ctx *Anonymous_function_signatureContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExplicit_anonymous_function_parameter_list(ctx *Explicit_anonymous_function_parameter_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExplicit_anonymous_function_parameter(ctx *Explicit_anonymous_function_parameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitImplicit_anonymous_function_parameter_list(ctx *Implicit_anonymous_function_parameter_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAnonymous_function_body(ctx *Anonymous_function_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitQuery_expression(ctx *Query_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFrom_clause(ctx *From_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitQuery_body(ctx *Query_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitQuery_body_clause(ctx *Query_body_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLet_clause(ctx *Let_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitWhere_clause(ctx *Where_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCombined_join_clause(ctx *Combined_join_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitOrderby_clause(ctx *Orderby_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitOrdering(ctx *OrderingContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSelect_or_group_clause(ctx *Select_or_group_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitQuery_continuation(ctx *Query_continuationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitStatement(ctx *StatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitDeclarationStatement(ctx *DeclarationStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_function_declaration(ctx *Local_function_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_function_header(ctx *Local_function_headerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_function_modifiers(ctx *Local_function_modifiersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_function_body(ctx *Local_function_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLabeled_Statement(ctx *Labeled_StatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEmbedded_statement(ctx *Embedded_statementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitTheEmptyStatement(ctx *TheEmptyStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExpressionStatement(ctx *ExpressionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIfStatement(ctx *IfStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSwitchStatement(ctx *SwitchStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitWhileStatement(ctx *WhileStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitDoStatement(ctx *DoStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitForStatement(ctx *ForStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitForeachStatement(ctx *ForeachStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitBreakStatement(ctx *BreakStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitContinueStatement(ctx *ContinueStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitGotoStatement(ctx *GotoStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitReturnStatement(ctx *ReturnStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitThrowStatement(ctx *ThrowStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitTryStatement(ctx *TryStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCheckedStatement(ctx *CheckedStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUncheckedStatement(ctx *UncheckedStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLockStatement(ctx *LockStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUsingStatement(ctx *UsingStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitYieldStatement(ctx *YieldStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUnsafeStatement(ctx *UnsafeStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFixedStatement(ctx *FixedStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitBlock(ctx *BlockContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_variable_declaration(ctx *Local_variable_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_variable_type(ctx *Local_variable_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_variable_declarator(ctx *Local_variable_declaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_variable_initializer(ctx *Local_variable_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLocal_constant_declaration(ctx *Local_constant_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIf_body(ctx *If_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSwitch_section(ctx *Switch_sectionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSwitch_label(ctx *Switch_labelContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCase_guard(ctx *Case_guardContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitStatement_list(ctx *Statement_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFor_initializer(ctx *For_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFor_iterator(ctx *For_iteratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCatch_clauses(ctx *Catch_clausesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSpecific_catch_clause(ctx *Specific_catch_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitGeneral_catch_clause(ctx *General_catch_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitException_filter(ctx *Exception_filterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFinally_clause(ctx *Finally_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitResource_acquisition(ctx *Resource_acquisitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNamespace_declaration(ctx *Namespace_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitQualified_identifier(ctx *Qualified_identifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNamespace_body(ctx *Namespace_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExtern_alias_directives(ctx *Extern_alias_directivesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitExtern_alias_directive(ctx *Extern_alias_directiveContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUsing_directives(ctx *Using_directivesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUsingAliasDirective(ctx *UsingAliasDirectiveContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUsingNamespaceDirective(ctx *UsingNamespaceDirectiveContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitUsingStaticDirective(ctx *UsingStaticDirectiveContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNamespace_member_declarations(ctx *Namespace_member_declarationsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitNamespace_member_declaration(ctx *Namespace_member_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_declaration(ctx *Type_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitQualified_alias_member(ctx *Qualified_alias_memberContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_parameter_list(ctx *Type_parameter_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_parameter(ctx *Type_parameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitClass_base(ctx *Class_baseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterface_type_list(ctx *Interface_type_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_parameter_constraints_clauses(ctx *Type_parameter_constraints_clausesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_parameter_constraints_clause(ctx *Type_parameter_constraints_clauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitType_parameter_constraints(ctx *Type_parameter_constraintsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitPrimary_constraint(ctx *Primary_constraintContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSecondary_constraints(ctx *Secondary_constraintsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConstructor_constraint(ctx *Constructor_constraintContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitClass_body(ctx *Class_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitClass_member_declarations(ctx *Class_member_declarationsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitClass_member_declaration(ctx *Class_member_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAll_member_modifiers(ctx *All_member_modifiersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAll_member_modifier(ctx *All_member_modifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitCommon_member_declaration(ctx *Common_member_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitTyped_member_declaration(ctx *Typed_member_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConstant_declarators(ctx *Constant_declaratorsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConstant_declarator(ctx *Constant_declaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitVariable_declarators(ctx *Variable_declaratorsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitVariable_declarator(ctx *Variable_declaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitVariable_initializer(ctx *Variable_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitReturn_type(ctx *Return_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMember_name(ctx *Member_nameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMethod_body(ctx *Method_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFormal_parameter_list(ctx *Formal_parameter_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFixed_parameters(ctx *Fixed_parametersContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFixed_parameter(ctx *Fixed_parameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitParameter_modifier(ctx *Parameter_modifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitParameter_array(ctx *Parameter_arrayContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAccessor_declarations(ctx *Accessor_declarationsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitGet_accessor_declaration(ctx *Get_accessor_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitSet_accessor_declaration(ctx *Set_accessor_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAccessor_modifier(ctx *Accessor_modifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAccessor_body(ctx *Accessor_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEvent_accessor_declarations(ctx *Event_accessor_declarationsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAdd_accessor_declaration(ctx *Add_accessor_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitRemove_accessor_declaration(ctx *Remove_accessor_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitOverloadable_operator(ctx *Overloadable_operatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConversion_operator_declarator(ctx *Conversion_operator_declaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConstructor_initializer(ctx *Constructor_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitBody(ctx *BodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitStruct_interfaces(ctx *Struct_interfacesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitStruct_body(ctx *Struct_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitStruct_member_declaration(ctx *Struct_member_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitArray_type(ctx *Array_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitRank_specifier(ctx *Rank_specifierContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitArray_initializer(ctx *Array_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitVariant_type_parameter_list(ctx *Variant_type_parameter_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitVariant_type_parameter(ctx *Variant_type_parameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitVariance_annotation(ctx *Variance_annotationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterface_base(ctx *Interface_baseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterface_body(ctx *Interface_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterface_member_declaration(ctx *Interface_member_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterface_accessors(ctx *Interface_accessorsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEnum_base(ctx *Enum_baseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEnum_body(ctx *Enum_bodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEnum_member_declaration(ctx *Enum_member_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitGlobal_attribute_section(ctx *Global_attribute_sectionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitGlobal_attribute_target(ctx *Global_attribute_targetContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAttributes(ctx *AttributesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAttribute_section(ctx *Attribute_sectionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAttribute_target(ctx *Attribute_targetContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAttribute_list(ctx *Attribute_listContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAttribute(ctx *AttributeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitAttribute_argument(ctx *Attribute_argumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitPointer_type(ctx *Pointer_typeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFixed_pointer_declarators(ctx *Fixed_pointer_declaratorsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFixed_pointer_declarator(ctx *Fixed_pointer_declaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFixed_pointer_initializer(ctx *Fixed_pointer_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitFixed_size_buffer_declarator(ctx *Fixed_size_buffer_declaratorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitStackalloc_initializer(ctx *Stackalloc_initializerContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitRight_arrow(ctx *Right_arrowContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitRight_shift(ctx *Right_shiftContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitRight_shift_assignment(ctx *Right_shift_assignmentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitLiteral(ctx *LiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitBoolean_literal(ctx *Boolean_literalContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitString_literal(ctx *String_literalContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterpolated_regular_string(ctx *Interpolated_regular_stringContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterpolated_verbatium_string(ctx *Interpolated_verbatium_stringContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterpolated_regular_string_part(ctx *Interpolated_regular_string_partContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterpolated_verbatium_string_part(ctx *Interpolated_verbatium_string_partContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterpolated_string_expression(ctx *Interpolated_string_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitKeyword(ctx *KeywordContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitClass_definition(ctx *Class_definitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitStruct_definition(ctx *Struct_definitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitInterface_definition(ctx *Interface_definitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEnum_definition(ctx *Enum_definitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitDelegate_definition(ctx *Delegate_definitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitEvent_declaration(ctx *Event_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitField_declaration(ctx *Field_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitProperty_declaration(ctx *Property_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConstant_declaration(ctx *Constant_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIndexer_declaration(ctx *Indexer_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitDestructor_definition(ctx *Destructor_definitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitConstructor_declaration(ctx *Constructor_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMethod_declaration(ctx *Method_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMethod_member_name(ctx *Method_member_nameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitOperator_declaration(ctx *Operator_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitArg_declaration(ctx *Arg_declarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitMethod_invocation(ctx *Method_invocationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitObject_creation_expression(ctx *Object_creation_expressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseCSharpParserVisitor) VisitIdentifier(ctx *IdentifierContext) interface{} {
	return v.VisitChildren(ctx)
}
