// SPDX-License-Identifier: Apache-2.0

package substraitproto_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/substrait-io/substrait-go/encoding/substraitproto"
	substraitgo "github.com/substrait-io/substrait-go/v10"
	"github.com/substrait-io/substrait-go/v10/expr"
	"github.com/substrait-io/substrait-go/v10/extensions"
	"github.com/substrait-io/substrait-go/v10/plan"
	"github.com/substrait-io/substrait-go/v10/types"
	substraitpb "github.com/substrait-io/substrait-protobuf/go/substraitpb"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

const testTableFunctionsURN = "extension:test:table_functions"

const testTableFunctionsYAML = `---
urn: extension:test:table_functions
table_functions:
  - name: zero_args
    impls:
      - args: []
        schema: struct<i64>
  - name: with_enum_and_options
    impls:
      - args:
          - name: mode
            options: [STRICT, LENIENT]
          - name: count
            value: i64
        options:
          overflow:
            values: [SILENT, ERROR]
        schema: struct<string?, i64>
  - name: with_type_arg
    impls:
      - args:
          - name: target_type
            type: any
          - name: count
            value: i64
        schema: struct<string?, i64>
  - name: generate_pairs
    impls:
      - args:
          - value: i64
        schema: struct<i64, i64>
`

func newTestTableFunctionCollection(t *testing.T) *extensions.Collection {
	t.Helper()
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(testTableFunctionsYAML)))
	return &c
}

func i64Lit(v int64) expr.Literal {
	return expr.NewPrimitiveLiteral(v, false)
}

func TestTableFunctionPlanRoundTrip(t *testing.T) {
	c := extensions.GetDefaultCollectionWithNoError()
	b := plan.NewBuilder(c)

	series, err := b.TableFn(
		extensions.SubstraitDefaultURNPrefix+"functions_table",
		"generate_series", nil, nil,
		i64Lit(1), i64Lit(10), i64Lit(2),
	)
	require.NoError(t, err)

	rel, err := b.TableFunction(series)
	require.NoError(t, err)

	p, err := b.Plan(rel, []string{"value"})
	require.NoError(t, err)

	encoded, err := substraitproto.PlanToProto(p)
	require.NoError(t, err)

	// Binary round-trip.
	wireBytes, err := proto.Marshal(encoded)
	require.NoError(t, err)
	var fromBinary substraitpb.Plan
	require.NoError(t, proto.Unmarshal(wireBytes, &fromBinary))

	decoded, err := substraitproto.PlanFromProto(&fromBinary, c)
	require.NoError(t, err)

	reencoded, err := substraitproto.PlanToProto(decoded)
	require.NoError(t, err)
	assert.Truef(t, proto.Equal(encoded, reencoded),
		"expected:\n%s\ngot:\n%s", protojson.Format(encoded), protojson.Format(reencoded))

	// JSON round-trip.
	wireJSON, err := protojson.Marshal(encoded)
	require.NoError(t, err)
	var fromJSON substraitpb.Plan
	require.NoError(t, protojson.Unmarshal(wireJSON, &fromJSON))

	decodedFromJSON, err := substraitproto.PlanFromProto(&fromJSON, c)
	require.NoError(t, err)

	roots := decodedFromJSON.GetRoots()
	require.Len(t, roots, 1)
	assert.Equal(t, []string{"value"}, roots[0].Names())

	decodedRel, ok := roots[0].Input().(*plan.TableFunctionRel)
	require.True(t, ok)
	assert.True(t, series.Equals(decodedRel.Function()))
	assert.Equal(t, rel.RecordType(), decodedRel.RecordType())
}

