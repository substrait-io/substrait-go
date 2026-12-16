// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/substrait-io/substrait-go/v10/extensions"
	"github.com/substrait-io/substrait-go/v10/types"
)

func TestAggregateGroupingSetsOutputSchema(t *testing.T) {
	requiredInt := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullableInt := &types.Int64Type{Nullability: types.NullabilityNullable}
	requiredString := &types.StringType{Nullability: types.NullabilityRequired}
	nullableString := &types.StringType{Nullability: types.NullabilityNullable}
	requiredI32 := &types.Int32Type{Nullability: types.NullabilityRequired}

	builder := NewBuilderDefault()
	scan := builder.NamedScan([]string{"t"}, types.NamedStruct{
		Names: []string{"a", "b"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{requiredInt, requiredString},
		},
	})
	refA, err := builder.RootFieldRef(scan, 0)
	require.NoError(t, err)
	refB, err := builder.RootFieldRef(scan, 1)
	require.NoError(t, err)

	sumFn, err := builder.AggregateFn(
		extensions.SubstraitDefaultURNPrefix+"functions_arithmetic",
		"sum",
		nil,
		refA,
	)
	require.NoError(t, err)
	measure := builder.Measure(sumFn, nil)

	for _, tc := range []struct {
		name     string
		sets     [][]uint32
		expected []types.Type
	}{
		{
			name:     "single grouping set keeps required nullability and omits set index",
			sets:     [][]uint32{{0, 1}},
			expected: []types.Type{requiredInt, requiredString, nullableInt},
		},
		{
			name:     "shared grouping expr stays required and partial expr becomes nullable",
			sets:     [][]uint32{{0}, {0, 1}},
			expected: []types.Type{requiredInt, nullableString, nullableInt, requiredI32},
		},
		{
			name:     "disjoint grouping sets make all grouping exprs nullable",
			sets:     [][]uint32{{0}, {1}},
			expected: []types.Type{nullableInt, nullableString, nullableInt, requiredI32},
		},
		{
			name:     "declaration order preserved when later expr appears first in sets",
			sets:     [][]uint32{{1}, {0}},
			expected: []types.Type{nullableInt, nullableString, nullableInt, requiredI32},
		},
		{
			name:     "rollup with empty grouping set makes grouping expr nullable",
			sets:     [][]uint32{{0, 1}, {0}, {}},
			expected: []types.Type{nullableInt, nullableString, nullableInt, requiredI32},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			arb := builder.GetRelBuilder().AggregateRel(scan, []AggRelMeasure{measure})
			arb.AddExpression(refA)
			arb.AddExpression(refB)
			for _, s := range tc.sets {
				arb.AddGroupingSet(s)
			}
			rel, err := arb.Build()
			require.NoError(t, err)
			assert.Equal(t, tc.expected, rel.RecordType().Types())
		})
	}
}

func TestAggregateGroupingSetsEmitSelectsSetIndex(t *testing.T) {
	requiredInt := &types.Int64Type{Nullability: types.NullabilityRequired}
	nullableInt := &types.Int64Type{Nullability: types.NullabilityNullable}
	requiredI32 := &types.Int32Type{Nullability: types.NullabilityRequired}

	builder := NewBuilderDefault()
	scan := builder.NamedScan([]string{"t"}, types.NamedStruct{
		Names: []string{"a"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{requiredInt},
		},
	})
	refA, err := builder.RootFieldRef(scan, 0)
	require.NoError(t, err)

	sumFn, err := builder.AggregateFn(
		extensions.SubstraitDefaultURNPrefix+"functions_arithmetic",
		"sum",
		nil,
		refA,
	)
	require.NoError(t, err)

	arb := builder.GetRelBuilder().AggregateRel(scan, []AggRelMeasure{builder.Measure(sumFn, nil)})
	arb.AddExpression(refA)
	arb.AddGroupingSet([]uint32{0})
	arb.AddGroupingSet([]uint32{})
	rel, err := arb.Build()
	require.NoError(t, err)

	// Direct output is [a (i64?), sum(a) (i64?), grouping_set_id (i32)].
	remapped, err := rel.Remap(2, 0)
	require.NoError(t, err)
	assert.Equal(t, []types.Type{requiredI32, nullableInt}, remapped.RecordType().Types())
}
