// SPDX-License-Identifier: Apache-2.0

package substraitproto

import (
	"fmt"

	substraitgo "github.com/substrait-io/substrait-go/v9"
	"github.com/substrait-io/substrait-go/v9/expr"
	"github.com/substrait-io/substrait-go/v9/extensions"
	"github.com/substrait-io/substrait-go/v9/plan"
	"github.com/substrait-io/substrait-go/v9/types"
	proto "github.com/substrait-io/substrait-protobuf/go/substraitpb"
)

// ExprToProto encodes an expression as its protobuf message.
func ExprToProto(e expr.Expression) *proto.Expression {
	switch e := e.(type) {
	case *expr.Cast:
		return castToProto(e)
	case *expr.DynamicParameter:
		return dynamicParameterToProto(e)
	case *expr.IfThen:
		return ifThenToProto(e)
	case *expr.SwitchExpr:
		return switchExprToProto(e)
	case *expr.SingularOrList:
		return singularOrListToProto(e)
	case *expr.MultiOrList:
		return multiOrListToProto(e)
	case *expr.MapExpr:
		return mapExprToProto(e)
	case *expr.StructExpr:
		return structExprToProto(e)
	case *expr.ListExpr:
		return listExprToProto(e)
	case *expr.Lambda:
		return lambdaToProto(e)
	case *expr.ScalarFunction:
		return scalarFunctionToProto(e)
	case *expr.WindowFunction:
		return windowFunctionToProto(e)
	case *expr.FieldReference:
		return FieldReferenceToProto(e)
	case *plan.ScalarSubquery:
		return scalarSubqueryToProto(e)
	case *plan.InPredicateSubquery:
		return inPredicateSubqueryToProto(e)
	case *plan.SetPredicateSubquery:
		return setPredicateSubqueryToProto(e)
	case *plan.SetComparisonSubquery:
		return setComparisonSubqueryToProto(e)
	case expr.Literal:
		return &proto.Expression{
			RexType: &proto.Expression_Literal_{Literal: LiteralToProto(e)},
		}
	default:
		panic(fmt.Sprintf("wire: unhandled expression %T", e))
	}
}

func castToProto(ex *expr.Cast) *proto.Expression {
	return &proto.Expression{
		RexType: &proto.Expression_Cast_{
			Cast: &proto.Expression_Cast{
				Type:            TypeToProto(ex.Type),
				Input:           ExprToProto(ex.Input),
				FailureBehavior: proto.Expression_Cast_FailureBehavior(ex.FailureBehavior),
			},
		},
	}
}

func dynamicParameterToProto(dp *expr.DynamicParameter) *proto.Expression {
	return &proto.Expression{
		RexType: &proto.Expression_DynamicParameter{
			DynamicParameter: &proto.DynamicParameter{
				Type:               TypeToProto(dp.OutputType),
				ParameterReference: dp.ParameterReference,
			},
		},
	}
}

func ifThenToProto(ex *expr.IfThen) *proto.Expression {
	clauses := make([]*proto.Expression_IfThen_IfClause, ex.NIfs())
	for i := range clauses {
		pair := ex.IfPair(i)
		clauses[i] = &proto.Expression_IfThen_IfClause{
			If:   ExprToProto(pair.If),
			Then: ExprToProto(pair.Then),
		}
	}

	var elseClause *proto.Expression
	if e := ex.Else(); e != nil {
		elseClause = ExprToProto(e)
	}
	return &proto.Expression{
		RexType: &proto.Expression_IfThen_{
			IfThen: &proto.Expression_IfThen{
				Ifs:  clauses,
				Else: elseClause,
			},
		},
	}
}

func switchExprToProto(ex *expr.SwitchExpr) *proto.Expression {
	var elseExpr *proto.Expression
	if e := ex.Else(); e != nil {
		elseExpr = ExprToProto(e)
	}

	cases := make([]*proto.Expression_SwitchExpression_IfValue, ex.NCases())
	for i := range cases {
		c := ex.Case(i)
		cases[i] = &proto.Expression_SwitchExpression_IfValue{
			If:   LiteralToProto(c.If),
			Then: ExprToProto(c.Then),
		}
	}

	return &proto.Expression{
		RexType: &proto.Expression_SwitchExpression_{
			SwitchExpression: &proto.Expression_SwitchExpression{
				Match: ExprToProto(ex.MatchExpr()),
				Ifs:   cases,
				Else:  elseExpr,
			},
		},
	}
}