func TestTableFunctionEnumAndOptionsRoundTrip(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	b := plan.NewBuilder(c)

	opts := []*types.FunctionOption{
		{Name: "overflow", Preference: []string{"ERROR", "SILENT"}},
	}
	fn, err := b.TableFn(
		testTableFunctionsURN,
		"with_enum_and_options",
		nil,
		opts,
		types.Enum("STRICT"),
		i64Lit(5),
	)
	require.NoError(t, err)

	rel, err := b.TableFunction(fn)
	require.NoError(t, err)

	p, err := b.Plan(rel, []string{"label", "n"})
	require.NoError(t, err)

	encoded, err := substraitproto.PlanToProto(p)
	require.NoError(t, err)

	decoded, err := substraitproto.PlanFromProto(encoded, c)
	require.NoError(t, err)

	decodedRel, ok := decoded.GetRoots()[0].Input().(*plan.TableFunctionRel)
	require.True(t, ok)
	assert.True(t, fn.Equals(decodedRel.Function()))
	assert.Equal(t, opts, decodedRel.Function().GetOptions())

	reencoded, err := substraitproto.PlanToProto(decoded)
	require.NoError(t, err)
	assert.True(t, proto.Equal(encoded, reencoded))
}

func TestTableFunctionTypeArgRoundTrip(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	reg := expr.NewEmptyExtensionRegistry(c)

	decl, ok := c.GetTableFunc(extensions.FunctionID{
		URN:  testTableFunctionsURN,
		Name: "with_type_arg:type_i64",
	})
	require.True(t, ok)

	schema := &types.StructType{
		Nullability: types.NullabilityRequired,
		Types: []types.Type{
			&types.StringType{Nullability: types.NullabilityNullable},
			&types.Int64Type{Nullability: types.NullabilityRequired},
		},
	}
	fn := expr.NewTableFunctionFromParts(
		reg.GetFuncAnchor(decl.ID()),
		decl,
		[]types.FuncArg{
			&types.StringType{Nullability: types.NullabilityNullable},
			i64Lit(5),
		},
		nil,
		schema,
	)

	encoded := substraitproto.TableFunctionToProto(fn)
	decoded, err := substraitproto.TableFunctionFromProto(encoded, nil, reg)
	require.NoError(t, err)
	assert.True(t, fn.Equals(decoded))
	assert.True(t, proto.Equal(encoded, substraitproto.TableFunctionToProto(decoded)))
}

func TestTableFunctionZeroArgsRoundTrip(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	b := plan.NewBuilder(c)

	fn, err := b.TableFn(testTableFunctionsURN, "zero_args", nil, nil)
	require.NoError(t, err)

	rel, err := b.TableFunction(fn)
	require.NoError(t, err)

	p, err := b.Plan(rel, []string{"id"})
	require.NoError(t, err)

	encoded, err := substraitproto.PlanToProto(p)
	require.NoError(t, err)

	decoded, err := substraitproto.PlanFromProto(encoded, c)
	require.NoError(t, err)

	decodedRel, ok := decoded.GetRoots()[0].Input().(*plan.TableFunctionRel)
	require.True(t, ok)
	assert.Equal(t, 0, decodedRel.Function().NArgs())
	assert.True(t, fn.Equals(decodedRel.Function()))
}

func TestTableFunctionOuterReferenceArgRoundTrip(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	reg := expr.NewEmptyExtensionRegistry(c)
	outerRef := expr.NewFieldReference(
		expr.OuterReference(1),
		&expr.StructFieldRef{Field: 0},
		&types.Int64Type{Nullability: types.NullabilityRequired},
	)

	fn, err := expr.NewTableFunc(
		reg,
		extensions.FunctionID{URN: testTableFunctionsURN, Name: "generate_pairs"},
		nil, nil, outerRef,
	)
	require.NoError(t, err)

	rel := plan.NewTableFunctionRel(fn, plan.RelCommon{}, nil)
	encoded := substraitproto.RelToProto(rel)

	decoded, err := substraitproto.RelFromProto(encoded, reg)
	require.NoError(t, err)

	decodedRel, ok := decoded.(*plan.TableFunctionRel)
	require.True(t, ok)
	assert.True(t, proto.Equal(encoded, substraitproto.RelToProto(decodedRel)))

	decodedArg, ok := decodedRel.Function().Arg(0).(*expr.FieldReference)
	require.True(t, ok)
	assert.Equal(t, expr.OuterReference(1), decodedArg.Root)
}

