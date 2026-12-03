// SPDX-License-Identifier: Apache-2.0

package extensions_test

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	substraitgo "github.com/substrait-io/substrait-go/v10"
	"github.com/substrait-io/substrait-go/v10/extensions"
	"github.com/substrait-io/substrait-go/v10/types"
	"github.com/substrait-io/substrait-go/v10/types/parser"
)

const tableFunctionsURN = "extension:test:table_functions"

const tableFunctionsYAML = `%YAML 1.2
---
urn: extension:test:table_functions
table_functions:
  - name: generate_series
    description: Generates a series of integer values from start to stop.
    metadata:
      origin: functions_table.yaml
    impls:
      - args:
          - name: start
            value: i64
          - name: stop
            value: i64
          - name: step
            value: i64
        schema: struct<i64>
      - args:
          - name: start
            value: i32
          - name: stop
            value: i32
          - name: step
            value: i32
        schema: struct<i32>
  - name: repeat_value
    impls:
      - args:
          - name: value
            value: any1
          - name: count
            value: i64
        schema: struct<any1>
  - name: parse_records
    impls:
      - args:
          - name: payload
            value: string
  - name: split_rows
    impls:
      - args:
          - name: separator
            value: string
          - name: input
            value: string
        options:
          empty:
            values: [KEEP, DROP]
        variadic:
          min: 1
        schema: struct<string>
`

func loadTableFunctions(t *testing.T) *extensions.Collection {
	t.Helper()
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(tableFunctionsYAML)))
	return &c
}

func tableFunctionID(name string) extensions.FunctionID {
	return extensions.FunctionID{URN: tableFunctionsURN, Name: name}
}

func TestLoadTableFunctionPreservesDeclaration(t *testing.T) {
	c := loadTableFunctions(t)

	series, ok := c.GetTableFunc(tableFunctionID("generate_series:i64_i64_i64"))
	require.True(t, ok)

	assert.Equal(t, "Generates a series of integer values from start to stop.", series.Description())
	assert.Equal(t, map[string]any{"origin": "functions_table.yaml"}, series.Metadata())
	require.Len(t, series.Args(), 3)
	assert.Equal(t, "step", series.Args()[2].(extensions.ValueArg).Name)
}

func TestLoadTableFunctionRegistersOverloads(t *testing.T) {
	c := loadTableFunctions(t)

	tests := []struct {
		name   string
		schema string
	}{
		{name: "generate_series:i64_i64_i64", schema: "struct<i64>"},
		{name: "generate_series:i32_i32_i32", schema: "struct<i32>"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			function, ok := c.GetTableFunc(tableFunctionID(tc.name))
			require.True(t, ok)
			assert.Equal(t, tc.schema, function.Schema().String())
		})
	}
}

func TestGetAllTableFunctions(t *testing.T) {
	c := loadTableFunctions(t)

	assert.Len(t, c.GetAllTableFunctions(), 5)
}

func TestGetTableFunctionRequiresCompoundNameForOverloads(t *testing.T) {
	c := loadTableFunctions(t)

	_, ok := c.GetTableFunc(tableFunctionID("generate_series"))

	assert.False(t, ok)
}

func TestGetTableFunctionBySimpleName(t *testing.T) {
	c := loadTableFunctions(t)

	function, ok := c.GetTableFunc(tableFunctionID("parse_records"))

	require.True(t, ok)
	assert.Equal(t, "parse_records:str", function.CompoundName())
}

func TestLoadTableFunctionWithoutSchema(t *testing.T) {
	c := loadTableFunctions(t)

	function, ok := c.GetTableFunc(tableFunctionID("parse_records:str"))

	require.True(t, ok)
	assert.Nil(t, function.Schema())
}

func TestTableFunctionFixedArgumentCounts(t *testing.T) {
	c := loadTableFunctions(t)

	function, ok := c.GetTableFunc(tableFunctionID("generate_series:i64_i64_i64"))
	require.True(t, ok)

	assert.Nil(t, function.Variadic())
	assert.Equal(t, 3, function.MinArgumentCount())
	assert.Equal(t, 3, function.MaxArgumentCount())
}

func TestLoadTableFunctionVariadicOptions(t *testing.T) {
	c := loadTableFunctions(t)

	function, ok := c.GetTableFunc(tableFunctionID("split_rows:str_str"))
	require.True(t, ok)

	require.NotNil(t, function.Variadic())
	assert.Equal(t, extensions.ConsistentParams, function.Variadic().ParameterConsistency)
	assert.Equal(t, []string{"KEEP", "DROP"}, function.Options()["empty"].Values)
	assert.Equal(t, 2, function.MinArgumentCount())
	assert.Equal(t, math.MaxInt, function.MaxArgumentCount())
}