func singularOrListToProto(ex *expr.SingularOrList) *proto.Expression {
	opts := make([]*proto.Expression, len(ex.Options))
	for i, o := range ex.Options {
		opts[i] = ExprToProto(o)
	}
	return &proto.Expression{
		RexType: &proto.Expression_SingularOrList_{
			SingularOrList: &proto.Expression_SingularOrList{
				Value:   ExprToProto(ex.Value),
				Options: opts,
			},
		},
	}
}

func multiOrListToProto(ex *expr.MultiOrList) *proto.Expression {
	toSlice := func(exprs []expr.Expression) []*proto.Expression {
		out := make([]*proto.Expression, len(exprs))
		for i, e := range exprs {
			out[i] = ExprToProto(e)
		}
		return out
	}

	opts := make([]*proto.Expression_MultiOrList_Record, len(ex.Options))
	for i, o := range ex.Options {
		opts[i] = &proto.Expression_MultiOrList_Record{Fields: toSlice(o)}
	}

	return &proto.Expression{
		RexType: &proto.Expression_MultiOrList_{
			MultiOrList: &proto.Expression_MultiOrList{
				Value:   toSlice(ex.Value),
				Options: opts,
			},
		},
	}
}

func mapExprToProto(ex *expr.MapExpr) *proto.Expression {
	kvs := make([]*proto.Expression_Nested_Map_KeyValue, len(ex.KeyValues))
	for i, kv := range ex.KeyValues {
		kvs[i] = &proto.Expression_Nested_Map_KeyValue{
			Key:   ExprToProto(kv.Key),
			Value: ExprToProto(kv.Value),
		}
	}
	return &proto.Expression{
		RexType: &proto.Expression_Nested_{
			Nested: &proto.Expression_Nested{
				Nullable:               ex.Nullable,
				TypeVariationReference: ex.TypeVariationRef,
				NestedType: &proto.Expression_Nested_Map_{
					Map: &proto.Expression_Nested_Map{KeyValues: kvs},
				},
			},
		},
	}
}

func structExprToProto(ex *expr.StructExpr) *proto.Expression {
	fields := make([]*proto.Expression, len(ex.Fields))
	for i, f := range ex.Fields {
		fields[i] = ExprToProto(f)
	}
	return &proto.Expression{
		RexType: &proto.Expression_Nested_{
			Nested: &proto.Expression_Nested{
				Nullable:               ex.Nullable,
				TypeVariationReference: ex.TypeVariationRef,
				NestedType: &proto.Expression_Nested_Struct_{
					Struct: &proto.Expression_Nested_Struct{Fields: fields},
				},
			},
		},
	}
}

func listExprToProto(ex *expr.ListExpr) *proto.Expression {
	vals := make([]*proto.Expression, len(ex.Values))
	for i, v := range ex.Values {
		vals[i] = ExprToProto(v)
	}
	return &proto.Expression{
		RexType: &proto.Expression_Nested_{
			Nested: &proto.Expression_Nested{
				Nullable:               ex.Nullable,
				TypeVariationReference: ex.TypeVariationRef,
				NestedType: &proto.Expression_Nested_List_{
					List: &proto.Expression_Nested_List{Values: vals},
				},
			},
		},
	}
}

// ExpressionReferenceToProto encodes an expression reference as its protobuf
// message.
func ExpressionReferenceToProto(er *expr.ExpressionReference) *proto.ExpressionReference {
	out := &proto.ExpressionReference{OutputNames: er.OutputNames}
	switch {
	case er.GetExpr() != nil:
		out.ExprType = &proto.ExpressionReference_Expression{
			Expression: ExprToProto(er.GetExpr()),
		}
	case er.GetMeasure() != nil:
		out.ExprType = &proto.ExpressionReference_Measure{
			Measure: AggregateFunctionToProto(er.GetMeasure()),
		}
	}
	return out
}

