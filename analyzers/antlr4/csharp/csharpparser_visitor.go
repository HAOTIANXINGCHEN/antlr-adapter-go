// Code generated from CSharpParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package csharp // CSharpParser
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by CSharpParser.
type CSharpParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by CSharpParser#compilation_unit.
	VisitCompilation_unit(ctx *Compilation_unitContext) interface{}

	// Visit a parse tree produced by CSharpParser#namespace_or_type_name.
	VisitNamespace_or_type_name(ctx *Namespace_or_type_nameContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_.
	VisitType_(ctx *Type_Context) interface{}

	// Visit a parse tree produced by CSharpParser#base_type.
	VisitBase_type(ctx *Base_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#tuple_type.
	VisitTuple_type(ctx *Tuple_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#tuple_element.
	VisitTuple_element(ctx *Tuple_elementContext) interface{}

	// Visit a parse tree produced by CSharpParser#simple_type.
	VisitSimple_type(ctx *Simple_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#numeric_type.
	VisitNumeric_type(ctx *Numeric_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#integral_type.
	VisitIntegral_type(ctx *Integral_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#floating_point_type.
	VisitFloating_point_type(ctx *Floating_point_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#class_type.
	VisitClass_type(ctx *Class_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_argument_list.
	VisitType_argument_list(ctx *Type_argument_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#argument_list.
	VisitArgument_list(ctx *Argument_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#argument.
	VisitArgument(ctx *ArgumentContext) interface{}

	// Visit a parse tree produced by CSharpParser#expression.
	VisitExpression(ctx *ExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#non_assignment_expression.
	VisitNon_assignment_expression(ctx *Non_assignment_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#assignment.
	VisitAssignment(ctx *AssignmentContext) interface{}

	// Visit a parse tree produced by CSharpParser#assignment_operator.
	VisitAssignment_operator(ctx *Assignment_operatorContext) interface{}

	// Visit a parse tree produced by CSharpParser#conditional_expression.
	VisitConditional_expression(ctx *Conditional_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#null_coalescing_expression.
	VisitNull_coalescing_expression(ctx *Null_coalescing_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#conditional_or_expression.
	VisitConditional_or_expression(ctx *Conditional_or_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#conditional_and_expression.
	VisitConditional_and_expression(ctx *Conditional_and_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#inclusive_or_expression.
	VisitInclusive_or_expression(ctx *Inclusive_or_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#exclusive_or_expression.
	VisitExclusive_or_expression(ctx *Exclusive_or_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#and_expression.
	VisitAnd_expression(ctx *And_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#equality_expression.
	VisitEquality_expression(ctx *Equality_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#relational_expression.
	VisitRelational_expression(ctx *Relational_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#shift_expression.
	VisitShift_expression(ctx *Shift_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#additive_expression.
	VisitAdditive_expression(ctx *Additive_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#multiplicative_expression.
	VisitMultiplicative_expression(ctx *Multiplicative_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#switch_expression.
	VisitSwitch_expression(ctx *Switch_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#switch_expression_arms.
	VisitSwitch_expression_arms(ctx *Switch_expression_armsContext) interface{}

	// Visit a parse tree produced by CSharpParser#switch_expression_arm.
	VisitSwitch_expression_arm(ctx *Switch_expression_armContext) interface{}

	// Visit a parse tree produced by CSharpParser#range_expression.
	VisitRange_expression(ctx *Range_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#unary_expression.
	VisitUnary_expression(ctx *Unary_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#cast_expression.
	VisitCast_expression(ctx *Cast_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#primary_expression.
	VisitPrimary_expression(ctx *Primary_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#literalExpression.
	VisitLiteralExpression(ctx *LiteralExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#simpleNameExpression.
	VisitSimpleNameExpression(ctx *SimpleNameExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#parenthesisExpressions.
	VisitParenthesisExpressions(ctx *ParenthesisExpressionsContext) interface{}

	// Visit a parse tree produced by CSharpParser#memberAccessExpression.
	VisitMemberAccessExpression(ctx *MemberAccessExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#literalAccessExpression.
	VisitLiteralAccessExpression(ctx *LiteralAccessExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#thisReferenceExpression.
	VisitThisReferenceExpression(ctx *ThisReferenceExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#baseAccessExpression.
	VisitBaseAccessExpression(ctx *BaseAccessExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#objectCreationExpression.
	VisitObjectCreationExpression(ctx *ObjectCreationExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#tupleExpression.
	VisitTupleExpression(ctx *TupleExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#typeofExpression.
	VisitTypeofExpression(ctx *TypeofExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#checkedExpression.
	VisitCheckedExpression(ctx *CheckedExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#uncheckedExpression.
	VisitUncheckedExpression(ctx *UncheckedExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#defaultValueExpression.
	VisitDefaultValueExpression(ctx *DefaultValueExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#anonymousMethodExpression.
	VisitAnonymousMethodExpression(ctx *AnonymousMethodExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#sizeofExpression.
	VisitSizeofExpression(ctx *SizeofExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#nameofExpression.
	VisitNameofExpression(ctx *NameofExpressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#throwable_expression.
	VisitThrowable_expression(ctx *Throwable_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#throw_expression.
	VisitThrow_expression(ctx *Throw_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#member_access.
	VisitMember_access(ctx *Member_accessContext) interface{}

	// Visit a parse tree produced by CSharpParser#bracket_expression.
	VisitBracket_expression(ctx *Bracket_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#indexer_argument.
	VisitIndexer_argument(ctx *Indexer_argumentContext) interface{}

	// Visit a parse tree produced by CSharpParser#predefined_type.
	VisitPredefined_type(ctx *Predefined_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#expression_list.
	VisitExpression_list(ctx *Expression_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#object_or_collection_initializer.
	VisitObject_or_collection_initializer(ctx *Object_or_collection_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#object_initializer.
	VisitObject_initializer(ctx *Object_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#member_initializer_list.
	VisitMember_initializer_list(ctx *Member_initializer_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#member_initializer.
	VisitMember_initializer(ctx *Member_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#initializer_value.
	VisitInitializer_value(ctx *Initializer_valueContext) interface{}

	// Visit a parse tree produced by CSharpParser#collection_initializer.
	VisitCollection_initializer(ctx *Collection_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#element_initializer.
	VisitElement_initializer(ctx *Element_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#anonymous_object_initializer.
	VisitAnonymous_object_initializer(ctx *Anonymous_object_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#member_declarator_list.
	VisitMember_declarator_list(ctx *Member_declarator_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#member_declarator.
	VisitMember_declarator(ctx *Member_declaratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#unbound_type_name.
	VisitUnbound_type_name(ctx *Unbound_type_nameContext) interface{}

	// Visit a parse tree produced by CSharpParser#generic_dimension_specifier.
	VisitGeneric_dimension_specifier(ctx *Generic_dimension_specifierContext) interface{}

	// Visit a parse tree produced by CSharpParser#isType.
	VisitIsType(ctx *IsTypeContext) interface{}

	// Visit a parse tree produced by CSharpParser#isTypePatternArms.
	VisitIsTypePatternArms(ctx *IsTypePatternArmsContext) interface{}

	// Visit a parse tree produced by CSharpParser#isTypePatternArm.
	VisitIsTypePatternArm(ctx *IsTypePatternArmContext) interface{}

	// Visit a parse tree produced by CSharpParser#lambda_expression.
	VisitLambda_expression(ctx *Lambda_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#anonymous_function_signature.
	VisitAnonymous_function_signature(ctx *Anonymous_function_signatureContext) interface{}

	// Visit a parse tree produced by CSharpParser#explicit_anonymous_function_parameter_list.
	VisitExplicit_anonymous_function_parameter_list(ctx *Explicit_anonymous_function_parameter_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#explicit_anonymous_function_parameter.
	VisitExplicit_anonymous_function_parameter(ctx *Explicit_anonymous_function_parameterContext) interface{}

	// Visit a parse tree produced by CSharpParser#implicit_anonymous_function_parameter_list.
	VisitImplicit_anonymous_function_parameter_list(ctx *Implicit_anonymous_function_parameter_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#anonymous_function_body.
	VisitAnonymous_function_body(ctx *Anonymous_function_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#query_expression.
	VisitQuery_expression(ctx *Query_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#from_clause.
	VisitFrom_clause(ctx *From_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#query_body.
	VisitQuery_body(ctx *Query_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#query_body_clause.
	VisitQuery_body_clause(ctx *Query_body_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#let_clause.
	VisitLet_clause(ctx *Let_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#where_clause.
	VisitWhere_clause(ctx *Where_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#combined_join_clause.
	VisitCombined_join_clause(ctx *Combined_join_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#orderby_clause.
	VisitOrderby_clause(ctx *Orderby_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#ordering.
	VisitOrdering(ctx *OrderingContext) interface{}

	// Visit a parse tree produced by CSharpParser#select_or_group_clause.
	VisitSelect_or_group_clause(ctx *Select_or_group_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#query_continuation.
	VisitQuery_continuation(ctx *Query_continuationContext) interface{}

	// Visit a parse tree produced by CSharpParser#statement.
	VisitStatement(ctx *StatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#declarationStatement.
	VisitDeclarationStatement(ctx *DeclarationStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_function_declaration.
	VisitLocal_function_declaration(ctx *Local_function_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_function_header.
	VisitLocal_function_header(ctx *Local_function_headerContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_function_modifiers.
	VisitLocal_function_modifiers(ctx *Local_function_modifiersContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_function_body.
	VisitLocal_function_body(ctx *Local_function_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#labeled_Statement.
	VisitLabeled_Statement(ctx *Labeled_StatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#embedded_statement.
	VisitEmbedded_statement(ctx *Embedded_statementContext) interface{}

	// Visit a parse tree produced by CSharpParser#theEmptyStatement.
	VisitTheEmptyStatement(ctx *TheEmptyStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#expressionStatement.
	VisitExpressionStatement(ctx *ExpressionStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#ifStatement.
	VisitIfStatement(ctx *IfStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#switchStatement.
	VisitSwitchStatement(ctx *SwitchStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#whileStatement.
	VisitWhileStatement(ctx *WhileStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#doStatement.
	VisitDoStatement(ctx *DoStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#forStatement.
	VisitForStatement(ctx *ForStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#foreachStatement.
	VisitForeachStatement(ctx *ForeachStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#breakStatement.
	VisitBreakStatement(ctx *BreakStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#continueStatement.
	VisitContinueStatement(ctx *ContinueStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#gotoStatement.
	VisitGotoStatement(ctx *GotoStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#returnStatement.
	VisitReturnStatement(ctx *ReturnStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#throwStatement.
	VisitThrowStatement(ctx *ThrowStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#tryStatement.
	VisitTryStatement(ctx *TryStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#checkedStatement.
	VisitCheckedStatement(ctx *CheckedStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#uncheckedStatement.
	VisitUncheckedStatement(ctx *UncheckedStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#lockStatement.
	VisitLockStatement(ctx *LockStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#usingStatement.
	VisitUsingStatement(ctx *UsingStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#yieldStatement.
	VisitYieldStatement(ctx *YieldStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#unsafeStatement.
	VisitUnsafeStatement(ctx *UnsafeStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#fixedStatement.
	VisitFixedStatement(ctx *FixedStatementContext) interface{}

	// Visit a parse tree produced by CSharpParser#block.
	VisitBlock(ctx *BlockContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_variable_declaration.
	VisitLocal_variable_declaration(ctx *Local_variable_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_variable_type.
	VisitLocal_variable_type(ctx *Local_variable_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_variable_declarator.
	VisitLocal_variable_declarator(ctx *Local_variable_declaratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_variable_initializer.
	VisitLocal_variable_initializer(ctx *Local_variable_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#local_constant_declaration.
	VisitLocal_constant_declaration(ctx *Local_constant_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#if_body.
	VisitIf_body(ctx *If_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#switch_section.
	VisitSwitch_section(ctx *Switch_sectionContext) interface{}

	// Visit a parse tree produced by CSharpParser#switch_label.
	VisitSwitch_label(ctx *Switch_labelContext) interface{}

	// Visit a parse tree produced by CSharpParser#case_guard.
	VisitCase_guard(ctx *Case_guardContext) interface{}

	// Visit a parse tree produced by CSharpParser#statement_list.
	VisitStatement_list(ctx *Statement_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#for_initializer.
	VisitFor_initializer(ctx *For_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#for_iterator.
	VisitFor_iterator(ctx *For_iteratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#catch_clauses.
	VisitCatch_clauses(ctx *Catch_clausesContext) interface{}

	// Visit a parse tree produced by CSharpParser#specific_catch_clause.
	VisitSpecific_catch_clause(ctx *Specific_catch_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#general_catch_clause.
	VisitGeneral_catch_clause(ctx *General_catch_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#exception_filter.
	VisitException_filter(ctx *Exception_filterContext) interface{}

	// Visit a parse tree produced by CSharpParser#finally_clause.
	VisitFinally_clause(ctx *Finally_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#resource_acquisition.
	VisitResource_acquisition(ctx *Resource_acquisitionContext) interface{}

	// Visit a parse tree produced by CSharpParser#namespace_declaration.
	VisitNamespace_declaration(ctx *Namespace_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#qualified_identifier.
	VisitQualified_identifier(ctx *Qualified_identifierContext) interface{}

	// Visit a parse tree produced by CSharpParser#namespace_body.
	VisitNamespace_body(ctx *Namespace_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#extern_alias_directives.
	VisitExtern_alias_directives(ctx *Extern_alias_directivesContext) interface{}

	// Visit a parse tree produced by CSharpParser#extern_alias_directive.
	VisitExtern_alias_directive(ctx *Extern_alias_directiveContext) interface{}

	// Visit a parse tree produced by CSharpParser#using_directives.
	VisitUsing_directives(ctx *Using_directivesContext) interface{}

	// Visit a parse tree produced by CSharpParser#usingAliasDirective.
	VisitUsingAliasDirective(ctx *UsingAliasDirectiveContext) interface{}

	// Visit a parse tree produced by CSharpParser#usingNamespaceDirective.
	VisitUsingNamespaceDirective(ctx *UsingNamespaceDirectiveContext) interface{}

	// Visit a parse tree produced by CSharpParser#usingStaticDirective.
	VisitUsingStaticDirective(ctx *UsingStaticDirectiveContext) interface{}

	// Visit a parse tree produced by CSharpParser#namespace_member_declarations.
	VisitNamespace_member_declarations(ctx *Namespace_member_declarationsContext) interface{}

	// Visit a parse tree produced by CSharpParser#namespace_member_declaration.
	VisitNamespace_member_declaration(ctx *Namespace_member_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_declaration.
	VisitType_declaration(ctx *Type_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#qualified_alias_member.
	VisitQualified_alias_member(ctx *Qualified_alias_memberContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_parameter_list.
	VisitType_parameter_list(ctx *Type_parameter_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_parameter.
	VisitType_parameter(ctx *Type_parameterContext) interface{}

	// Visit a parse tree produced by CSharpParser#class_base.
	VisitClass_base(ctx *Class_baseContext) interface{}

	// Visit a parse tree produced by CSharpParser#interface_type_list.
	VisitInterface_type_list(ctx *Interface_type_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_parameter_constraints_clauses.
	VisitType_parameter_constraints_clauses(ctx *Type_parameter_constraints_clausesContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_parameter_constraints_clause.
	VisitType_parameter_constraints_clause(ctx *Type_parameter_constraints_clauseContext) interface{}

	// Visit a parse tree produced by CSharpParser#type_parameter_constraints.
	VisitType_parameter_constraints(ctx *Type_parameter_constraintsContext) interface{}

	// Visit a parse tree produced by CSharpParser#primary_constraint.
	VisitPrimary_constraint(ctx *Primary_constraintContext) interface{}

	// Visit a parse tree produced by CSharpParser#secondary_constraints.
	VisitSecondary_constraints(ctx *Secondary_constraintsContext) interface{}

	// Visit a parse tree produced by CSharpParser#constructor_constraint.
	VisitConstructor_constraint(ctx *Constructor_constraintContext) interface{}

	// Visit a parse tree produced by CSharpParser#class_body.
	VisitClass_body(ctx *Class_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#class_member_declarations.
	VisitClass_member_declarations(ctx *Class_member_declarationsContext) interface{}

	// Visit a parse tree produced by CSharpParser#class_member_declaration.
	VisitClass_member_declaration(ctx *Class_member_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#all_member_modifiers.
	VisitAll_member_modifiers(ctx *All_member_modifiersContext) interface{}

	// Visit a parse tree produced by CSharpParser#all_member_modifier.
	VisitAll_member_modifier(ctx *All_member_modifierContext) interface{}

	// Visit a parse tree produced by CSharpParser#common_member_declaration.
	VisitCommon_member_declaration(ctx *Common_member_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#typed_member_declaration.
	VisitTyped_member_declaration(ctx *Typed_member_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#constant_declarators.
	VisitConstant_declarators(ctx *Constant_declaratorsContext) interface{}

	// Visit a parse tree produced by CSharpParser#constant_declarator.
	VisitConstant_declarator(ctx *Constant_declaratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#variable_declarators.
	VisitVariable_declarators(ctx *Variable_declaratorsContext) interface{}

	// Visit a parse tree produced by CSharpParser#variable_declarator.
	VisitVariable_declarator(ctx *Variable_declaratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#variable_initializer.
	VisitVariable_initializer(ctx *Variable_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#return_type.
	VisitReturn_type(ctx *Return_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#member_name.
	VisitMember_name(ctx *Member_nameContext) interface{}

	// Visit a parse tree produced by CSharpParser#method_body.
	VisitMethod_body(ctx *Method_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#formal_parameter_list.
	VisitFormal_parameter_list(ctx *Formal_parameter_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#fixed_parameters.
	VisitFixed_parameters(ctx *Fixed_parametersContext) interface{}

	// Visit a parse tree produced by CSharpParser#fixed_parameter.
	VisitFixed_parameter(ctx *Fixed_parameterContext) interface{}

	// Visit a parse tree produced by CSharpParser#parameter_modifier.
	VisitParameter_modifier(ctx *Parameter_modifierContext) interface{}

	// Visit a parse tree produced by CSharpParser#parameter_array.
	VisitParameter_array(ctx *Parameter_arrayContext) interface{}

	// Visit a parse tree produced by CSharpParser#accessor_declarations.
	VisitAccessor_declarations(ctx *Accessor_declarationsContext) interface{}

	// Visit a parse tree produced by CSharpParser#get_accessor_declaration.
	VisitGet_accessor_declaration(ctx *Get_accessor_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#set_accessor_declaration.
	VisitSet_accessor_declaration(ctx *Set_accessor_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#accessor_modifier.
	VisitAccessor_modifier(ctx *Accessor_modifierContext) interface{}

	// Visit a parse tree produced by CSharpParser#accessor_body.
	VisitAccessor_body(ctx *Accessor_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#event_accessor_declarations.
	VisitEvent_accessor_declarations(ctx *Event_accessor_declarationsContext) interface{}

	// Visit a parse tree produced by CSharpParser#add_accessor_declaration.
	VisitAdd_accessor_declaration(ctx *Add_accessor_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#remove_accessor_declaration.
	VisitRemove_accessor_declaration(ctx *Remove_accessor_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#overloadable_operator.
	VisitOverloadable_operator(ctx *Overloadable_operatorContext) interface{}

	// Visit a parse tree produced by CSharpParser#conversion_operator_declarator.
	VisitConversion_operator_declarator(ctx *Conversion_operator_declaratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#constructor_initializer.
	VisitConstructor_initializer(ctx *Constructor_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#body.
	VisitBody(ctx *BodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#struct_interfaces.
	VisitStruct_interfaces(ctx *Struct_interfacesContext) interface{}

	// Visit a parse tree produced by CSharpParser#struct_body.
	VisitStruct_body(ctx *Struct_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#struct_member_declaration.
	VisitStruct_member_declaration(ctx *Struct_member_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#array_type.
	VisitArray_type(ctx *Array_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#rank_specifier.
	VisitRank_specifier(ctx *Rank_specifierContext) interface{}

	// Visit a parse tree produced by CSharpParser#array_initializer.
	VisitArray_initializer(ctx *Array_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#variant_type_parameter_list.
	VisitVariant_type_parameter_list(ctx *Variant_type_parameter_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#variant_type_parameter.
	VisitVariant_type_parameter(ctx *Variant_type_parameterContext) interface{}

	// Visit a parse tree produced by CSharpParser#variance_annotation.
	VisitVariance_annotation(ctx *Variance_annotationContext) interface{}

	// Visit a parse tree produced by CSharpParser#interface_base.
	VisitInterface_base(ctx *Interface_baseContext) interface{}

	// Visit a parse tree produced by CSharpParser#interface_body.
	VisitInterface_body(ctx *Interface_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#interface_member_declaration.
	VisitInterface_member_declaration(ctx *Interface_member_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#interface_accessors.
	VisitInterface_accessors(ctx *Interface_accessorsContext) interface{}

	// Visit a parse tree produced by CSharpParser#enum_base.
	VisitEnum_base(ctx *Enum_baseContext) interface{}

	// Visit a parse tree produced by CSharpParser#enum_body.
	VisitEnum_body(ctx *Enum_bodyContext) interface{}

	// Visit a parse tree produced by CSharpParser#enum_member_declaration.
	VisitEnum_member_declaration(ctx *Enum_member_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#global_attribute_section.
	VisitGlobal_attribute_section(ctx *Global_attribute_sectionContext) interface{}

	// Visit a parse tree produced by CSharpParser#global_attribute_target.
	VisitGlobal_attribute_target(ctx *Global_attribute_targetContext) interface{}

	// Visit a parse tree produced by CSharpParser#attributes.
	VisitAttributes(ctx *AttributesContext) interface{}

	// Visit a parse tree produced by CSharpParser#attribute_section.
	VisitAttribute_section(ctx *Attribute_sectionContext) interface{}

	// Visit a parse tree produced by CSharpParser#attribute_target.
	VisitAttribute_target(ctx *Attribute_targetContext) interface{}

	// Visit a parse tree produced by CSharpParser#attribute_list.
	VisitAttribute_list(ctx *Attribute_listContext) interface{}

	// Visit a parse tree produced by CSharpParser#attribute.
	VisitAttribute(ctx *AttributeContext) interface{}

	// Visit a parse tree produced by CSharpParser#attribute_argument.
	VisitAttribute_argument(ctx *Attribute_argumentContext) interface{}

	// Visit a parse tree produced by CSharpParser#pointer_type.
	VisitPointer_type(ctx *Pointer_typeContext) interface{}

	// Visit a parse tree produced by CSharpParser#fixed_pointer_declarators.
	VisitFixed_pointer_declarators(ctx *Fixed_pointer_declaratorsContext) interface{}

	// Visit a parse tree produced by CSharpParser#fixed_pointer_declarator.
	VisitFixed_pointer_declarator(ctx *Fixed_pointer_declaratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#fixed_pointer_initializer.
	VisitFixed_pointer_initializer(ctx *Fixed_pointer_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#fixed_size_buffer_declarator.
	VisitFixed_size_buffer_declarator(ctx *Fixed_size_buffer_declaratorContext) interface{}

	// Visit a parse tree produced by CSharpParser#stackalloc_initializer.
	VisitStackalloc_initializer(ctx *Stackalloc_initializerContext) interface{}

	// Visit a parse tree produced by CSharpParser#right_arrow.
	VisitRight_arrow(ctx *Right_arrowContext) interface{}

	// Visit a parse tree produced by CSharpParser#right_shift.
	VisitRight_shift(ctx *Right_shiftContext) interface{}

	// Visit a parse tree produced by CSharpParser#right_shift_assignment.
	VisitRight_shift_assignment(ctx *Right_shift_assignmentContext) interface{}

	// Visit a parse tree produced by CSharpParser#literal.
	VisitLiteral(ctx *LiteralContext) interface{}

	// Visit a parse tree produced by CSharpParser#boolean_literal.
	VisitBoolean_literal(ctx *Boolean_literalContext) interface{}

	// Visit a parse tree produced by CSharpParser#string_literal.
	VisitString_literal(ctx *String_literalContext) interface{}

	// Visit a parse tree produced by CSharpParser#interpolated_regular_string.
	VisitInterpolated_regular_string(ctx *Interpolated_regular_stringContext) interface{}

	// Visit a parse tree produced by CSharpParser#interpolated_verbatium_string.
	VisitInterpolated_verbatium_string(ctx *Interpolated_verbatium_stringContext) interface{}

	// Visit a parse tree produced by CSharpParser#interpolated_regular_string_part.
	VisitInterpolated_regular_string_part(ctx *Interpolated_regular_string_partContext) interface{}

	// Visit a parse tree produced by CSharpParser#interpolated_verbatium_string_part.
	VisitInterpolated_verbatium_string_part(ctx *Interpolated_verbatium_string_partContext) interface{}

	// Visit a parse tree produced by CSharpParser#interpolated_string_expression.
	VisitInterpolated_string_expression(ctx *Interpolated_string_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#keyword.
	VisitKeyword(ctx *KeywordContext) interface{}

	// Visit a parse tree produced by CSharpParser#class_definition.
	VisitClass_definition(ctx *Class_definitionContext) interface{}

	// Visit a parse tree produced by CSharpParser#struct_definition.
	VisitStruct_definition(ctx *Struct_definitionContext) interface{}

	// Visit a parse tree produced by CSharpParser#interface_definition.
	VisitInterface_definition(ctx *Interface_definitionContext) interface{}

	// Visit a parse tree produced by CSharpParser#enum_definition.
	VisitEnum_definition(ctx *Enum_definitionContext) interface{}

	// Visit a parse tree produced by CSharpParser#delegate_definition.
	VisitDelegate_definition(ctx *Delegate_definitionContext) interface{}

	// Visit a parse tree produced by CSharpParser#event_declaration.
	VisitEvent_declaration(ctx *Event_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#field_declaration.
	VisitField_declaration(ctx *Field_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#property_declaration.
	VisitProperty_declaration(ctx *Property_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#constant_declaration.
	VisitConstant_declaration(ctx *Constant_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#indexer_declaration.
	VisitIndexer_declaration(ctx *Indexer_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#destructor_definition.
	VisitDestructor_definition(ctx *Destructor_definitionContext) interface{}

	// Visit a parse tree produced by CSharpParser#constructor_declaration.
	VisitConstructor_declaration(ctx *Constructor_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#method_declaration.
	VisitMethod_declaration(ctx *Method_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#method_member_name.
	VisitMethod_member_name(ctx *Method_member_nameContext) interface{}

	// Visit a parse tree produced by CSharpParser#operator_declaration.
	VisitOperator_declaration(ctx *Operator_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#arg_declaration.
	VisitArg_declaration(ctx *Arg_declarationContext) interface{}

	// Visit a parse tree produced by CSharpParser#method_invocation.
	VisitMethod_invocation(ctx *Method_invocationContext) interface{}

	// Visit a parse tree produced by CSharpParser#object_creation_expression.
	VisitObject_creation_expression(ctx *Object_creation_expressionContext) interface{}

	// Visit a parse tree produced by CSharpParser#identifier.
	VisitIdentifier(ctx *IdentifierContext) interface{}
}