func TestTableFunctionIsSeparateFromScalarFunctions(t *testing.T) {
	c := loadTableFunctions(t)

	_, ok := c.GetScalarFunc(tableFunctionID("generate_series:i64_i64_i64"))

	assert.False(t, ok)
}

func TestLoadTableFunctionDoesNotClobberScalarSimpleName(t *testing.T) {
	const yaml = `---
urn: extension:test:shared_names
scalar_functions:
  - name: foo
    impls:
      - args:
          - value: i64
        return: i64
table_functions:
  - name: foo
    impls:
      - args:
          - value: string
        schema: struct<string>
`
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(yaml)))

	id := extensions.FunctionID{URN: "extension:test:shared_names", Name: "foo"}

	scalarFn, ok := c.GetScalarFunc(id)
	require.True(t, ok)
	assert.Equal(t, "foo:i64", scalarFn.CompoundName())

	tableFn, ok := c.GetTableFunc(id)
	require.True(t, ok)
	assert.Equal(t, "foo:str", tableFn.CompoundName())
}

func TestSetLookupTableFunction(t *testing.T) {
	c := loadTableFunctions(t)
	s := extensions.NewSet()
	id := tableFunctionID("generate_series:i64_i64_i64")
	anchor := s.GetFuncAnchor(id)

	fn, ok := s.LookupTableFunction(anchor, c)
	require.True(t, ok)
	assert.Equal(t, id, fn.ID())
}

func TestSetLookupTableFunctionUnknownAnchor(t *testing.T) {
	c := loadTableFunctions(t)
	s := extensions.NewSet()

	fn, ok := s.LookupTableFunction(999, c)

	assert.False(t, ok)
	assert.Nil(t, fn)
}

func TestTableFunctionResolveType(t *testing.T) {
	c := loadTableFunctions(t)
	reg := extensions.NewSet()
	i64 := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullableI64 := &types.Int64Type{Nullability: types.NullabilityNullable}
	str := &types.StringType{Nullability: types.NullabilityRequired}

	tests := []struct {
		name     string
		fnName   string
		args     []types.Type
		expected *types.StructType
	}{
		{
			name:     "fixed schema",
			fnName:   "generate_series:i64_i64_i64",
			args:     []types.Type{i64, i64, i64},
			expected: &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{i64}},
		},
		{
			name:     "nullable input keeps declared output nullability",
			fnName:   "generate_series:i64_i64_i64",
			args:     []types.Type{nullableI64, i64, i64},
			expected: &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{i64}},
		},
		{
			name:     "parameterized any1 schema",
			fnName:   "repeat_value",
			args:     []types.Type{str, i64},
			expected: &types.StructType{Nullability: types.NullabilityRequired, Types: []types.Type{str}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn, ok := c.GetTableFunc(tableFunctionID(tc.fnName))
			require.True(t, ok)
			schema, err := fn.ResolveType(tc.args, reg)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, schema)
		})
	}
}

func TestTableFunctionResolveTypeWithoutSchema(t *testing.T) {
	c := loadTableFunctions(t)
	parse, ok := c.GetTableFunc(tableFunctionID("parse_records"))
	require.True(t, ok)

	_, err := parse.ResolveType([]types.Type{&types.StringType{Nullability: types.NullabilityRequired}}, extensions.NewSet())
	assert.ErrorIs(t, err, substraitgo.ErrInvalidType)
	assert.ErrorContains(t, err, "parse_records:str does not declare a schema")
}

func TestLoadTableFunctionWithMultilineDerivation(t *testing.T) {
	const yaml = `---
urn: extension:test:derived_table_function
table_functions:
  - name: padded
    impls:
      - args:
          - value: i64
        schema: |-
          width = 10
          struct<varchar<width>>
`
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(yaml)))

	fn, ok := c.GetTableFunc(extensions.FunctionID{URN: "extension:test:derived_table_function", Name: "padded"})
	require.True(t, ok)
	assert.Equal(t, "width = 10\nstruct<varchar<width>>", fn.Schema().String())
}

