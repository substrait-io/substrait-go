// SPDX-License-Identifier: Apache-2.0

package substraitproto_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/substrait-io/substrait-go/encoding/substraitproto"
	substraitgo "github.com/substrait-io/substrait-go/v10"
	"github.com/substrait-io/substrait-go/v10/plan"
	substraitpb "github.com/substrait-io/substrait-protobuf/go/substraitpb"
)

func TestAggregateRelFromProtoRejectsOutOfRangeGroupingRef(t *testing.T) {
	b := plan.NewBuilderDefault()
	scan := b.NamedScan([]string{"t"}, nilFilterSchema())
	col0, err := b.RootFieldRef(scan, 0)
	require.NoError(t, err)

	input := substraitproto.RelToProto(scan)
	field0 := substraitproto.ExprToProto(col0)

	for _, tc := range []struct {
		name          string
		groupingExprs []*substraitpb.Expression
		groupingSets  [][]uint32
	}{
		{
			name:          "reference equals grouping_expressions length",
			groupingExprs: []*substraitpb.Expression{field0},
			groupingSets:  [][]uint32{{1}},
		},
		{
			name:          "reference exceeds grouping_expressions length",
			groupingExprs: []*substraitpb.Expression{field0},
			groupingSets:  [][]uint32{{0}, {3}},
		},
		{
			name:          "reference present when grouping_expressions is empty",
			groupingExprs: nil,
			groupingSets:  [][]uint32{{0}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groupings := make([]*substraitpb.AggregateRel_Grouping, len(tc.groupingSets))
			for i, refs := range tc.groupingSets {
				groupings[i] = &substraitpb.AggregateRel_Grouping{ExpressionReferences: refs}
			}

			rel := &substraitpb.Rel{
				RelType: &substraitpb.Rel_Aggregate{
					Aggregate: &substraitpb.AggregateRel{
						Input:               input,
						GroupingExpressions: tc.groupingExprs,
						Groupings:           groupings,
					},
				},
			}
			_, err := substraitproto.RelFromProto(rel, extReg)
			require.Error(t, err)
			assert.ErrorIs(t, err, substraitgo.ErrInvalidRel)
		})
	}
}
