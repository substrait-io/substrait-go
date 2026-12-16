// SPDX-License-Identifier: Apache-2.0

package substraitproto

import (
	"fmt"

	substraitgo "github.com/substrait-io/substrait-go/v9"
	"github.com/substrait-io/substrait-go/v9/expr"
	"github.com/substrait-io/substrait-go/v9/types"
	proto "github.com/substrait-io/substrait-protobuf/go/substraitpb"
)

// RefSegmentToProto encodes a reference segment as its protobuf message.
func RefSegmentToProto(r expr.ReferenceSegment) *proto.Expression_ReferenceSegment {
	switch r := r.(type) {
	case *expr.MapKeyRef:
		return mapKeyRefToProto(r)
	case *expr.StructFieldRef:
		return structFieldRefToProto(r)
	case *expr.ListElementRef:
		return listElementRefToProto(r)
	default:
		panic(fmt.Sprintf("wire: unhandled reference segment %T", r))
	}
}

func mapKeyRefToProto(r *expr.MapKeyRef) *proto.Expression_ReferenceSegment {
	var child *proto.Expression_ReferenceSegment
	if r.Child != nil {
		child = RefSegmentToProto(r.Child)
	}
	return &proto.Expression_ReferenceSegment{
		ReferenceType: &proto.Expression_ReferenceSegment_MapKey_{
			MapKey: &proto.Expression_ReferenceSegment_MapKey{
				MapKey: LiteralToProto(r.MapKey),
				Child:  child,
			},
		},
	}
}

func structFieldRefToProto(r *expr.StructFieldRef) *proto.Expression_ReferenceSegment {
	var child *proto.Expression_ReferenceSegment
	if r.Child != nil {
		child = RefSegmentToProto(r.Child)
	}
	return &proto.Expression_ReferenceSegment{
		ReferenceType: &proto.Expression_ReferenceSegment_StructField_{
			StructField: &proto.Expression_ReferenceSegment_StructField{
				Field: r.Field,
				Child: child,
			},
		},
	}
}

func listElementRefToProto(r *expr.ListElementRef) *proto.Expression_ReferenceSegment {
	var child *proto.Expression_ReferenceSegment
	if r.Child != nil {
		child = RefSegmentToProto(r.Child)
	}
	return &proto.Expression_ReferenceSegment{
		ReferenceType: &proto.Expression_ReferenceSegment_ListElement_{
			ListElement: &proto.Expression_ReferenceSegment_ListElement{
				Offset: r.Offset,
				Child:  child,
			},
		},
	}
}

// MaskExpressionToProto encodes a mask expression as its protobuf message.
func MaskExpressionToProto(e *expr.MaskExpression) *proto.Expression_MaskExpression {
	return &proto.Expression_MaskExpression{
		Select:                 maskStructSelectToProto(e.Select()),
		MaintainSingularStruct: e.MaintainSingularStruct(),
	}
}

func maskStructSelectToProto(m expr.MaskStructSelect) *proto.Expression_MaskExpression_StructSelect {
	items := make([]*proto.Expression_MaskExpression_StructItem, len(m))
	for i := range m {
		items[i] = maskStructItemToProto(&m[i])
	}
	return &proto.Expression_MaskExpression_StructSelect{StructItems: items}
}

func maskSelectToProto(s expr.MaskSelect) *proto.Expression_MaskExpression_Select {
	if s == nil {
		return nil
	}
	switch s := s.(type) {
	case expr.MaskStructSelect:
		return &proto.Expression_MaskExpression_Select{
			Type: &proto.Expression_MaskExpression_Select_Struct{Struct: maskStructSelectToProto(s)},
		}
	case *expr.MaskListSelect:
		return maskListSelectToProto(s)
	case *expr.MaskMapSelect:
		return maskMapSelectToProto(s)
	default:
		panic(fmt.Sprintf("wire: unhandled mask selection %T", s))
	}
}

func maskStructItemToProto(m *expr.MaskStructItem) *proto.Expression_MaskExpression_StructItem {
	var child *proto.Expression_MaskExpression_Select
	if c := m.Child(); c != nil {
		child = maskSelectToProto(c)
	}
	return &proto.Expression_MaskExpression_StructItem{
		Field: m.Field(),
		Child: child,
	}
}