func TestTableFunctionRelCommonAndExtensionsRoundTrip(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	b := plan.NewBuilder(c)

	fn, err := b.TableFn(testTableFunctionsURN, "generate_pairs", nil, nil, i64Lit(3))
	require.NoError(t, err)

	detail, err := anypb.New(wrapperspb.String("table-func-ext"))
	require.NoError(t, err)
	advExt := &extensions.AdvancedExtension{
		Enhancement: (*extensions.Enhancement)(detail),
	}
	hint := &plan.Hint{
		Alias: "pairs",
		Stats: &plan.Stats{RowCount: 3, RecordSize: 16},
	}

	rel := plan.NewTableFunctionRel(fn, plan.NewRelCommon(hint, []int32{1}, nil), advExt)
	p, err := b.Plan(rel, []string{"second"})
	require.NoError(t, err)

	encoded, err := substraitproto.PlanToProto(p)
	require.NoError(t, err)

	decoded, err := substraitproto.PlanFromProto(encoded, c)
	require.NoError(t, err)

	decodedRel, ok := decoded.GetRoots()[0].Input().(*plan.TableFunctionRel)
	require.True(t, ok)
	assert.Equal(t, []int32{1}, decodedRel.OutputMapping())
	assert.Equal(t, hint, decodedRel.Hint())
	require.NotNil(t, decodedRel.GetAdvancedExtension())
	assert.True(t, proto.Equal(
		(*anypb.Any)(advExt.Enhancement),
		(*anypb.Any)(decodedRel.GetAdvancedExtension().Enhancement),
	))

	reencoded, err := substraitproto.PlanToProto(decoded)
	require.NoError(t, err)
	assert.True(t, proto.Equal(encoded, reencoded))
}

func TestTableFunctionRelFromProtoWithoutCommon(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	reg := expr.NewEmptyExtensionRegistry(c)

	fn, err := expr.NewTableFunc(
		reg,
		extensions.FunctionID{URN: testTableFunctionsURN, Name: "zero_args"},
		nil, nil,
	)
	require.NoError(t, err)

	protoRel := &substraitpb.Rel{
		RelType: &substraitpb.Rel_TableFunction{
			TableFunction: &substraitpb.TableFunctionRel{
				Function: substraitproto.TableFunctionToProto(fn),
			},
		},
	}

	decoded, err := substraitproto.RelFromProto(protoRel, reg)
	require.NoError(t, err)

	decodedRel, ok := decoded.(*plan.TableFunctionRel)
	require.True(t, ok)
	assert.Nil(t, decodedRel.OutputMapping())
	assert.Nil(t, decodedRel.Hint())
	assert.True(t, fn.Equals(decodedRel.Function()))
}

func TestTableFunctionWithDownstreamFilterRoundTrip(t *testing.T) {
	c := extensions.GetDefaultCollectionWithNoError()
	b := plan.NewBuilder(c)

	series, err := b.TableFn(
		extensions.SubstraitDefaultURNPrefix+"functions_table",
		"generate_series", nil, nil,
		i64Lit(1), i64Lit(10), i64Lit(1),
	)
	require.NoError(t, err)

	tfRel, err := b.TableFunction(series)
	require.NoError(t, err)

	colRef, err := b.RootFieldRef(tfRel, 0)
	require.NoError(t, err)

	cond, err := b.ScalarFn(
		extensions.SubstraitDefaultURNPrefix+"functions_comparison",
		"gt", nil, colRef, i64Lit(5),
	)
	require.NoError(t, err)

	filtered, err := b.Filter(tfRel, cond)
	require.NoError(t, err)

	p, err := b.Plan(filtered, []string{"value"})
	require.NoError(t, err)

	encoded, err := substraitproto.PlanToProto(p)
	require.NoError(t, err)

	decoded, err := substraitproto.PlanFromProto(encoded, c)
	require.NoError(t, err)

	reencoded, err := substraitproto.PlanToProto(decoded)
	require.NoError(t, err)
	assert.True(t, proto.Equal(encoded, reencoded))
}

