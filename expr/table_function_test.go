// SPDX-License-Identifier: Apache-2.0

package expr_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	substraitgo "github.com/substrait-io/substrait-go/v10"
	"github.com/substrait-io/substrait-go/v10/expr"
	"github.com/substrait-io/substrait-go/v10/extensions"
	"github.com/substrait-io/substrait-go/v10/types"
)

const tableFunctionsURN = "extension:test:table_functions"

const tableFunctionsYAML = `---
urn: extension:test:table_functions
table_functions:
  - name: generate_series
    impls:
      - args:
          - value: i64
          - value: i64
          - value: i64
        schema: struct<i64>
      - args:
          - value: i32
          - value: i32
          - value: i32
        schema: struct<i32>
  - name: parse_records
    impls:
      - args:
          - value: string
  - name: split_rows
    impls:
      - args:
          - value: string
        variadic:
          min: 1
        schema: struct<string>
`

func newTableFunctionRegistry(t *testing.T) expr.ExtensionRegistry {
	t.Helper()
	c := &extensions.Collection{}
	require.NoError(t, c.Load(strings.NewReader(tableFunctionsYAML)))
	return expr.NewEmptyExtensionRegistry(c)
}

func requiredStruct(fields ...types.Type) *types.StructType {
	return &types.StructType{Nullability: types.NullabilityRequired, Types: fields}
}

var (
	requiredI64    = &types.Int64Type{Nullability: types.NullabilityRequired}
	requiredI32    = &types.Int32Type{Nullability: types.NullabilityRequired}
	requiredString = &types.StringType{Nullability: types.NullabilityRequired}
)

func seriesArgs[T int32 | int64](start, stop, step T) []types.FuncArg {
	return []types.FuncArg{
		expr.NewPrimitiveLiteral(start, false),
		expr.NewPrimitiveLiteral(stop, false),
		expr.NewPrimitiveLiteral(step, false),
	}
}

func TestNewTableFuncDerivesSchema(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	id := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series"}

	tests := []struct {
		name         string
		args         []types.FuncArg
		compoundName string
		schema       *types.StructType
	}{
		{
			name:         "i64",
			args:         seriesArgs[int64](1, 10, 1),
			compoundName: "generate_series:i64_i64_i64",
			schema:       requiredStruct(requiredI64),
		},
		{
			name:         "i32",
			args:         seriesArgs[int32](1, 10, 1),
			compoundName: "generate_series:i32_i32_i32",
			schema:       requiredStruct(requiredI32),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			function, err := expr.NewTableFunc(reg, id, nil, nil, tc.args...)
			require.NoError(t, err)
			assert.Equal(t, tc.compoundName, function.CompoundName())
			assert.Equal(t, tc.schema, function.Schema())
		})
	}
}

func TestNewTableFuncRetainsArguments(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	id := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series"}

	function, err := expr.NewTableFunc(reg, id, nil, nil, seriesArgs[int64](1, 10, 1)...)
	require.NoError(t, err)

	assert.Equal(t, 3, function.NArgs())
	assert.Equal(t, []types.Type{requiredI64, requiredI64, requiredI64}, function.GetArgTypes())
}

func TestTableFunctionString(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	id := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series"}

	function, err := expr.NewTableFunc(reg, id, nil, nil, seriesArgs[int64](1, 10, 1)...)
	require.NoError(t, err)

	assert.Equal(t, "generate_series(i64(1), i64(10), i64(1)) => struct<i64>", function.String())
}

func TestTableFunctionOverloadsHaveDistinctAnchors(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	id := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series"}

	series64, err := expr.NewTableFunc(reg, id, nil, nil, seriesArgs[int64](1, 10, 1)...)
	require.NoError(t, err)
	series32, err := expr.NewTableFunc(reg, id, nil, nil, seriesArgs[int32](1, 10, 1)...)
	require.NoError(t, err)

	assert.NotEqual(t, series64.FuncRef(), series32.FuncRef())
}

func TestLookupTableFunction(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	id := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series"}
	function, err := expr.NewTableFunc(reg, id, nil, nil, seriesArgs[int64](1, 10, 1)...)
	require.NoError(t, err)

	declaration, ok := reg.LookupTableFunction(function.FuncRef())

	require.True(t, ok)
	assert.Equal(t, function.ID(), declaration.ID())
}