func maskListSelectToProto(m *expr.MaskListSelect) *proto.Expression_MaskExpression_Select {
	sel := m.Selection()
	items := make([]*proto.Expression_MaskExpression_ListSelect_ListSelectItem, len(sel))
	for i, s := range sel {
		items[i] = maskListSelectItemToProto(s)
	}
	return &proto.Expression_MaskExpression_Select{
		Type: &proto.Expression_MaskExpression_Select_List{
			List: &proto.Expression_MaskExpression_ListSelect{
				Selection: items,
				Child:     maskSelectToProto(m.Child()),
			},
		},
	}
}

func maskListSelectItemToProto(s expr.MaskListSelectItem) *proto.Expression_MaskExpression_ListSelect_ListSelectItem {
	switch s := s.(type) {
	case *expr.MaskListElement:
		return &proto.Expression_MaskExpression_ListSelect_ListSelectItem{
			Type: &proto.Expression_MaskExpression_ListSelect_ListSelectItem_Item{
				Item: &proto.Expression_MaskExpression_ListSelect_ListSelectItem_ListElement{
					Field: s.GetField(),
				},
			},
		}
	case *expr.MaskListSlice:
		start, end := s.GetBounds()
		return &proto.Expression_MaskExpression_ListSelect_ListSelectItem{
			Type: &proto.Expression_MaskExpression_ListSelect_ListSelectItem_Slice{
				Slice: &proto.Expression_MaskExpression_ListSelect_ListSelectItem_ListSlice{
					Start: start,
					End:   end,
				},
			},
		}
	default:
		panic(fmt.Sprintf("wire: unhandled mask selection %T", s))
	}
}

func maskMapSelectToProto(m *expr.MaskMapSelect) *proto.Expression_MaskExpression_Select {
	mapSelect := &proto.Expression_MaskExpression_Select_Map{
		Map: &proto.Expression_MaskExpression_MapSelect{
			Child: maskSelectToProto(m.Child()),
		},
	}

	switch m.KeyKind() {
	case expr.MapSelectKey:
		mapSelect.Map.Select = &proto.Expression_MaskExpression_MapSelect_Key{
			Key: &proto.Expression_MaskExpression_MapSelect_MapKey{MapKey: m.Key()},
		}
	case expr.MapSelectExpr:
		mapSelect.Map.Select = &proto.Expression_MaskExpression_MapSelect_Expression{
			Expression: &proto.Expression_MaskExpression_MapSelect_MapKeyExpression{MapKeyExpression: m.Key()},
		}
	default:
		panic(fmt.Sprintf("wire: unhandled mask map selection kind %d", m.KeyKind()))
	}

	return &proto.Expression_MaskExpression_Select{Type: mapSelect}
}

// FieldReferenceToProto encodes a field reference as its protobuf message.
func FieldReferenceToProto(f *expr.FieldReference) *proto.Expression {
	return &proto.Expression{
		RexType: &proto.Expression_Selection{Selection: fieldReferenceRefToProto(f)},
	}
}

func fieldReferenceRefToProto(f *expr.FieldReference) *proto.Expression_FieldReference {
	ret := &proto.Expression_FieldReference{}
	switch r := f.Reference.(type) {
	case expr.ReferenceSegment:
		ret.ReferenceType = &proto.Expression_FieldReference_DirectReference{
			DirectReference: RefSegmentToProto(r),
		}
	case *expr.MaskExpression:
		ret.ReferenceType = &proto.Expression_FieldReference_MaskedReference{
			MaskedReference: MaskExpressionToProto(r),
		}
	}

	if f.Root != expr.RootReference {
		switch r := f.Root.(type) {
		case expr.Expression:
			ret.RootType = &proto.Expression_FieldReference_Expression{
				Expression: ExprToProto(r),
			}
		case expr.OuterReference:
			ret.RootType = &proto.Expression_FieldReference_OuterReference_{
				OuterReference: &proto.Expression_FieldReference_OuterReference{
					StepsOut: uint32(r),
				},
			}
		case expr.LambdaParameterReference:
			ret.RootType = &proto.Expression_FieldReference_LambdaParameterReference_{
				LambdaParameterReference: &proto.Expression_FieldReference_LambdaParameterReference{
					StepsOut: r.StepsOut,
				},
			}
		}
	} else {
		ret.RootType = &proto.Expression_FieldReference_RootReference_{
			RootReference: &proto.Expression_FieldReference_RootReference{},
		}
	}

	return ret
}

