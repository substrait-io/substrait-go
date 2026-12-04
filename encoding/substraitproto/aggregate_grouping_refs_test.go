// SPDX-License-Identifier: Apache-2.0

package substraitproto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	substraitgo "github.com/substrait-io/substrait-go/v9"
	"github.com/substrait-io/substrait-go/v9/expr"
	"github.com/substrait-io/substrait-go/v9/extensions"
	proto "github.com/substrait-io/substrait-protobuf/go/substraitpb"
)

func TestAggregateRelFromProtoRejectsOutOfRangeGroupingRef(t *testing.T) {
	reg := expr.NewEmptyExtensionRegistry(extensions.GetDefaultCollectionWithNoError())
	input := &proto.Rel{
		RelType: &proto.Rel_Read{
			Read: &proto.ReadRel{
				BaseSchema: &proto.NamedStruct{
					Names: []string{"a"},
					Struct: &proto.Type_Struct{
						Nullability: proto.Type_NULLABILITY_REQUIRED,
						Types: []*proto.Type{
							{Kind: &proto.Type_I64_{I64: &proto.Type_I64{Nullability: proto.Type_NULLABILITY_REQUIRED}}},
						},
					},
				},
				ReadType: &proto.ReadRel_NamedTable_{
					NamedTable: &proto.ReadRel_NamedTable{Names: []string{"t"}},
				},
			},
		},
	}
	field0 := &proto.Expression{
		RexType: &proto.Expression_Selection{
			Selection: &proto.Expression_FieldReference{
				ReferenceType: &proto.Expression_FieldReference_DirectReference{
					DirectReference: &proto.Expression_ReferenceSegment{
						ReferenceType: &proto.Expression_ReferenceSegment_StructField_{
							StructField: &proto.Expression_ReferenceSegment_StructField{Field: 0},
						},
					},
				},
				RootType: &proto.Expression_FieldReference_RootReference_{
					RootReference: &proto.Expression_FieldReference_RootReference{},
				},
			},
		},
	}

	for _, tc := range []struct {
		name      string
		gexprs    []*proto.Expression
		groupings []*proto.AggregateRel_Grouping
	}{
		{
			name:   "reference equals grouping_expressions length",
			gexprs: []*proto.Expression{field0},
			groupings: []*proto.AggregateRel_Grouping{
				{ExpressionReferences: []uint32{1}},
			},
		},
		{
			name:   "reference exceeds grouping_expressions length",
			gexprs: []*proto.Expression{field0},
			groupings: []*proto.AggregateRel_Grouping{
				{ExpressionReferences: []uint32{0}},
				{ExpressionReferences: []uint32{3}},
			},
		},
		{
			name:   "reference present when grouping_expressions is empty",
			gexprs: nil,
			groupings: []*proto.AggregateRel_Grouping{
				{ExpressionReferences: []uint32{0}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rel := &proto.Rel{
				RelType: &proto.Rel_Aggregate{
					Aggregate: &proto.AggregateRel{
						Input:               input,
						GroupingExpressions: tc.gexprs,
						Groupings:           tc.groupings,
					},
				},
			}
			_, err := RelFromProto(rel, reg)
			require.Error(t, err)
			assert.ErrorIs(t, err, substraitgo.ErrInvalidRel)
		})
	}
}