// ExtendedToProto encodes an extended expression as its protobuf message.
func ExtendedToProto(ex *expr.Extended) *proto.ExtendedExpression {
	urns, decls := ExtensionsToProto(*ex.Registry())
	refs := make([]*proto.ExpressionReference, len(ex.ReferredExpr))
	for i := range ex.ReferredExpr {
		refs[i] = ExpressionReferenceToProto(&ex.ReferredExpr[i])
	}

	return &proto.ExtendedExpression{
		Version:            VersionToProto(ex.Version),
		ExtensionUrns:      urns,
		Extensions:         decls,
		BaseSchema:         NamedStructToProto(ex.BaseSchema),
		AdvancedExtensions: advancedExtensionToProto(ex.AdvancedExts),
		ExpectedTypeUrls:   ex.ExpectedTypeURLs,
		ReferredExpr:       refs,
	}
}

// VirtualTableExpressionValueToProto encodes a virtual-table row of expressions.
func VirtualTableExpressionValueToProto(s expr.VirtualTableExpressionValue) *proto.Expression_Nested_Struct {
	fields := make([]*proto.Expression, len(s))
	for i, f := range s {
		fields[i] = ExprToProto(f)
	}
	return &proto.Expression_Nested_Struct{Fields: fields}
}

// FuncArgFromProto decodes a function argument from its protobuf message.
func FuncArgFromProto(e *proto.FunctionArgument, baseSchema *types.RecordType, reg expr.ExtensionRegistry) (types.FuncArg, error) {
	switch et := e.ArgType.(type) {
	case *proto.FunctionArgument_Enum:
		return types.Enum(et.Enum), nil
	case *proto.FunctionArgument_Type:
		return TypeFromProto(et.Type), nil
	case *proto.FunctionArgument_Value:
		return ExprFromProto(et.Value, baseSchema, reg)
	}
	return nil, substraitgo.ErrNotImplemented
}

