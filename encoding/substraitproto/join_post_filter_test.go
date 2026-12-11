// SPDX-License-Identifier: Apache-2.0

package substraitproto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	substraitgo "github.com/substrait-io/substrait-go/v9"
	"github.com/substrait-io/substrait-go/v9/plan"
	"github.com/substrait-io/substrait-go/v9/types"
	proto "github.com/substrait-io/substrait-protobuf/go/substraitpb"
)

func boolLitProto(v bool) *proto.Expression {
	return &proto.Expression{
		RexType: &proto.Expression_Literal_{
			Literal: &proto.Expression_Literal{
				LiteralType: &proto.Expression_Literal_Boolean{Boolean: v},
			},
		},
	}
}

func TestJoinRelPostFilterUsesDirectOutput(t *testing.T) {
	left, right := createJoinInput("left"), joinInputWithRightBoolean("right")
	// Emit keeps only left field 1, while the post-filter reads right field 5.
	common := &proto.RelCommon{EmitKind: &proto.RelCommon_Emit_{
		Emit: &proto.RelCommon_Emit{OutputMapping: []int32{1}},
	}}
	const rightBooleanField = 5
	input := &proto.Rel{RelType: &proto.Rel_Join{Join: &proto.JoinRel{
		Common:         common,
		Left:           RelToProto(left),
		Right:          RelToProto(right),
		Expression:     boolLitProto(true),
		Type:           proto.JoinRel_JOIN_TYPE_LEFT,
		PostJoinFilter: postJoinFilterField(rightBooleanField),
	}}}

	rel, err := RelFromProto(input, joinTestRegistry())
	require.NoError(t, err)
	filter := rel.(*plan.JoinRel).PostJoinFilter()
	assert.Equal(t, &types.BooleanType{Nullability: types.NullabilityNullable}, filter.GetType())
}

func TestJoinRelPostFilterRejectsDiscardedField(t *testing.T) {
	left, right := createJoinInput("left"), createJoinInput("right")
	const discardedRightField = 3

	for _, tc := range []struct {
		name     string
		joinType proto.JoinRel_JoinType
	}{
		{"left_semi", proto.JoinRel_JOIN_TYPE_LEFT_SEMI},
		{"left_anti", proto.JoinRel_JOIN_TYPE_LEFT_ANTI},
		{"right_semi", proto.JoinRel_JOIN_TYPE_RIGHT_SEMI},
		{"right_anti", proto.JoinRel_JOIN_TYPE_RIGHT_ANTI},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := &proto.Rel{RelType: &proto.Rel_Join{Join: &proto.JoinRel{
				Left:           RelToProto(left),
				Right:          RelToProto(right),
				Expression:     boolLitProto(true),
				Type:           tc.joinType,
				PostJoinFilter: postJoinFilterField(discardedRightField),
			}}}
			_, err := RelFromProto(input, joinTestRegistry())
			require.ErrorContains(t, err, "PostJoinFilter")
			require.ErrorIs(t, err, substraitgo.ErrInvalidType)
		})
	}
}

func TestJoinRelPostFilterRightSemiAndAntiBindRightFields(t *testing.T) {
	b := plan.NewBuilderDefault()
	left := b.NamedScan([]string{"left"}, types.NamedStruct{
		Names: []string{"l0"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{&types.Int64Type{Nullability: types.NullabilityRequired}},
		},
	})
	right := b.NamedScan([]string{"right"}, types.NamedStruct{
		Names: []string{"r0", "r1"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types: []types.Type{
				&types.BooleanType{Nullability: types.NullabilityRequired},
				&types.StringType{Nullability: types.NullabilityRequired},
			},
		},
	})

	for _, tc := range []struct {
		name     string
		joinType proto.JoinRel_JoinType
	}{
		{"right_semi", proto.JoinRel_JOIN_TYPE_RIGHT_SEMI},
		{"right_anti", proto.JoinRel_JOIN_TYPE_RIGHT_ANTI},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := &proto.Rel{RelType: &proto.Rel_Join{Join: &proto.JoinRel{
				Left:           RelToProto(left),
				Right:          RelToProto(right),
				Expression:     boolLitProto(true),
				Type:           tc.joinType,
				PostJoinFilter: postJoinFilterField(0),
			}}}
			rel, err := RelFromProto(input, joinTestRegistry())
			require.NoError(t, err)
			assert.Equal(t, &types.BooleanType{Nullability: types.NullabilityRequired}, rel.(*plan.JoinRel).PostJoinFilter().GetType())
		})
	}
}