func TestTableFunctionResolveTypePopulatesNestedUDTAnchors(t *testing.T) {
	const urn = "extension:test:table_function_udts"
	const yaml = `---
urn: extension:test:table_function_udts
types:
  - name: point
  - name: box
table_functions:
  - name: points
    impls:
      - args:
          - value: i64
        schema: struct<u!point, list<u!point>, map<string, u!point>, u!box<u!point>>
`
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(yaml)))

	fn, ok := c.GetTableFunc(extensions.FunctionID{URN: urn, Name: "points"})
	require.True(t, ok)

	reg := extensions.NewSet()
	resolved, err := fn.ResolveType([]types.Type{&types.Int64Type{Nullability: types.NullabilityRequired}}, reg)
	require.NoError(t, err)

	pointAnchor := reg.GetTypeAnchor(extensions.TypeID{URN: urn, Name: "point"})
	boxAnchor := reg.GetTypeAnchor(extensions.TypeID{URN: urn, Name: "box"})

	pointType := &types.UserDefinedType{Nullability: types.NullabilityRequired, TypeReference: pointAnchor}
	expected := &types.StructType{
		Nullability: types.NullabilityRequired,
		Types: []types.Type{
			pointType,
			&types.ListType{Nullability: types.NullabilityRequired, Type: pointType},
			&types.MapType{
				Nullability: types.NullabilityRequired,
				Key:         &types.StringType{Nullability: types.NullabilityRequired},
				Value:       pointType,
			},
			&types.UserDefinedType{
				Nullability:   types.NullabilityRequired,
				TypeReference: boxAnchor,
				TypeParameters: []types.TypeParam{
					&types.DataTypeParameter{Type: pointType},
				},
			},
		},
	}
	assert.Equal(t, expected, resolved)
}

func TestTableFunctionResolveTypePopulatesFunctionUDTAnchors(t *testing.T) {
	const urn = "extension:test:table_function_udts"
	const yaml = `---
urn: extension:test:table_function_udts
types:
  - name: point
table_functions:
  - name: point_transform
    impls:
      - schema: struct<func<u!point -> u!point>>
`
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(yaml)))

	fn, ok := c.GetTableFunc(extensions.FunctionID{URN: urn, Name: "point_transform"})
	require.True(t, ok)

	reg := extensions.NewSet()
	resolved, err := fn.ResolveType(nil, reg)
	require.NoError(t, err)

	pointType := &types.UserDefinedType{
		Nullability:   types.NullabilityRequired,
		TypeReference: reg.GetTypeAnchor(extensions.TypeID{URN: urn, Name: "point"}),
	}
	expected := &types.StructType{
		Nullability: types.NullabilityRequired,
		Types: []types.Type{&types.FuncType{
			Nullability:    types.NullabilityRequired,
			ParameterTypes: []types.Type{pointType},
			ReturnType:     pointType,
		}},
	}
	assert.Equal(t, expected, resolved)
}

func TestTableFunctionResolveTypePreservesStructUDTAnchor(t *testing.T) {
	c := loadTableFunctions(t)
	fn, ok := c.GetTableFunc(tableFunctionID("repeat_value"))
	require.True(t, ok)

	reg := extensions.NewSet()
	pointAnchor := reg.GetTypeAnchor(extensions.TypeID{URN: "extension:test:other_types", Name: "point"})
	argumentType := &types.StructType{
		Nullability: types.NullabilityRequired,
		Types: []types.Type{&types.UserDefinedType{
			Nullability:   types.NullabilityRequired,
			TypeReference: pointAnchor,
		}},
	}

	resolved, err := fn.ResolveType([]types.Type{argumentType, &types.Int64Type{Nullability: types.NullabilityRequired}}, reg)
	require.NoError(t, err)

	resolvedStruct := resolved.(*types.StructType).Types[0].(*types.StructType)
	assert.Equal(t, &types.UserDefinedType{
		Nullability:   types.NullabilityRequired,
		TypeReference: pointAnchor,
	}, resolvedStruct.Types[0])
}

func TestTableFunctionMatch(t *testing.T) {
	c := loadTableFunctions(t)
	i64 := &types.Int64Type{Nullability: types.NullabilityRequired}
	str := &types.StringType{Nullability: types.NullabilityNullable}

	tests := []struct {
		name   string
		fnName string
		args   []types.Type
	}{
		{name: "exact match", fnName: "generate_series:i64_i64_i64", args: []types.Type{i64, i64, i64}},
		{name: "variadic min", fnName: "split_rows:str_str", args: []types.Type{str, str}},
		{name: "variadic multiple", fnName: "split_rows:str_str", args: []types.Type{str, str, str}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn, ok := c.GetTableFunc(tableFunctionID(tc.fnName))
			require.True(t, ok)
			match, err := fn.Match(tc.args)
			require.NoError(t, err)
			assert.True(t, match)
		})
	}
}