// ExprFromProto decodes an expression from its protobuf message.
func ExprFromProto(e *proto.Expression, baseSchema *types.RecordType, reg expr.ExtensionRegistry) (expr.Expression, error) {
	if e == nil {
		return nil, fmt.Errorf("%w: protobuf Expression is nil", substraitgo.ErrInvalidExpr)
	}

	switch et := e.RexType.(type) {
	case *proto.Expression_Literal_:
		return LiteralFromProto(et.Literal), nil
	case *proto.Expression_Selection:
		return FieldReferenceFromProto(et.Selection, baseSchema, reg)
	case *proto.Expression_ScalarFunction_:
		var err error
		args := make([]types.FuncArg, len(et.ScalarFunction.Arguments))
		for i, a := range et.ScalarFunction.Arguments {
			if args[i], err = FuncArgFromProto(a, baseSchema, reg); err != nil {
				return nil, err
			}
		}

		if et.ScalarFunction.OutputType == nil {
			return nil, fmt.Errorf("%w: scalar function missing output type", substraitgo.ErrInvalidExpr)
		}

		id, ok := reg.DecodeFunc(et.ScalarFunction.FunctionReference)
		if !ok {
			return nil, substraitgo.ErrNotFound
		}

		decl, ok := reg.LookupScalarFunction(et.ScalarFunction.FunctionReference)
		if !ok {
			return expr.NewCustomScalarFunc(reg, extensions.NewScalarFuncVariant(id), TypeFromProto(et.ScalarFunction.OutputType), FunctionOptionsFromProto(et.ScalarFunction.Options), args...)
		}

		return expr.NewScalarFunctionFromParts(
			et.ScalarFunction.FunctionReference,
			decl,
			args,
			FunctionOptionsFromProto(et.ScalarFunction.Options),
			TypeFromProto(et.ScalarFunction.OutputType),
		), nil
	case *proto.Expression_WindowFunction_:
		var err error
		args := make([]types.FuncArg, len(et.WindowFunction.Arguments))
		for i, a := range et.WindowFunction.Arguments {
			if args[i], err = FuncArgFromProto(a, baseSchema, reg); err != nil {
				return nil, err
			}
		}

		parts := make([]expr.Expression, len(et.WindowFunction.Partitions))
		for i, p := range et.WindowFunction.Partitions {
			if parts[i], err = ExprFromProto(p, baseSchema, reg); err != nil {
				return nil, err
			}
		}

		sorts := make([]expr.SortField, len(et.WindowFunction.Sorts))
		for i, s := range et.WindowFunction.Sorts {
			if sorts[i], err = SortFieldFromProto(s, baseSchema, reg); err != nil {
				return nil, err
			}
		}

		if et.WindowFunction.OutputType == nil {
			return nil, fmt.Errorf("%w: window function missing output type", substraitgo.ErrInvalidExpr)
		}

		id, ok := reg.DecodeFunc(et.WindowFunction.FunctionReference)
		if !ok {
			return nil, substraitgo.ErrNotFound
		}
		decl, ok := reg.LookupWindowFunction(et.WindowFunction.FunctionReference)
		if !ok {
			fn, err := expr.NewCustomWindowFunc(reg, extensions.NewWindowFuncVariant(id), TypeFromProto(et.WindowFunction.OutputType),
				FunctionOptionsFromProto(et.WindowFunction.Options), types.AggregationInvocation(et.WindowFunction.Invocation), types.AggregationPhase(et.WindowFunction.Phase), args...)
			if err != nil {
				return nil, err
			}

			fn.Partitions = parts
			fn.Sorts = sorts
			fn.LowerBound = BoundFromProto(et.WindowFunction.LowerBound)
			fn.BoundsType = types.BoundsType(et.WindowFunction.BoundsType)
			fn.UpperBound = BoundFromProto(et.WindowFunction.UpperBound)
			return fn, nil
		}

		return expr.NewWindowFunctionFromParts(
			et.WindowFunction.FunctionReference,
			decl,
			args,
			FunctionOptionsFromProto(et.WindowFunction.Options),
			TypeFromProto(et.WindowFunction.OutputType),
			types.AggregationPhase(et.WindowFunction.Phase),
			types.AggregationInvocation(et.WindowFunction.Invocation),
			sorts,
			parts,
			types.BoundsType(et.WindowFunction.BoundsType),
			BoundFromProto(et.WindowFunction.LowerBound),
			BoundFromProto(et.WindowFunction.UpperBound),
		), nil
	case *proto.Expression_Enum_:
		return nil, fmt.Errorf("%w: deprecated", substraitgo.ErrNotImplemented)
	case *proto.Expression_Subquery_:
		return subqueryFromProto(et.Subquery, baseSchema, reg)
	case *proto.Expression_Cast_:
		if et.Cast.Type == nil {
			return nil, fmt.Errorf("%w: cast expression missing type", substraitgo.ErrInvalidExpr)
		}

		input, err := ExprFromProto(et.Cast.Input, baseSchema, reg)
		if err != nil {
			return nil, err
		}

		return &expr.Cast{
			Type:            TypeFromProto(et.Cast.Type),
			Input:           input,
			FailureBehavior: types.CastFailBehavior(et.Cast.FailureBehavior),
		}, nil
	case *proto.Expression_DynamicParameter:
		if et.DynamicParameter == nil {
			return nil, fmt.Errorf("%w: dynamic parameter is nil", substraitgo.ErrInvalidExpr)
		}
		return &expr.DynamicParameter{
			OutputType:         TypeFromProto(et.DynamicParameter.Type),
			ParameterReference: et.DynamicParameter.ParameterReference,
		}, nil
	case *proto.Expression_IfThen_:
		if et == nil || et.IfThen == nil || len(et.IfThen.Ifs) == 0 {
			return nil, fmt.Errorf("%w: if-then requires at least one clause", substraitgo.ErrInvalidExpr)
		}
		elseExpr, err := ExprFromProto(et.IfThen.Else, baseSchema, reg)
		if err != nil {
			return nil, err
		}
		if elseExpr == nil {
			return nil, fmt.Errorf("%w: could not decode if-then else expression", substraitgo.ErrInvalidExpr)
		}

		resultType := decodedConditionalType(elseExpr)
		ifs := make([]expr.IfThenPair, len(et.IfThen.Ifs))
		for i, clause := range et.IfThen.Ifs {
			if clause == nil {
				return nil, fmt.Errorf("%w: if-then clause %d is nil", substraitgo.ErrInvalidExpr, i)
			}
			ifs[i].If, err = ExprFromProto(clause.If, baseSchema, reg)
			if err != nil {
				return nil, err
			}

			ifs[i].Then, err = ExprFromProto(clause.Then, baseSchema, reg)
			if err != nil {
				return nil, err
			}
			if ifs[i].If == nil || ifs[i].Then == nil {
				return nil, fmt.Errorf("%w: could not decode if-then clause %d", substraitgo.ErrInvalidExpr, i)
			}
			resultType, err = checkConditionalResultType(resultType, decodedConditionalType(ifs[i].Then))
			if err != nil {
				return nil, fmt.Errorf("if-then clause %d: %w", i, err)
			}
		}

		return expr.NewIfThenFromParts(ifs, elseExpr), nil
	case *proto.Expression_SwitchExpression_:
		if et == nil || et.SwitchExpression == nil || len(et.SwitchExpression.Ifs) == 0 {
			return nil, fmt.Errorf("%w: switch requires at least one clause", substraitgo.ErrInvalidExpr)
		}
		matched, err := ExprFromProto(et.SwitchExpression.Match, baseSchema, reg)
		if err != nil {
			return nil, err
		}
		if matched == nil {
			return nil, fmt.Errorf("%w: could not decode switch match expression", substraitgo.ErrInvalidExpr)
		}

		elseExpr, err := ExprFromProto(et.SwitchExpression.Else, baseSchema, reg)
		if err != nil {
			return nil, err
		}
		if elseExpr == nil {
			return nil, fmt.Errorf("%w: could not decode switch else expression", substraitgo.ErrInvalidExpr)
		}

		matchType := decodedConditionalType(matched)
		if matchType != nil {
			matchType = matchType.WithNullability(types.NullabilityUnspecified)
		}
		resultType := decodedConditionalType(elseExpr)
		ifs := make([]struct {
			If   expr.Literal
			Then expr.Expression
		}, len(et.SwitchExpression.Ifs))
		for i, clause := range et.SwitchExpression.Ifs {
			if clause == nil || clause.If == nil {
				return nil, fmt.Errorf("%w: switch clause %d is missing its label", substraitgo.ErrInvalidExpr, i)
			}
			ifs[i].If = LiteralFromProto(clause.If)
			if ifs[i].If == nil {
				return nil, fmt.Errorf("%w: could not decode switch clause %d label", substraitgo.ErrInvalidExpr, i)
			}
			labelType := ifs[i].If.GetType().WithNullability(types.NullabilityUnspecified)
			if matchType == nil {
				matchType = labelType
			} else if !matchType.Equals(labelType) {
				return nil, fmt.Errorf("%w: switch clause %d: expected label type %s, got %s",
					substraitgo.ErrInvalidExpr, i, matchType, labelType)
			}
			ifs[i].Then, err = ExprFromProto(clause.Then, baseSchema, reg)
			if err != nil {
				return nil, err
			}
			if ifs[i].Then == nil {
				return nil, fmt.Errorf("%w: could not decode switch clause %d result", substraitgo.ErrInvalidExpr, i)
			}
			resultType, err = checkConditionalResultType(resultType, decodedConditionalType(ifs[i].Then))
			if err != nil {
				return nil, fmt.Errorf("switch clause %d: %w", i, err)
			}
		}
		return expr.NewSwitchExprFromParts(matched, ifs, elseExpr), nil
	case *proto.Expression_SingularOrList_:
		val, err := ExprFromProto(et.SingularOrList.Value, baseSchema, reg)
		if err != nil {
			return nil, err
		}

		opts := make([]expr.Expression, len(et.SingularOrList.Options))
		for i, o := range et.SingularOrList.Options {
			opts[i], err = ExprFromProto(o, baseSchema, reg)
			if err != nil {
				return nil, err
			}
		}

		return &expr.SingularOrList{
			Value:   val,
			Options: opts,
		}, nil
	case *proto.Expression_MultiOrList_:
		var err error
		val := make([]expr.Expression, len(et.MultiOrList.Value))
		for i, v := range et.MultiOrList.Value {
			val[i], err = ExprFromProto(v, baseSchema, reg)
			if err != nil {
				return nil, err
			}
		}

		options := make([][]expr.Expression, len(et.MultiOrList.Options))
		for i, opts := range et.MultiOrList.Options {
			options[i] = make([]expr.Expression, len(opts.Fields))
			for j, o := range opts.Fields {
				options[i][j], err = ExprFromProto(o, baseSchema, reg)
				if err != nil {
					return nil, err
				}
			}
		}

		return &expr.MultiOrList{
			Value:   val,
			Options: options,
		}, nil
	case *proto.Expression_Nested_:
		var err error
		nullable, typevar := et.Nested.Nullable, et.Nested.TypeVariationReference

		switch n := et.Nested.NestedType.(type) {
		case *proto.Expression_Nested_Map_:
			if len(n.Map.KeyValues) == 0 {
				return nil, fmt.Errorf("%w: use an empty map literal instead of NestedExpr map to preserve type info",
					substraitgo.ErrInvalidExpr)
			}

			keyValues := make([]struct{ Key, Value expr.Expression }, len(n.Map.KeyValues))
			for i, kv := range n.Map.KeyValues {
				keyValues[i].Key, err = ExprFromProto(kv.Key, baseSchema, reg)
				if err != nil {
					return nil, err
				}

				keyValues[i].Value, err = ExprFromProto(kv.Value, baseSchema, reg)
				if err != nil {
					return nil, err
				}
			}

			return &expr.MapExpr{
				Nullable:         nullable,
				TypeVariationRef: typevar,
				KeyValues:        keyValues,
			}, nil
		case *proto.Expression_Nested_Struct_:
			fields := make([]expr.Expression, len(n.Struct.Fields))
			for i, f := range n.Struct.Fields {
				fields[i], err = ExprFromProto(f, baseSchema, reg)
				if err != nil {
					return nil, err
				}
			}

			return &expr.StructExpr{
				Nullable:         nullable,
				TypeVariationRef: typevar,
				Fields:           fields,
			}, nil
		case *proto.Expression_Nested_List_:
			if len(n.List.Values) == 0 {
				return nil, fmt.Errorf("%w: use an empty list literal to preserve type info instead of nested expression",
					substraitgo.ErrInvalidExpr)
			}

			values := make([]expr.Expression, len(n.List.Values))
			for i, v := range n.List.Values {
				values[i], err = ExprFromProto(v, baseSchema, reg)
				if err != nil {
					return nil, err
				}
			}

			return &expr.ListExpr{
				Nullable:         nullable,
				TypeVariationRef: typevar,
				Values:           values,
			}, nil
		default:
			return nil, fmt.Errorf("%w: nested expression: %s",
				substraitgo.ErrInvalidExpr, n)
		}
	case *proto.Expression_Lambda_:
		if et.Lambda.Parameters == nil {
			return nil, fmt.Errorf("%w: lambda parameters cannot be nil", substraitgo.ErrInvalidExpr)
		}
		if et.Lambda.Body == nil {
			return nil, fmt.Errorf("%w: lambda body cannot be nil", substraitgo.ErrInvalidExpr)
		}

		paramTypes := make([]types.Type, len(et.Lambda.Parameters.Types))
		for i, pt := range et.Lambda.Parameters.Types {
			paramTypes[i] = TypeFromProto(pt)
		}
		params := &types.StructType{
			Types:            paramTypes,
			TypeVariationRef: et.Lambda.Parameters.TypeVariationReference,
			Nullability:      types.Nullability(et.Lambda.Parameters.Nullability),
		}

		if params.Nullability != types.NullabilityRequired {
			return nil, fmt.Errorf("%w: lambda parameters struct must have NULLABILITY_REQUIRED", substraitgo.ErrInvalidExpr)
		}

		body, err := ExprFromProto(et.Lambda.Body, baseSchema, reg)
		if err != nil {
			return nil, err
		}

		// TODO (#189): add validation and type resolution for lambda parameter references
		return &expr.Lambda{Parameters: params, Body: body}, nil
	}
	return nil, fmt.Errorf("%w: ExprFromProto: %s", substraitgo.ErrNotImplemented, e)
}