func TestTableFunctionPlanWithParameterBindingsRoundTrip(t *testing.T) {
	c := extensions.GetDefaultCollectionWithNoError()
	b := plan.NewBuilder(c)

	stopParam := &expr.DynamicParameter{
		OutputType:         &types.Int64Type{Nullability: types.NullabilityRequired},
		ParameterReference: 1,
	}

	series, err := b.TableFn(
		extensions.SubstraitDefaultURNPrefix+"functions_table",
		"generate_series", nil, nil,
		i64Lit(1), stopParam, i64Lit(1),
	)
	require.NoError(t, err)

	tfRel, err := b.TableFunction(series)
	require.NoError(t, err)

	p, err := b.PlanWithBindings(tfRel, []string{"value"}, nil, []plan.DynamicParameterBinding{
		{ParameterAnchor: 1, Value: i64Lit(100)},
	})
	require.NoError(t, err)

	encoded, err := substraitproto.PlanToProto(p)
	require.NoError(t, err)

	decoded, err := substraitproto.PlanFromProto(encoded, c)
	require.NoError(t, err)

	reencoded, err := substraitproto.PlanToProto(decoded)
	require.NoError(t, err)
	assert.True(t, proto.Equal(encoded, reencoded))
}

func TestTableFunctionUnregisteredVariantRoundTrip(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	reg := expr.NewEmptyExtensionRegistry(c)

	customID := extensions.FunctionID{URN: testTableFunctionsURN, Name: "custom_tf:i64"}
	anchor := reg.GetFuncAnchor(customID)
	schema := &types.StructType{
		Nullability:      types.NullabilityRequired,
		TypeVariationRef: 7,
		Types:            []types.Type{&types.Int64Type{Nullability: types.NullabilityRequired}},
	}
	opts := []*types.FunctionOption{{Name: "mode", Preference: []string{"fast"}}}

	customFn, err := expr.NewCustomTableFunc(
		reg,
		extensions.NewTableFuncVariant(customID),
		schema,
		opts,
		i64Lit(42),
	)
	require.NoError(t, err)

	encoded := substraitproto.TableFunctionToProto(customFn)
	decoded, err := substraitproto.TableFunctionFromProto(encoded, nil, reg)
	require.NoError(t, err)

	assert.Equal(t, anchor, decoded.FuncRef())
	assert.Equal(t, "custom_tf", decoded.Name())
	assert.Equal(t, uint32(7), decoded.Schema().TypeVariationRef)
	assert.True(t, customFn.Equals(decoded))
}

func TestTableFunctionToProtoNilInputs(t *testing.T) {
	assert.Nil(t, substraitproto.TableFunctionToProto(nil))

	withoutSchema := expr.NewTableFunctionFromParts(1, nil, nil, nil, nil)
	encoded := substraitproto.TableFunctionToProto(withoutSchema)
	require.NotNil(t, encoded)
	assert.Equal(t, uint32(1), encoded.FunctionReference)
	assert.Nil(t, encoded.Schema)
}