func TestLookupTableFunctionUnknownAnchor(t *testing.T) {
	reg := newTableFunctionRegistry(t)

	_, ok := reg.LookupTableFunction(999)

	assert.False(t, ok)
}

func TestNewTableFuncWithSchema(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	series := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series:i64_i64_i64"}
	parse := extensions.FunctionID{URN: tableFunctionsURN, Name: "parse_records"}
	payload := expr.NewPrimitiveLiteral("1,a;2,b", false)
	parsed := requiredStruct(requiredI64, requiredString)

	t.Run("matches the declared schema", func(t *testing.T) {
		fn, err := expr.NewTableFunc(reg, series, requiredStruct(requiredI64), nil, seriesArgs[int64](1, 10, 1)...)
		require.NoError(t, err)
		assert.Equal(t, requiredStruct(requiredI64), fn.Schema())
	})

	t.Run("producer-supplied schema", func(t *testing.T) {
		opts := []*types.FunctionOption{
			{Name: "header", Preference: []string{"NONE"}},
			{Name: "delimiter", Preference: []string{"COMMA"}},
		}
		fn, err := expr.NewTableFunc(reg, parse, parsed, opts, payload)
		require.NoError(t, err)
		assert.Equal(t, "parse_records:str", fn.CompoundName())
		assert.Equal(t, parsed, fn.Schema())
		assert.Equal(t, []string{"NONE"}, fn.GetOption("header"))
		assert.Nil(t, fn.GetOption("missing"))
		assert.Equal(t, opts, fn.GetOptions())
		assert.Equal(t, "parse_records(string(1,a;2,b), {header: [NONE], delimiter: [COMMA]}) => struct<i64, string>", fn.String())
	})
}

func TestNewTableFuncErrors(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	series := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series:i64_i64_i64"}
	parse := extensions.FunctionID{URN: tableFunctionsURN, Name: "parse_records"}
	payload := expr.NewPrimitiveLiteral("1,a;2,b", false)
	parsed := requiredStruct(requiredI64, requiredString)

	tests := []struct {
		name    string
		id      extensions.FunctionID
		schema  *types.StructType
		args    []types.FuncArg
		wantErr error
		msg     string
	}{
		{
			name:    "schema differs from declared schema",
			id:      series,
			schema:  requiredStruct(requiredI32),
			args:    seriesArgs[int64](1, 10, 1),
			wantErr: substraitgo.ErrInvalidType,
			msg:     "schema struct<i32> does not match the declared schema struct<i64>",
		},
		{
			name:    "no schema declared or provided",
			id:      parse,
			args:    []types.FuncArg{payload},
			wantErr: substraitgo.ErrInvalidType,
			msg:     "parse_records:str does not declare a schema, one must be provided",
		},
		{
			name:    "arguments do not match producer-resolved function",
			id:      parse,
			schema:  parsed,
			args:    []types.FuncArg{expr.NewPrimitiveLiteral(int64(1), false)},
			wantErr: substraitgo.ErrInvalidType,
			msg:     "argument types did not match table function parse_records:str",
		},
		{
			name:    "nullable schema",
			id:      parse,
			schema:  &types.StructType{Nullability: types.NullabilityNullable, Types: parsed.Types},
			args:    []types.FuncArg{payload},
			wantErr: substraitgo.ErrInvalidType,
			msg:     "schema must be a non-nullable struct",
		},
		{
			name:    "wrong argument count for declared schema",
			id:      series,
			args:    []types.FuncArg{expr.NewPrimitiveLiteral(int64(1), false)},
			wantErr: substraitgo.ErrInvalidExpr,
			msg:     "got 1, expected 3",
		},
		{
			name:    "unknown function",
			id:      extensions.FunctionID{URN: tableFunctionsURN, Name: "unknown"},
			args:    seriesArgs[int64](1, 10, 1),
			wantErr: substraitgo.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := expr.NewTableFunc(reg, tc.id, tc.schema, nil, tc.args...)
			assert.ErrorIs(t, err, tc.wantErr)
			assert.ErrorContains(t, err, tc.msg)
		})
	}
}

func TestNewCustomTableFunc(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	v := extensions.NewTableFuncVariant(extensions.FunctionID{URN: "extension:test:custom", Name: "read_rows:i64"})
	payload := expr.NewPrimitiveLiteral(int64(10), false)

	fn, err := expr.NewCustomTableFunc(reg, v, requiredStruct(requiredString), nil, payload)
	require.NoError(t, err)
	assert.Equal(t, "read_rows:i64", fn.CompoundName())
	assert.Equal(t, reg.GetFuncAnchor(v.ID()), fn.FuncRef())
}