// decodedConditionalType returns a complete type constraint when available.
// Scoped references may leave a type or one of its components unresolved.
func decodedConditionalType(e expr.Expression) types.Type {
	switch value := e.(type) {
	case *expr.IfThen:
		if t := decodedConditionalType(value.Else()); t != nil {
			return t
		}
		for i := 0; i < value.NIfs(); i++ {
			if t := decodedConditionalType(value.IfPair(i).Then); t != nil {
				return t
			}
		}
	case *expr.SwitchExpr:
		// In core v9.0.0, SwitchExpr.GetType assumes every result has a known type.
		if t := decodedConditionalType(value.Else()); t != nil {
			return t
		}
		for i := 0; i < value.NCases(); i++ {
			if t := decodedConditionalType(value.Case(i).Then); t != nil {
				return t
			}
		}
	case *expr.StructExpr:
		fields := make([]types.Type, len(value.Fields))
		for i, field := range value.Fields {
			fields[i] = decodedConditionalType(field)
			if fields[i] == nil {
				return nil
			}
		}
		return &types.StructType{
			Nullability:      nestedNullability(value),
			TypeVariationRef: value.TypeVariation(),
			Types:            fields,
		}
	case *expr.ListExpr:
		if t := decodedConditionalType(value.Values[0]); t != nil {
			return &types.ListType{
				Nullability:      nestedNullability(value),
				TypeVariationRef: value.TypeVariation(),
				Type:             t,
			}
		}
	case *expr.MapExpr:
		first := value.KeyValues[0]
		keyType, valueType := decodedConditionalType(first.Key), decodedConditionalType(first.Value)
		if keyType != nil && valueType != nil {
			return &types.MapType{
				Nullability:      nestedNullability(value),
				TypeVariationRef: value.TypeVariation(),
				Key:              keyType,
				Value:            valueType,
			}
		}
	case *expr.Lambda:
		if result := decodedConditionalType(value.Body); result != nil {
			t := &types.FuncType{
				Nullability:    types.NullabilityRequired,
				ParameterTypes: value.Parameters.Types,
				ReturnType:     result,
			}
			if isCompleteType(t) {
				return t
			}
		}
	default:
		if e != nil {
			if t := e.GetType(); isCompleteType(t) {
				return t
			}
		}
	}
	return nil
}

