// Code generated from Kql.g4 by ANTLR 4.13.1. DO NOT EDIT.

package kqlparser // Kql
import "github.com/antlr4-go/antlr/v4"

type BaseKqlVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BaseKqlVisitor) VisitTop(ctx *TopContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitQuery(ctx *QueryContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStatement(ctx *StatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitAliasDatabaseStatement(ctx *AliasDatabaseStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetStatement(ctx *LetStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetVariableDeclaration(ctx *LetVariableDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetFunctionDeclaration(ctx *LetFunctionDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetViewDeclaration(ctx *LetViewDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetViewParameterList(ctx *LetViewParameterListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetMaterializeDeclaration(ctx *LetMaterializeDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetEntityGroupDeclaration(ctx *LetEntityGroupDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetFunctionParameterList(ctx *LetFunctionParameterListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScalarParameter(ctx *ScalarParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScalarParameterDefault(ctx *ScalarParameterDefaultContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTabularParameter(ctx *TabularParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTabularParameterOpenSchema(ctx *TabularParameterOpenSchemaContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTabularParameterRowSchema(ctx *TabularParameterRowSchemaContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTabularParameterRowSchemaColumnDeclaration(ctx *TabularParameterRowSchemaColumnDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetFunctionBody(ctx *LetFunctionBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLetFunctionBodyStatement(ctx *LetFunctionBodyStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternStatement(ctx *DeclarePatternStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternDefinition(ctx *DeclarePatternDefinitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternParameterList(ctx *DeclarePatternParameterListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternParameter(ctx *DeclarePatternParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternPathParameter(ctx *DeclarePatternPathParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternRule(ctx *DeclarePatternRuleContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternRuleArgumentList(ctx *DeclarePatternRuleArgumentListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternRulePathArgument(ctx *DeclarePatternRulePathArgumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternRuleArgument(ctx *DeclarePatternRuleArgumentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclarePatternBody(ctx *DeclarePatternBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRestrictAccessStatement(ctx *RestrictAccessStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRestrictAccessStatementEntity(ctx *RestrictAccessStatementEntityContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSetStatement(ctx *SetStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSetStatementOptionValue(ctx *SetStatementOptionValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclareQueryParametersStatement(ctx *DeclareQueryParametersStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDeclareQueryParametersStatementParameter(ctx *DeclareQueryParametersStatementParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitQueryStatement(ctx *QueryStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExpression(ctx *ExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPipeExpression(ctx *PipeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPipedOperator(ctx *PipedOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPipeSubExpression(ctx *PipeSubExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitBeforePipeExpression(ctx *BeforePipeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitAfterPipeOperator(ctx *AfterPipeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitBeforeOrAfterPipeOperator(ctx *BeforeOrAfterPipeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitForkPipeOperator(ctx *ForkPipeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitAsOperator(ctx *AsOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitAssertSchemaOperator(ctx *AssertSchemaOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitConsumeOperator(ctx *ConsumeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitCountOperator(ctx *CountOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitCountOperatorAsClause(ctx *CountOperatorAsClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDistinctOperator(ctx *DistinctOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDistinctOperatorStarTarget(ctx *DistinctOperatorStarTargetContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDistinctOperatorColumnListTarget(ctx *DistinctOperatorColumnListTargetContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEvaluateOperator(ctx *EvaluateOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEvaluateOperatorSchemaClause(ctx *EvaluateOperatorSchemaClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExtendOperator(ctx *ExtendOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExecuteAndCacheOperator(ctx *ExecuteAndCacheOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFacetByOperator(ctx *FacetByOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFacetByOperatorWithOperatorClause(ctx *FacetByOperatorWithOperatorClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFacetByOperatorWithExpressionClause(ctx *FacetByOperatorWithExpressionClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperator(ctx *FindOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorParametersWhereClause(ctx *FindOperatorParametersWhereClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorInClause(ctx *FindOperatorInClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorProjectClause(ctx *FindOperatorProjectClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorProjectExpression(ctx *FindOperatorProjectExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorColumnExpression(ctx *FindOperatorColumnExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorOptionalColumnType(ctx *FindOperatorOptionalColumnTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorPackExpression(ctx *FindOperatorPackExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorProjectSmartClause(ctx *FindOperatorProjectSmartClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorProjectAwayClause(ctx *FindOperatorProjectAwayClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorProjectAwayStar(ctx *FindOperatorProjectAwayStarContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorProjectAwayColumnList(ctx *FindOperatorProjectAwayColumnListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorSource(ctx *FindOperatorSourceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFindOperatorSourceEntityExpression(ctx *FindOperatorSourceEntityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitForkOperator(ctx *ForkOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitForkOperatorFork(ctx *ForkOperatorForkContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitForkOperatorExpressionName(ctx *ForkOperatorExpressionNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitForkOperatorExpression(ctx *ForkOperatorExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitForkOperatorPipedOperator(ctx *ForkOperatorPipedOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGetSchemaOperator(ctx *GetSchemaOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMarkComponentsOperator(ctx *GraphMarkComponentsOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchOperator(ctx *GraphMatchOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchPattern(ctx *GraphMatchPatternContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchPatternNode(ctx *GraphMatchPatternNodeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchPatternUnnamedEdge(ctx *GraphMatchPatternUnnamedEdgeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchPatternNamedEdge(ctx *GraphMatchPatternNamedEdgeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchPatternRange(ctx *GraphMatchPatternRangeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchWhereClause(ctx *GraphMatchWhereClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphMatchProjectClause(ctx *GraphMatchProjectClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphToTableOperator(ctx *GraphToTableOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphToTableOutput(ctx *GraphToTableOutputContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphToTableAsClause(ctx *GraphToTableAsClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGraphShortestPathsOperator(ctx *GraphShortestPathsOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitInvokeOperator(ctx *InvokeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJoinOperator(ctx *JoinOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJoinOperatorOnClause(ctx *JoinOperatorOnClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJoinOperatorWhereClause(ctx *JoinOperatorWhereClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLookupOperator(ctx *LookupOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMacroExpandOperator(ctx *MacroExpandOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMacroExpandEntityGroup(ctx *MacroExpandEntityGroupContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityGroupExpression(ctx *EntityGroupExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeGraphOperator(ctx *MakeGraphOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeGraphIdClause(ctx *MakeGraphIdClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeGraphTablesAndKeysClause(ctx *MakeGraphTablesAndKeysClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeGraphPartitionedByClause(ctx *MakeGraphPartitionedByClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeSeriesOperator(ctx *MakeSeriesOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeSeriesOperatorOnClause(ctx *MakeSeriesOperatorOnClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeSeriesOperatorAggregation(ctx *MakeSeriesOperatorAggregationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeSeriesOperatorExpressionDefaultClause(ctx *MakeSeriesOperatorExpressionDefaultClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeSeriesOperatorInRangeClause(ctx *MakeSeriesOperatorInRangeClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeSeriesOperatorFromToStepClause(ctx *MakeSeriesOperatorFromToStepClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMakeSeriesOperatorByClause(ctx *MakeSeriesOperatorByClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMvapplyOperator(ctx *MvapplyOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMvapplyOperatorLimitClause(ctx *MvapplyOperatorLimitClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMvapplyOperatorIdClause(ctx *MvapplyOperatorIdClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMvapplyOperatorExpression(ctx *MvapplyOperatorExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMvapplyOperatorExpressionToClause(ctx *MvapplyOperatorExpressionToClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMvexpandOperator(ctx *MvexpandOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMvexpandOperatorExpression(ctx *MvexpandOperatorExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseOperator(ctx *ParseOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseOperatorKindClause(ctx *ParseOperatorKindClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseOperatorFlagsClause(ctx *ParseOperatorFlagsClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseOperatorNameAndOptionalType(ctx *ParseOperatorNameAndOptionalTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseOperatorPattern(ctx *ParseOperatorPatternContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseOperatorPatternSegment(ctx *ParseOperatorPatternSegmentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseWhereOperator(ctx *ParseWhereOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseKvOperator(ctx *ParseKvOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParseKvWithClause(ctx *ParseKvWithClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPartitionOperator(ctx *PartitionOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPartitionOperatorInClause(ctx *PartitionOperatorInClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPartitionOperatorSubExpressionBody(ctx *PartitionOperatorSubExpressionBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPartitionOperatorFullExpressionBody(ctx *PartitionOperatorFullExpressionBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPartitionByOperator(ctx *PartitionByOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPartitionByOperatorIdClause(ctx *PartitionByOperatorIdClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPrintOperator(ctx *PrintOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitProjectAwayOperator(ctx *ProjectAwayOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitProjectKeepOperator(ctx *ProjectKeepOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitProjectOperator(ctx *ProjectOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitProjectRenameOperator(ctx *ProjectRenameOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitProjectReorderOperator(ctx *ProjectReorderOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitProjectReorderExpression(ctx *ProjectReorderExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitReduceByOperator(ctx *ReduceByOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitReduceByWithClause(ctx *ReduceByWithClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRenderOperator(ctx *RenderOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRenderOperatorWithClause(ctx *RenderOperatorWithClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRenderOperatorLegacyPropertyList(ctx *RenderOperatorLegacyPropertyListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRenderOperatorProperty(ctx *RenderOperatorPropertyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRenderPropertyNameList(ctx *RenderPropertyNameListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRenderOperatorLegacyProperty(ctx *RenderOperatorLegacyPropertyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSampleDistinctOperator(ctx *SampleDistinctOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSampleOperator(ctx *SampleOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperator(ctx *ScanOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperatorOrderByClause(ctx *ScanOperatorOrderByClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperatorPartitionByClause(ctx *ScanOperatorPartitionByClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperatorDeclareClause(ctx *ScanOperatorDeclareClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperatorStep(ctx *ScanOperatorStepContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperatorStepOutputClause(ctx *ScanOperatorStepOutputClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperatorBody(ctx *ScanOperatorBodyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScanOperatorAssignment(ctx *ScanOperatorAssignmentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSearchOperator(ctx *SearchOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSearchOperatorStarAndExpression(ctx *SearchOperatorStarAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSearchOperatorInClause(ctx *SearchOperatorInClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSerializeOperator(ctx *SerializeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSortOperator(ctx *SortOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitOrderedExpression(ctx *OrderedExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSortOrdering(ctx *SortOrderingContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSummarizeOperator(ctx *SummarizeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSummarizeOperatorByClause(ctx *SummarizeOperatorByClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSummarizeOperatorLegacyBinClause(ctx *SummarizeOperatorLegacyBinClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTakeOperator(ctx *TakeOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTopOperator(ctx *TopOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTopHittersOperator(ctx *TopHittersOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTopHittersOperatorByClause(ctx *TopHittersOperatorByClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTopNestedOperator(ctx *TopNestedOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTopNestedOperatorPart(ctx *TopNestedOperatorPartContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTopNestedOperatorWithOthersClause(ctx *TopNestedOperatorWithOthersClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitUnionOperator(ctx *UnionOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitUnionOperatorExpression(ctx *UnionOperatorExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWhereOperator(ctx *WhereOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitContextualSubExpression(ctx *ContextualSubExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitContextualPipeExpression(ctx *ContextualPipeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitContextualPipeExpressionPipedOperator(ctx *ContextualPipeExpressionPipedOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStrictQueryOperatorParameter(ctx *StrictQueryOperatorParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRelaxedQueryOperatorParameter(ctx *RelaxedQueryOperatorParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitQueryOperatorProperty(ctx *QueryOperatorPropertyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNamedExpression(ctx *NamedExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNamedExpressionNameClause(ctx *NamedExpressionNameClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNamedExpressionNameList(ctx *NamedExpressionNameListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScopedFunctionCallExpression(ctx *ScopedFunctionCallExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitUnnamedExpression(ctx *UnnamedExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLogicalOrOperation(ctx *LogicalOrOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLogicalAndOperation(ctx *LogicalAndOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEqualityExpression(ctx *EqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEqualsEqualityExpression(ctx *EqualsEqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitListEqualityExpression(ctx *ListEqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitBetweenEqualityExpression(ctx *BetweenEqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStarEqualityExpression(ctx *StarEqualityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRelationalExpression(ctx *RelationalExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitAdditiveExpression(ctx *AdditiveExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitAdditiveOperation(ctx *AdditiveOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMultiplicativeExpression(ctx *MultiplicativeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMultiplicativeOperation(ctx *MultiplicativeOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStringOperatorExpression(ctx *StringOperatorExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStringBinaryOperatorExpression(ctx *StringBinaryOperatorExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStringBinaryOperation(ctx *StringBinaryOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStringBinaryOperator(ctx *StringBinaryOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStringStarOperatorExpression(ctx *StringStarOperatorExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitInvocationExpression(ctx *InvocationExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFunctionCallOrPathExpression(ctx *FunctionCallOrPathExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFunctionCallOrPathRoot(ctx *FunctionCallOrPathRootContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFunctionCallOrPathPathExpression(ctx *FunctionCallOrPathPathExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFunctionCallOrPathOperation(ctx *FunctionCallOrPathOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFunctionalCallOrPathPathOperation(ctx *FunctionalCallOrPathPathOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFunctionCallOrPathElementOperation(ctx *FunctionCallOrPathElementOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLegacyFunctionCallOrPathElementOperation(ctx *LegacyFunctionCallOrPathElementOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitToScalarExpression(ctx *ToScalarExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitToTableExpression(ctx *ToTableExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNoOptimizationParameter(ctx *NoOptimizationParameterContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDotCompositeFunctionCallExpression(ctx *DotCompositeFunctionCallExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDotCompositeFunctionCallOperation(ctx *DotCompositeFunctionCallOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitFunctionCallExpression(ctx *FunctionCallExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNamedFunctionCallExpression(ctx *NamedFunctionCallExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitArgumentExpression(ctx *ArgumentExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitCountExpression(ctx *CountExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStarExpression(ctx *StarExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitPrimaryExpression(ctx *PrimaryExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNameReferenceWithDataScope(ctx *NameReferenceWithDataScopeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDataScopeClause(ctx *DataScopeClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParenthesizedExpression(ctx *ParenthesizedExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRangeExpression(ctx *RangeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityExpression(ctx *EntityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityPathOrElementExpression(ctx *EntityPathOrElementExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityPathOrElementOperator(ctx *EntityPathOrElementOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityPathOperator(ctx *EntityPathOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityElementOperator(ctx *EntityElementOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLegacyEntityPathElementOperator(ctx *LegacyEntityPathElementOperatorContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityName(ctx *EntityNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEntityNameReference(ctx *EntityNameReferenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitAtSignName(ctx *AtSignNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExtendedPathName(ctx *ExtendedPathNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWildcardedEntityExpression(ctx *WildcardedEntityExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWildcardedPathExpression(ctx *WildcardedPathExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWildcardedPathName(ctx *WildcardedPathNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitContextualDataTableExpression(ctx *ContextualDataTableExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDataTableExpression(ctx *DataTableExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRowSchema(ctx *RowSchemaContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRowSchemaColumnDeclaration(ctx *RowSchemaColumnDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExternalDataExpression(ctx *ExternalDataExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExternalDataWithClause(ctx *ExternalDataWithClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExternalDataWithClauseProperty(ctx *ExternalDataWithClausePropertyContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMaterializedViewCombineExpression(ctx *MaterializedViewCombineExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMaterializeViewCombineBaseClause(ctx *MaterializeViewCombineBaseClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMaterializedViewCombineDeltaClause(ctx *MaterializedViewCombineDeltaClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitMaterializedViewCombineAggregationsClause(ctx *MaterializedViewCombineAggregationsClauseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitScalarType(ctx *ScalarTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExtendedScalarType(ctx *ExtendedScalarTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitParameterName(ctx *ParameterNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSimpleNameReference(ctx *SimpleNameReferenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExtendedNameReference(ctx *ExtendedNameReferenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWildcardedNameReference(ctx *WildcardedNameReferenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSimpleOrWildcardedNameReference(ctx *SimpleOrWildcardedNameReferenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitIdentifierName(ctx *IdentifierNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitKeywordName(ctx *KeywordNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitExtendedKeywordName(ctx *ExtendedKeywordNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitEscapedName(ctx *EscapedNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitIdentifierOrKeywordName(ctx *IdentifierOrKeywordNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitIdentifierOrKeywordOrEscapedName(ctx *IdentifierOrKeywordOrEscapedNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitIdentifierOrExtendedKeywordOrEscapedName(ctx *IdentifierOrExtendedKeywordOrEscapedNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitIdentifierOrExtendedKeywordName(ctx *IdentifierOrExtendedKeywordNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWildcardedName(ctx *WildcardedNameContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWildcardedNamePrefix(ctx *WildcardedNamePrefixContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitWildcardedNameSegment(ctx *WildcardedNameSegmentContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLiteralExpression(ctx *LiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitUnsignedLiteralExpression(ctx *UnsignedLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNumberLikeLiteralExpression(ctx *NumberLikeLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitNumericLiteralExpression(ctx *NumericLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSignedLiteralExpression(ctx *SignedLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitLongLiteralExpression(ctx *LongLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitIntLiteralExpression(ctx *IntLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitRealLiteralExpression(ctx *RealLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDecimalLiteralExpression(ctx *DecimalLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDateTimeLiteralExpression(ctx *DateTimeLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTimeSpanLiteralExpression(ctx *TimeSpanLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitBooleanLiteralExpression(ctx *BooleanLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitGuidLiteralExpression(ctx *GuidLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitTypeLiteralExpression(ctx *TypeLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSignedLongLiteralExpression(ctx *SignedLongLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitSignedRealLiteralExpression(ctx *SignedRealLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitStringLiteralExpression(ctx *StringLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitDynamicLiteralExpression(ctx *DynamicLiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonValue(ctx *JsonValueContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonObject(ctx *JsonObjectContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonPair(ctx *JsonPairContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonArray(ctx *JsonArrayContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonBoolean(ctx *JsonBooleanContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonDateTime(ctx *JsonDateTimeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonGuid(ctx *JsonGuidContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonNull(ctx *JsonNullContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonString(ctx *JsonStringContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonTimeSpan(ctx *JsonTimeSpanContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonLong(ctx *JsonLongContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BaseKqlVisitor) VisitJsonReal(ctx *JsonRealContext) interface{} {
	return v.VisitChildren(ctx)
}