func TestTableFunctionFromProtoErrors(t *testing.T) {
	c := newTestTableFunctionCollection(t)
	reg := expr.NewEmptyExtensionRegistry(c)
	anchor := reg.GetFuncAnchor(extensions.FunctionID{
		URN:  testTableFunctionsURN,
		Name: "zero_args:",
	})

	validSchema := &substraitpb.Type_Struct{
		Nullability: substraitpb.Type_NULLABILITY_REQUIRED,
		Types: []*substraitpb.Type{
			{Kind: &substraitpb.Type_I64_{I64: &substraitpb.Type_I64{
				Nullability: substraitpb.Type_NULLABILITY_REQUIRED,
			}}},
		},
	}

	tests := []struct {
		name    string
		input   *substraitpb.TableFunction
		wantErr error
	}{
		{
			name:    "nil table function",
			input:   nil,
			wantErr: substraitgo.ErrInvalidExpr,
		},
		{
			name: "missing schema",
			input: &substraitpb.TableFunction{
				FunctionReference: anchor,
			},
			wantErr: substraitgo.ErrInvalidExpr,
		},
		{
			name: "nullable schema",
			input: &substraitpb.TableFunction{
				FunctionReference: anchor,
				Schema: &substraitpb.Type_Struct{
					Nullability: substraitpb.Type_NULLABILITY_NULLABLE,
					Types:       validSchema.Types,
				},
			},
			wantErr: substraitgo.ErrInvalidType,
		},
		{
			name: "unspecified schema nullability",
			input: &substraitpb.TableFunction{
				FunctionReference: anchor,
				Schema: &substraitpb.Type_Struct{
					Nullability: substraitpb.Type_NULLABILITY_UNSPECIFIED,
					Types:       validSchema.Types,
				},
			},
			wantErr: substraitgo.ErrInvalidType,
		},
		{
			name: "nil schema field",
			input: &substraitpb.TableFunction{
				FunctionReference: anchor,
				Schema: &substraitpb.Type_Struct{
					Nullability: substraitpb.Type_NULLABILITY_REQUIRED,
					Types:       []*substraitpb.Type{nil},
				},
			},
			wantErr: substraitgo.ErrInvalidType,
		},
		{
			name: "empty schema field kind",
			input: &substraitpb.TableFunction{
				FunctionReference: anchor,
				Schema: &substraitpb.Type_Struct{
					Nullability: substraitpb.Type_NULLABILITY_REQUIRED,
					Types:       []*substraitpb.Type{{}},
				},
			},
			wantErr: substraitgo.ErrInvalidType,
		},
		{
			name: "nil argument",
			input: &substraitpb.TableFunction{
				FunctionReference: anchor,
				Arguments:         []*substraitpb.FunctionArgument{nil},
				Schema:            validSchema,
			},
			wantErr: substraitgo.ErrInvalidExpr,
		},
		{
			name: "invalid argument value",
			input: &substraitpb.TableFunction{
				FunctionReference: anchor,
				Arguments: []*substraitpb.FunctionArgument{
					{ArgType: &substraitpb.FunctionArgument_Value{Value: nil}},
				},
				Schema: validSchema,
			},
			wantErr: substraitgo.ErrInvalidExpr,
		},
		{
			name: "unknown function reference",
			input: &substraitpb.TableFunction{
				FunctionReference: 9999,
				Schema:            validSchema,
			},
			wantErr: substraitgo.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := substraitproto.TableFunctionFromProto(tc.input, nil, reg)
			require.Error(t, err)
			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestTableFunctionRelFromProtoErrors(t *testing.T) {
	reg := expr.NewEmptyExtensionRegistry(newTestTableFunctionCollection(t))

	tests := []struct {
		name    string
		rel     *substraitpb.Rel
		wantErr error
	}{
		{
			name:    "nil TableFunctionRel payload",
			rel:     &substraitpb.Rel{RelType: &substraitpb.Rel_TableFunction{}},
			wantErr: substraitgo.ErrInvalidRel,
		},
		{
			name: "missing function",
			rel: &substraitpb.Rel{
				RelType: &substraitpb.Rel_TableFunction{
					TableFunction: &substraitpb.TableFunctionRel{},
				},
			},
			wantErr: substraitgo.ErrInvalidRel,
		},
		{
			name: "invalid function",
			rel: &substraitpb.Rel{
				RelType: &substraitpb.Rel_TableFunction{
					TableFunction: &substraitpb.TableFunctionRel{
						Function: &substraitpb.TableFunction{},
					},
				},
			},
			wantErr: substraitgo.ErrInvalidExpr,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := substraitproto.RelFromProto(tc.rel, reg)
			require.Error(t, err)
			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}