// RefSegmentFromProto decodes a reference segment from its protobuf message.
func RefSegmentFromProto(p *proto.Expression_ReferenceSegment) (expr.ReferenceSegment, error) {
	if p == nil {
		return nil, nil
	}
	if err := requireProtoOneof(p.ProtoReflect(), "reference_type"); err != nil {
		return nil, fmt.Errorf("%w: reference segment: %v", substraitgo.ErrInvalidExpr, err)
	}
	switch seg := p.ReferenceType.(type) {
	case *proto.Expression_ReferenceSegment_MapKey_:
		key, err := LiteralFromProto(seg.MapKey.MapKey)
		if err != nil {
			return nil, fmt.Errorf("map reference key: %w", err)
		}
		child, err := RefSegmentFromProto(seg.MapKey.Child)
		if err != nil {
			return nil, err
		}
		return &expr.MapKeyRef{MapKey: key, Child: child}, nil
	case *proto.Expression_ReferenceSegment_StructField_:
		child, err := RefSegmentFromProto(seg.StructField.Child)
		if err != nil {
			return nil, err
		}
		return &expr.StructFieldRef{Field: seg.StructField.Field, Child: child}, nil
	case *proto.Expression_ReferenceSegment_ListElement_:
		child, err := RefSegmentFromProto(seg.ListElement.Child)
		if err != nil {
			return nil, err
		}
		return &expr.ListElementRef{Offset: seg.ListElement.Offset, Child: child}, nil
	}
	return nil, fmt.Errorf("%w: reference segment %T", substraitgo.ErrNotImplemented, p.ReferenceType)
}

// MaskExpressionFromProto decodes a well-formed mask expression from its protobuf
// message. It panics if a required selection or oneof payload is missing.
// RelFromProto and ExprFromProto report malformed mask errors without panicking.
func MaskExpressionFromProto(p *proto.Expression_MaskExpression) *expr.MaskExpression {
	out, err := maskExpressionFromProto(p)
	if err != nil {
		panic(err)
	}
	return out
}

func maskExpressionFromProto(p *proto.Expression_MaskExpression) (*expr.MaskExpression, error) {
	if p == nil {
		return nil, fmt.Errorf("%w: mask expression is missing", substraitgo.ErrInvalidExpr)
	}
	if p.Select == nil {
		return nil, fmt.Errorf("%w: mask expression requires a root struct selection", substraitgo.ErrInvalidExpr)
	}
	sel, err := maskStructSelectFromProto(p.Select)
	if err != nil {
		return nil, err
	}
	return expr.NewMaskExpression(sel, p.MaintainSingularStruct), nil
}

func maskStructSelectFromProto(p *proto.Expression_MaskExpression_StructSelect) (expr.MaskStructSelect, error) {
	items := make(expr.MaskStructSelect, len(p.StructItems))
	for i, item := range p.StructItems {
		if item == nil {
			return nil, fmt.Errorf("%w: mask struct item %d is missing", substraitgo.ErrInvalidExpr, i)
		}
		child, err := maskSelectFromProto(item.Child)
		if err != nil {
			return nil, fmt.Errorf("mask struct item %d: %w", i, err)
		}
		items[i] = expr.NewMaskStructItem(item.Field, child)
	}
	return items, nil
}

func maskSelectFromProto(p *proto.Expression_MaskExpression_Select) (expr.MaskSelect, error) {
	if p == nil {
		return nil, nil
	}
	switch s := p.Type.(type) {
	case *proto.Expression_MaskExpression_Select_Struct:
		if s == nil || s.Struct == nil {
			return nil, fmt.Errorf("%w: mask struct selection is missing", substraitgo.ErrInvalidExpr)
		}
		return maskStructSelectFromProto(s.Struct)
	case *proto.Expression_MaskExpression_Select_List:
		if s == nil || s.List == nil {
			return nil, fmt.Errorf("%w: mask list selection is missing", substraitgo.ErrInvalidExpr)
		}
		selection := make([]expr.MaskListSelectItem, len(s.List.Selection))
		for i, sel := range s.List.Selection {
			if sel == nil {
				return nil, fmt.Errorf("%w: mask list selection item %d is missing", substraitgo.ErrInvalidExpr, i)
			}
			item, err := maskListSelectItemFromProto(sel)
			if err != nil {
				return nil, fmt.Errorf("mask list selection item %d: %w", i, err)
			}
			selection[i] = item
		}
		child, err := maskSelectFromProto(s.List.Child)
		if err != nil {
			return nil, fmt.Errorf("mask list child: %w", err)
		}
		return expr.NewMaskListSelect(selection, child), nil
	case *proto.Expression_MaskExpression_Select_Map:
		if s == nil || s.Map == nil {
			return nil, fmt.Errorf("%w: mask map selection is missing", substraitgo.ErrInvalidExpr)
		}
		child, err := maskSelectFromProto(s.Map.Child)
		if err != nil {
			return nil, fmt.Errorf("mask map child: %w", err)
		}

		switch sk := s.Map.Select.(type) {
		case *proto.Expression_MaskExpression_MapSelect_Expression:
			if sk == nil || sk.Expression == nil {
				return nil, fmt.Errorf("%w: mask map key expression is missing", substraitgo.ErrInvalidExpr)
			}
			return expr.NewMaskMapSelect(expr.MapSelectExpr, sk.Expression.MapKeyExpression, child), nil
		case *proto.Expression_MaskExpression_MapSelect_Key:
			if sk == nil || sk.Key == nil {
				return nil, fmt.Errorf("%w: mask map key is missing", substraitgo.ErrInvalidExpr)
			}
			return expr.NewMaskMapSelect(expr.MapSelectKey, sk.Key.MapKey, child), nil
		default:
			return nil, fmt.Errorf("%w: mask map selection requires a key or expression", substraitgo.ErrInvalidExpr)
		}
	default:
		return nil, fmt.Errorf("%w: mask selection requires a type", substraitgo.ErrInvalidExpr)
	}
}

