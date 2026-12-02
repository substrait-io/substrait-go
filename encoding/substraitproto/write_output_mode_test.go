// SPDX-License-Identifier: Apache-2.0

package substraitproto_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/substrait-io/substrait-go/encoding/substraitproto"
	"github.com/substrait-io/substrait-go/v10/expr"
	"github.com/substrait-io/substrait-go/v10/extensions"
	"github.com/substrait-io/substrait-go/v10/plan"
	"github.com/substrait-io/substrait-go/v10/types"
)

func TestNamedTableWriteRecordTypeAfterRoundTrip(t *testing.T) {
	schema := types.NamedStruct{
		Names: []string{"id"},
		Struct: types.StructType{
			Nullability: types.NullabilityRequired,
			Types:       []types.Type{&types.Int64Type{}},
		},
	}
	for _, mode := range []plan.OutputMode{
		plan.OutputModeNoOutput,
		plan.OutputModeModifiedRecords,
	} {
		t.Run(mode.String(), func(t *testing.T) {
			input := plan.NewBuilderDefault().NamedScan([]string{"source"}, schema)
			original := plan.NewNamedTableWriteRel(
				schema, plan.WriteOpInsert, input, mode, plan.RelCommon{}, []string{"target"}, nil)

			encoded := substraitproto.RelToProto(original)
			require.Equal(t, int32(mode), int32(encoded.GetWrite().GetOutput()))

			registry := expr.NewEmptyExtensionRegistry(extensions.GetDefaultCollectionWithNoError())
			decoded, err := substraitproto.RelFromProto(encoded, registry)
			require.NoError(t, err)

			require.NotPanics(t, func() {
				decoded.RecordType()
			})
		})
	}
}