func TestTableFunctionDoesNotMatch(t *testing.T) {
	c := loadTableFunctions(t)
	i32 := &types.Int32Type{Nullability: types.NullabilityRequired}
	str := &types.StringType{Nullability: types.NullabilityNullable}

	tests := []struct {
		name   string
		fnName string
		args   []types.Type
	}{
		{name: "wrong type", fnName: "generate_series:i64_i64_i64", args: []types.Type{i32, i32, i32}},
		{name: "variadic empty", fnName: "split_rows:str_str", args: nil},
		{name: "variadic below fixed prefix", fnName: "split_rows:str_str", args: []types.Type{str}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn, ok := c.GetTableFunc(tableFunctionID(tc.fnName))
			require.True(t, ok)
			match, err := fn.Match(tc.args)
			require.NoError(t, err)
			assert.False(t, match)
		})
	}
}

func TestTableFunctionMatchAt(t *testing.T) {
	c := loadTableFunctions(t)
	series, ok := c.GetTableFunc(tableFunctionID("generate_series:i64_i64_i64"))
	require.True(t, ok)

	match, err := series.MatchAt(&types.Int64Type{Nullability: types.NullabilityRequired}, 0)
	require.NoError(t, err)
	assert.True(t, match)

	match, err = series.MatchAt(&types.Int32Type{Nullability: types.NullabilityRequired}, 0)
	require.NoError(t, err)
	assert.False(t, match)
}

func TestLoadExtensionRejectsInvalidTableFunctionSchema(t *testing.T) {
	tests := []struct {
		name   string
		schema string
	}{
		{name: "scalar", schema: "i64"},
		{name: "nullable struct", schema: "struct?<i64>"},
		{name: "list", schema: "list<i64>"},
		{name: "any", schema: "any1"},
		{name: "multiline nullable struct", schema: "width = 10\nstruct?<i64>"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			yaml := "---\nurn: extension:test:invalid_table_function\ntable_functions:\n  - name: bad\n    impls:\n      - schema: |-\n          " +
				strings.ReplaceAll(tc.schema, "\n", "\n          ") + "\n"
			var c extensions.Collection
			err := c.Load(strings.NewReader(yaml))
			assert.ErrorIs(t, err, substraitgo.ErrInvalidSimpleExtention)
			assert.ErrorContains(t, err, `table function "bad" schema must be a non-nullable struct`)
			assert.False(t, c.URNLoaded("extension:test:invalid_table_function"))
		})
	}
}

func TestLoadExtensionRejectsUndeclaredTypeInTableFunction(t *testing.T) {
	tests := []struct {
		name string
		impl string
	}{
		{name: "argument", impl: "      - args:\n          - value: u!point\n"},
		{name: "schema", impl: "      - schema: struct<u!point>\n"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			yaml := "---\nurn: extension:test:table_function_udt\ntable_functions:\n  - name: points\n    impls:\n" + tc.impl
			var c extensions.Collection
			err := c.Load(strings.NewReader(yaml))
			assert.ErrorIs(t, err, substraitgo.ErrInvalidSimpleExtention)
			assert.ErrorContains(t, err, `user-defined type "point" is not declared`)
		})
	}
}

func TestTableFunctionResolveURN(t *testing.T) {
	tf := &extensions.TableFunction{
		Name: "generate_series",
		Impls: []extensions.TableFunctionImpl{
			{Args: extensions.FuncParameterList{extensions.ValueArg{Value: &parser.TypeExpression{ValueType: &types.Int64Type{Nullability: types.NullabilityRequired}}}}},
		},
	}

	variants := tf.ResolveURN(tableFunctionsURN)
	require.Len(t, variants, 1)
	assert.Equal(t, "generate_series:i64", variants[0].CompoundName())
	assert.Equal(t, tableFunctionsURN, variants[0].URN())
}

func TestNewTableFuncVariant(t *testing.T) {
	v := extensions.NewTableFuncVariant(tableFunctionID("generate_series:i64_i64_i64"))
	assert.Equal(t, "generate_series", v.Name())
	assert.Equal(t, "generate_series:i64_i64_i64", v.CompoundName())
	assert.Len(t, v.Args(), 3)
	assert.Nil(t, v.Schema())
}

func TestTableFunctionBoundedVariadicArgumentCounts(t *testing.T) {
	const yaml = `---
urn: extension:test:bounded_variadic
table_functions:
  - name: bounded
    impls:
      - args:
          - value: i64
          - value: i32
        variadic:
          min: 1
          max: 3
        schema: struct<i64>
`
	var c extensions.Collection
	require.NoError(t, c.Load(strings.NewReader(yaml)))

	fn, ok := c.GetTableFunc(extensions.FunctionID{URN: "extension:test:bounded_variadic", Name: "bounded"})
	require.True(t, ok)
	assert.Equal(t, 2, fn.MinArgumentCount())
	assert.Equal(t, 4, fn.MaxArgumentCount())
}