func nestedNullability(e expr.NestedExpr) types.Nullability {
	if e.IsNullable() {
		return types.NullabilityNullable
	}
	return types.NullabilityRequired
}

func isCompleteType(t types.Type) bool {
	if t == nil {
		return false
	}
	for _, param := range t.GetParameters() {
		switch p := param.(type) {
		case nil:
			return false
		case types.Type:
			if !isCompleteType(p) {
				return false
			}
		case *types.DataTypeParameter:
			if !isCompleteType(p.Type) {
				return false
			}
		}
	}
	return true
}

func checkConditionalResultType(expected, actual types.Type) (types.Type, error) {
	if expected == nil {
		return actual, nil
	}
	if actual != nil && !expected.Equals(actual) {
		return nil, fmt.Errorf("%w: expected result type %s, got %s", substraitgo.ErrInvalidExpr, expected, actual)
	}
	return expected, nil
}

// ExtendedFromProto decodes an extended expression from its protobuf message.
func ExtendedFromProto(ex *proto.ExtendedExpression, c *extensions.Collection) (*expr.Extended, error) {
	extSet, err := GetExtensionSet(ex, c)
	if err != nil {
		return nil, err
	}
	var (
		base = NamedStructFromProto(ex.BaseSchema)
		reg  = expr.NewExtensionRegistry(extSet, c)
		refs = make([]expr.ExpressionReference, len(ex.ReferredExpr))
	)

	for i, r := range ex.ReferredExpr {
		refs[i].OutputNames = r.OutputNames
		switch et := r.ExprType.(type) {
		case *proto.ExpressionReference_Expression:
			thisType := types.NewRecordTypeFromStruct(base.Struct)
			e, err := ExprFromProto(et.Expression, thisType, reg)
			if err != nil {
				return nil, err
			}
			refs[i].SetExpr(e)
		case *proto.ExpressionReference_Measure:
			thisType := types.NewRecordTypeFromStruct(base.Struct)
			agg, err := AggregateFunctionFromProto(et.Measure, thisType, reg)
			if err != nil {
				return nil, err
			}
			refs[i].SetMeasure(agg)
		}
	}

	return expr.NewExtendedFromParts(
		VersionFromProto(ex.Version),
		extSet,
		refs,
		base,
		advancedExtensionFromProto(ex.AdvancedExtensions),
		ex.ExpectedTypeUrls,
		reg,
	), nil
}