func maskListSelectItemFromProto(p *proto.Expression_MaskExpression_ListSelect_ListSelectItem) (expr.MaskListSelectItem, error) {
	switch s := p.Type.(type) {
	case *proto.Expression_MaskExpression_ListSelect_ListSelectItem_Item:
		if s == nil || s.Item == nil {
			return nil, fmt.Errorf("%w: mask list element is missing", substraitgo.ErrInvalidExpr)
		}
		return &expr.MaskListElement{Field: s.Item.Field}, nil
	case *proto.Expression_MaskExpression_ListSelect_ListSelectItem_Slice:
		if s == nil || s.Slice == nil {
			return nil, fmt.Errorf("%w: mask list slice is missing", substraitgo.ErrInvalidExpr)
		}
		return &expr.MaskListSlice{Start: s.Slice.Start, End: s.Slice.End}, nil
	default:
		return nil, fmt.Errorf("%w: mask list selection item requires a type", substraitgo.ErrInvalidExpr)
	}
}

// FieldReferenceFromProto decodes a field reference from its protobuf message.
func FieldReferenceFromProto(p *proto.Expression_FieldReference, baseSchema *types.RecordType, reg expr.ExtensionRegistry) (*expr.FieldReference, error) {
	var (
		ref       expr.Reference
		root      expr.RootRefType
		knownType types.Type
		err       error
	)

	switch rt := p.RootType.(type) {
	case *proto.Expression_FieldReference_Expression:
		if root, err = ExprFromProto(rt.Expression, baseSchema, reg); err != nil {
			return nil, err
		}
	case *proto.Expression_FieldReference_OuterReference_:
		root = expr.OuterReference(rt.OuterReference.StepsOut)
	case *proto.Expression_FieldReference_RootReference_:
		root = expr.RootReference
	case *proto.Expression_FieldReference_LambdaParameterReference_:
		root = expr.LambdaParameterReference{StepsOut: rt.LambdaParameterReference.StepsOut}
	}

	switch rt := p.ReferenceType.(type) {
	case *proto.Expression_FieldReference_DirectReference:
		refseg, err := RefSegmentFromProto(rt.DirectReference)
		if err != nil {
			return nil, err
		}
		if refseg == nil {
			return nil, fmt.Errorf("%w: direct reference is missing its segment", substraitgo.ErrInvalidExpr)
		}
		if root == expr.RootReference && baseSchema != nil {
			baseType := baseSchema.AsStructType()
			knownType, err = refseg.GetType(baseType)
			if err != nil {
				return nil, err
			}
		} else if rootExpr, ok := root.(expr.Expression); ok {
			knownType, err = refseg.GetType(rootExpr.GetType())
			if err != nil {
				return nil, err
			}
		}

		ref = refseg

	case *proto.Expression_FieldReference_MaskedReference:
		if rt == nil {
			return nil, fmt.Errorf("%w: masked reference is missing", substraitgo.ErrInvalidExpr)
		}
		ref, err = maskExpressionFromProto(rt.MaskedReference)
		if err != nil {
			return nil, err
		}
	}

	return expr.NewFieldReference(root, ref, knownType), nil
}