func TestNewCustomTableFuncErrors(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	v := extensions.NewTableFuncVariant(extensions.FunctionID{URN: "extension:test:custom", Name: "read_rows:i64"})
	payload := expr.NewPrimitiveLiteral(int64(10), false)

	tests := []struct {
		name    string
		variant *extensions.TableFunctionVariant
		schema  *types.StructType
		wantErr error
	}{
		{name: "nil variant", variant: nil, schema: requiredStruct(requiredString), wantErr: substraitgo.ErrInvalidArg},
		{name: "nil schema", variant: v, schema: nil, wantErr: substraitgo.ErrInvalidType},
		{name: "nullable schema", variant: v, schema: &types.StructType{Nullability: types.NullabilityNullable, Types: []types.Type{requiredString}}, wantErr: substraitgo.ErrInvalidType},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := expr.NewCustomTableFunc(reg, tc.variant, tc.schema, nil, payload)
			assert.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestTableFunctionVariadicAndStringWithNilSchema(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	split, err := expr.NewTableFunc(reg, extensions.FunctionID{URN: tableFunctionsURN, Name: "split_rows"}, nil, nil, expr.NewPrimitiveLiteral("a", false))
	require.NoError(t, err)
	require.NotNil(t, split.Variadic())
	assert.Equal(t, 1, split.Variadic().Min)

	decl, ok := reg.LookupTableFunction(split.FuncRef())
	require.True(t, ok)
	withoutSchema := expr.NewTableFunctionFromParts(split.FuncRef(), decl, []types.FuncArg{expr.NewPrimitiveLiteral("a", false)}, nil, nil)
	assert.Equal(t, "split_rows(string(a)) => ?", withoutSchema.String())
}

func TestTableFunctionCloneAndEquals(t *testing.T) {
	reg := newTableFunctionRegistry(t)
	id := extensions.FunctionID{URN: tableFunctionsURN, Name: "generate_series"}
	opts := []*types.FunctionOption{{Name: "mode", Preference: []string{"FAST"}}}
	fn, err := expr.NewTableFunc(reg, id, nil, opts, seriesArgs[int64](1, 10, 1)...)
	require.NoError(t, err)

	assert.True(t, fn.Equals(fn))

	clone := fn.Clone()
	assert.True(t, fn.Equals(clone))

	clone.SetArg(1, expr.NewPrimitiveLiteral(int64(20), false))
	assert.False(t, fn.Equals(clone))
	assert.Equal(t, "i64(10)", fn.Arg(1).String(), "SetArg on a clone leaves the original unchanged")

	fromParts := expr.NewTableFunctionFromParts(fn.FuncRef(), nil, seriesArgs[int64](1, 10, 1), opts, requiredStruct(requiredI64))
	assert.True(t, fn.Equals(fromParts))

	differentRef := expr.NewTableFunctionFromParts(fn.FuncRef()+1, nil, seriesArgs[int64](1, 10, 1), opts, requiredStruct(requiredI64))
	differentSchema := expr.NewTableFunctionFromParts(fn.FuncRef(), nil, seriesArgs[int64](1, 10, 1), opts, requiredStruct(requiredI32))
	differentOpt := expr.NewTableFunctionFromParts(fn.FuncRef(), nil, seriesArgs[int64](1, 10, 1), []*types.FunctionOption{{Name: "mode", Preference: []string{"SLOW"}}}, requiredStruct(requiredI64))
	nilSchemaA := expr.NewTableFunctionFromParts(fn.FuncRef(), nil, seriesArgs[int64](1, 10, 1), opts, nil)
	nilSchemaB := expr.NewTableFunctionFromParts(fn.FuncRef(), nil, seriesArgs[int64](1, 10, 1), opts, nil)

	assert.False(t, fn.Equals(nil))
	assert.False(t, fn.Equals(differentRef))
	assert.False(t, fn.Equals(differentSchema))
	assert.False(t, fn.Equals(differentOpt))
	assert.False(t, fn.Equals(nilSchemaA))
	assert.True(t, nilSchemaA.Equals(nilSchemaB))
}
