// SPDX-License-Identifier: Apache-2.0

package plan

import (
	"slices"
	"strconv"

	substraitgo "github.com/substrait-io/substrait-go/v10"
	"github.com/substrait-io/substrait-go/v10/expr"
	"github.com/substrait-io/substrait-go/v10/extensions"
	"github.com/substrait-io/substrait-go/v10/types"
	"google.golang.org/protobuf/types/known/anypb"
)

// MultiRel is a convenience interface representing any relation
// that takes an arbitrary number of inputs.
type MultiRel interface {
	Rel

	Inputs() []Rel
}

// BiRel is a convenience interface representing any relation that
// takes exactly two input relations such as joins.
type BiRel interface {
	Rel

	Left() Rel
	Right() Rel
}

// SingleInputRel is a convenience interface representing any relation
// that consists of exactly one input relation, such as a filter.
type SingleInputRel interface {
	Rel

	Input() Rel
}

// ReadRel is a scan operator of base data (physical or virtual) and
// allows filtering and projection of that underlying data.
type ReadRel interface {
	Rel

	BaseSchema() types.NamedStruct
	Filter() expr.Expression
	BestEffortFilter() expr.Expression
	Projection() *expr.MaskExpression
}

type baseReadRel struct {
	RelCommon

	baseSchema       types.NamedStruct
	filter           expr.Expression
	bestEffortFilter expr.Expression
	projection       *expr.MaskExpression
	advExtension     *extensions.AdvancedExtension
}

// NewBaseReadRel builds the base shared by all read relations. The returned
// value is opaque to callers outside this package and is only meant to be
// passed to one of the read-relation constructors below.
func NewBaseReadRel(common RelCommon, baseSchema types.NamedStruct, filter, bestEffortFilter expr.Expression, projection *expr.MaskExpression, advExtension *extensions.AdvancedExtension) baseReadRel {
	return baseReadRel{
		RelCommon:        common,
		baseSchema:       baseSchema,
		filter:           filter,
		bestEffortFilter: bestEffortFilter,
		projection:       projection,
		advExtension:     advExtension,
	}
}

func (b *baseReadRel) directOutputSchema() types.RecordType {
	return *types.NewRecordTypeFromStruct(b.baseSchema.Struct)
}

func (b *baseReadRel) RecordType() types.RecordType {
	return b.remap(b.directOutputSchema())
}

func (b *baseReadRel) BaseSchema() types.NamedStruct                       { return b.baseSchema }
func (b *baseReadRel) Filter() expr.Expression                             { return b.filter }
func (b *baseReadRel) BestEffortFilter() expr.Expression                   { return b.bestEffortFilter }
func (b *baseReadRel) Projection() *expr.MaskExpression                    { return b.projection }
func (b *baseReadRel) GetAdvancedExtension() *extensions.AdvancedExtension { return b.advExtension }
func (b *baseReadRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := b.advExtension
	b.advExtension = advExtension
	return existing
}

func (b *baseReadRel) SetProjection(p *expr.MaskExpression) {
	b.projection = p
}

func (b *baseReadRel) GetInputs() []Rel {
	return []Rel{}
}

func (b *baseReadRel) copyExpressions(rewriteFunc RewriteFunc) ([]expr.Expression, error) {
	filter, err := rewriteFunc(b.filter)
	if err != nil {
		return nil, err
	}
	bestEffortFilter, err := rewriteFunc(b.bestEffortFilter)
	if err != nil {
		return nil, err
	}
	return []expr.Expression{filter, bestEffortFilter}, nil
}

func (b *baseReadRel) getExpressions() []expr.Expression {
	return []expr.Expression{b.filter, b.bestEffortFilter}
}

func (b *baseReadRel) updateFilters(filters []expr.Expression) {
	b.filter, b.bestEffortFilter = filters[0], filters[1]
}

// isSequentialFromZero checks if the given slice of integers is a sequence starting from zero
// where each element in the slice is equal to its index.
func isSequentialFromZero(order []int32) bool {
	for x, i := range order {
		if i != int32(x) {
			return false
		}
	}
	return true
}

// RemapHelper implements the core functionality of RemapHelper for relations.
func RemapHelper(r Rel, mapping []int32) (Rel, error) {
	newRel, err := r.Copy(r.GetInputs()...)
	if err != nil {
		return nil, err
	}
	if len(mapping) == 0 {
		newRel.setMapping([]int32{})
		return newRel, nil
	}
	nOutput := r.RecordType().FieldCount()
	oldMapping := r.OutputMapping()
	newMapping := make([]int32, 0, len(mapping))
	for _, idx := range mapping {
		if idx < 0 || idx >= nOutput {
			return nil, errOutputMappingOutOfRange
		}
		if len(oldMapping) > 0 {
			newMapping = append(newMapping, oldMapping[idx])
		} else {
			newMapping = append(newMapping, idx)
		}
	}
	if len(newMapping) == int(r.directOutputSchema().FieldCount()) && isSequentialFromZero(newMapping) {
		newRel.setMapping(nil)
	} else {
		newRel.setMapping(newMapping)
	}
	return newRel, nil
}

// NamedTableReadRel is a named scan of a base table. The list of strings
// that make up the names are to represent namespacing (e.g. mydb.mytable).
// This assumes a shared catalog between systems exchanging a message.
type NamedTableReadRel struct {
	baseReadRel

	names        []string
	advExtension *extensions.AdvancedExtension
}

// NewNamedTableReadRel constructs a named-table read without validating its inputs.
// Use it at your own risk; prefer Builder.NamedScan for new reads. (issue #358)
func NewNamedTableReadRel(base baseReadRel, names []string, advExtension *extensions.AdvancedExtension) *NamedTableReadRel {
	return &NamedTableReadRel{baseReadRel: base, names: names, advExtension: advExtension}
}

func (n *NamedTableReadRel) Names() []string { return n.names }

func (n *NamedTableReadRel) NamedTableAdvancedExtension() *extensions.AdvancedExtension {
	return n.advExtension
}

func (n *NamedTableReadRel) RecordType() types.RecordType {
	return n.remap(n.directOutputSchema())
}

func (n *NamedTableReadRel) Copy(_ ...Rel) (Rel, error) {
	return n, nil
}

func (n *NamedTableReadRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, _ ...Rel) (Rel, error) {
	newExprs, err := n.copyExpressions(rewriteFunc)
	if err != nil {
		return nil, err
	}
	if slices.Equal(newExprs, n.getExpressions()) {
		return n, nil
	}
	nt := *n
	nt.updateFilters(newExprs)
	return &nt, nil
}

func (n *NamedTableReadRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(n, mapping)
}

// VirtualTableReadRel represents a table composed of literals.
type VirtualTableReadRel struct {
	baseReadRel

	values []expr.VirtualTableExpressionValue
}

// NewVirtualTableReadRel assembles a VirtualTableReadRel from already-decoded
// parts, without the validation the plan Builder performs. Prefer the Builder for
// new relations. (issue #358)
func NewVirtualTableReadRel(base baseReadRel, values []expr.VirtualTableExpressionValue) *VirtualTableReadRel {
	return &VirtualTableReadRel{baseReadRel: base, values: values}
}

func (v *VirtualTableReadRel) Values() []expr.VirtualTableExpressionValue {
	return v.values
}

func (v *VirtualTableReadRel) Copy(_ ...Rel) (Rel, error) {
	return v, nil
}

func (v *VirtualTableReadRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, _ ...Rel) (Rel, error) {
	newExprs, err := v.copyExpressions(rewriteFunc)
	if err != nil {
		return nil, err
	}
	if slices.Equal(newExprs, v.getExpressions()) {
		return v, nil
	}
	vtr := *v
	vtr.updateFilters(newExprs)
	valuesUnchanged := true
	newValues := make([]expr.VirtualTableExpressionValue, len(v.values))
	for i, val := range v.values {
		newExprs := make([]expr.Expression, len(val))
		for j, e := range val {
			newExpr, err := rewriteFunc(e)
			if err != nil {
				return nil, err
			}
			valuesUnchanged = valuesUnchanged && newExpr.Equals(e)
			newExprs[j] = newExpr
		}
		newValues[i] = newExprs
	}
	if !valuesUnchanged {
		vtr.values = newValues
	}
	return &vtr, nil
}

func (v *VirtualTableReadRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(v, mapping)
}

// ExtensionTableReadRel is a stub type that can be used to extend
// and introduce new table types outside the specification by utilizing
// protobuf Any type.
type ExtensionTableReadRel struct {
	baseReadRel

	detail *anypb.Any
}

// NewExtensionTableReadRel constructs an extension-table read without validating
// its inputs. Use it at your own risk; prefer Builder.ExtensionTable for new reads. (issue #358)
func NewExtensionTableReadRel(base baseReadRel, detail *anypb.Any) *ExtensionTableReadRel {
	return &ExtensionTableReadRel{baseReadRel: base, detail: detail}
}

func (e *ExtensionTableReadRel) Detail() *anypb.Any { return e.detail }

func (e *ExtensionTableReadRel) Copy(_ ...Rel) (Rel, error) {
	return e, nil
}

func (e *ExtensionTableReadRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, _ ...Rel) (Rel, error) {
	newExprs, err := e.copyExpressions(rewriteFunc)
	if err != nil {
		return nil, err
	}
	if slices.Equal(newExprs, e.getExpressions()) {
		return e, nil
	}
	etr := *e
	etr.updateFilters(newExprs)
	return &etr, nil
}

func (e *ExtensionTableReadRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(e, mapping)
}

type (
	SnapshotId        string
	SnapshotTimestamp int64

	IcebergSnapshot interface {
		isSnapshot()
	}
)

func (SnapshotId) isSnapshot()        {}
func (SnapshotTimestamp) isSnapshot() {}

type (
	Direct struct {
		MetadataUri string
		SnapshotTimestamp
		SnapshotId
	}

	IcebergTableType interface {
		isTableType()
	}
)

func (*Direct) isTableType() {}

// IcebergTableReadRel is a scan on iceberg table.
type IcebergTableReadRel struct {
	baseReadRel

	tableType    IcebergTableType
	advExtension *extensions.AdvancedExtension
}

// NewIcebergTableReadRel assembles an IcebergTableReadRel from already-decoded
// parts, without the validation the plan Builder performs. Prefer the Builder for
// new relations. (issue #358)
func NewIcebergTableReadRel(base baseReadRel, tableType IcebergTableType) *IcebergTableReadRel {
	return &IcebergTableReadRel{baseReadRel: base, tableType: tableType}
}

func (n *IcebergTableReadRel) NamedTableAdvancedExtension() *extensions.AdvancedExtension {
	return n.advExtension
}

func (n *IcebergTableReadRel) TableType() IcebergTableType { return n.tableType }

func (n *IcebergTableReadRel) RecordType() types.RecordType {
	return n.remap(n.directOutputSchema())
}

func (n *IcebergTableReadRel) Copy(_ ...Rel) (Rel, error) {
	return n, nil
}

func (n *IcebergTableReadRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, _ ...Rel) (Rel, error) {
	newExprs, err := n.copyExpressions(rewriteFunc)
	if err != nil {
		return nil, err
	}
	if slices.Equal(newExprs, n.getExpressions()) {
		return n, nil
	}
	nt := *n
	nt.updateFilters(newExprs)
	return &nt, nil
}

func (n *IcebergTableReadRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(n, mapping)
}

// PathType is the type of a LocalFileReadRel's uris.
type PathType int8

const (
	// A uri that can refer to either a single folder or a single file
	URIPath PathType = iota
	// A URI where the path portion is a glob expression that can
	// identify zero or more paths. Consumers should support
	// POSIX syntax. The recursive globstar (**) may not be supported.
	URIPathGlob
	// A URI that refers to a single file.
	URIFile
	// A URI that refers to a single folder.
	URIFolder
)

type (
	ParquetReadOptions   struct{}
	ArrowReadOptions     struct{}
	OrcReadOptions       struct{}
	DwrfReadOptions      struct{}
	ExtensionReadOptions anypb.Any

	FileFormat interface {
		isFileFormat()
	}
)

func (*ParquetReadOptions) isFileFormat()   {}
func (*ArrowReadOptions) isFileFormat()     {}
func (*OrcReadOptions) isFileFormat()       {}
func (*DwrfReadOptions) isFileFormat()      {}
func (*ExtensionReadOptions) isFileFormat() {}

// FileOrFiles represents the contents of a LocalFiles table. Many files
// consist of indivisible chunks (e.g. parquet row groups or CSV rows).
// If a slice partially selects an indivisible chunk then the consumer
// should employ some rule to decide which slice to include the chunk in.
// (e.g. include it in the slice that contains the midpoint of the chunk).
type FileOrFiles struct {
	PathType PathType
	Path     string
	// PartIndex is the index of the partition that this item belongs to
	PartIndex uint64
	// Start and Len are the start position and length of bytes to
	// read from this item.
	Start, Len uint64

	Format FileFormat
}

// LocalFileReadRel represents a list of files in input of a scan operation.
type LocalFileReadRel struct {
	baseReadRel

	items        []FileOrFiles
	advExtension *extensions.AdvancedExtension
}

// NewLocalFileReadRel constructs a local-file read without validating its inputs.
// Use it at your own risk. (issue #358)
func NewLocalFileReadRel(base baseReadRel, items []FileOrFiles, advExtension *extensions.AdvancedExtension) *LocalFileReadRel {
	return &LocalFileReadRel{baseReadRel: base, items: items, advExtension: advExtension}
}

func (lf *LocalFileReadRel) Item(i int) FileOrFiles {
	return lf.items[i]
}

func (lf *LocalFileReadRel) Items() []FileOrFiles { return lf.items }

func (lf *LocalFileReadRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return lf.advExtension
}

// ReadRelAdvancedExtension returns the advanced extension on the enclosing read
// relation, which GetAdvancedExtension shadows with the local-files one.
func (lf *LocalFileReadRel) ReadRelAdvancedExtension() *extensions.AdvancedExtension {
	return lf.baseReadRel.GetAdvancedExtension()
}

func (lf *LocalFileReadRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := lf.advExtension
	lf.advExtension = advExtension
	return existing
}

func (lf *LocalFileReadRel) Copy(_ ...Rel) (Rel, error) {
	return lf, nil
}

func (lf *LocalFileReadRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, _ ...Rel) (Rel, error) {
	newExprs, err := lf.copyExpressions(rewriteFunc)
	if err != nil {
		return nil, err
	}
	if slices.Equal(newExprs, lf.getExpressions()) {
		return lf, nil
	}
	lfr := *lf
	lfr.updateFilters(newExprs)
	return &lfr, nil
}

func (lf *LocalFileReadRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(lf, mapping)
}

// ProjectRel represents calculated expressions of fields (e.g. a+b),
// the OutputMapping will be used to represent classical relational
// projections.
type ProjectRel struct {
	RelCommon

	input        Rel
	exprs        []expr.Expression
	advExtension *extensions.AdvancedExtension
}

// NewProjectRel assembles a ProjectRel from already-decoded parts, without the
// validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewProjectRel(input Rel, exprs []expr.Expression, common RelCommon, advExtension *extensions.AdvancedExtension) *ProjectRel {
	return &ProjectRel{RelCommon: common, input: input, exprs: exprs, advExtension: advExtension}
}

func (p *ProjectRel) directOutputSchema() types.RecordType {
	initial := p.input.RecordType()
	output := slices.Grow(slices.Clone(initial.Types()), len(p.exprs))

	for _, e := range p.exprs {
		output = append(output, e.GetType())
	}

	return *types.NewRecordTypeFromTypes(output)
}
func (p *ProjectRel) RecordType() types.RecordType {
	return p.remap(p.directOutputSchema())
}
func (p *ProjectRel) Input() Rel                     { return p.input }
func (p *ProjectRel) Expressions() []expr.Expression { return p.exprs }
func (p *ProjectRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return p.advExtension
}
func (p *ProjectRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := p.advExtension
	p.advExtension = advExtension
	return existing
}

func (p *ProjectRel) GetInputs() []Rel {
	return []Rel{p.input}
}

func (p *ProjectRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	proj := *p
	proj.input = newInputs[0]
	return &proj, nil
}

func (p *ProjectRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	var err error
	exprs := make([]expr.Expression, len(p.exprs))
	for i, e := range p.exprs {
		if exprs[i], err = rewriteFunc(e); err != nil {
			return nil, err
		}
	}
	if slices.Equal(exprs, p.exprs) && slices.Equal(newInputs, p.GetInputs()) {
		return p, nil
	}
	proj := *p
	proj.input = newInputs[0]
	proj.exprs = exprs
	return &proj, nil
}

func (p *ProjectRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(p, mapping)
}

var defFilter = expr.NewPrimitiveLiteral(true, false)

// JoinType indicates the semantics of a JoinRel (inner, outer, semi, etc.).
type JoinType int32

const (
	JoinTypeUnspecified JoinType = 0
	JoinTypeInner       JoinType = 1
	JoinTypeOuter       JoinType = 2
	JoinTypeLeft        JoinType = 3
	JoinTypeRight       JoinType = 4
	JoinTypeLeftSemi    JoinType = 5
	JoinTypeLeftAnti    JoinType = 6
	JoinTypeLeftSingle  JoinType = 7
	JoinTypeRightSemi   JoinType = 8
	JoinTypeRightAnti   JoinType = 9
	JoinTypeRightSingle JoinType = 10
	JoinTypeLeftMark    JoinType = 11
	JoinTypeRightMark   JoinType = 12
)

// String returns the protobuf enum name for the join type.
func (j JoinType) String() string {
	switch j {
	case JoinTypeUnspecified:
		return "JOIN_TYPE_UNSPECIFIED"
	case JoinTypeInner:
		return "JOIN_TYPE_INNER"
	case JoinTypeOuter:
		return "JOIN_TYPE_OUTER"
	case JoinTypeLeft:
		return "JOIN_TYPE_LEFT"
	case JoinTypeRight:
		return "JOIN_TYPE_RIGHT"
	case JoinTypeLeftSemi:
		return "JOIN_TYPE_LEFT_SEMI"
	case JoinTypeLeftAnti:
		return "JOIN_TYPE_LEFT_ANTI"
	case JoinTypeLeftSingle:
		return "JOIN_TYPE_LEFT_SINGLE"
	case JoinTypeRightSemi:
		return "JOIN_TYPE_RIGHT_SEMI"
	case JoinTypeRightAnti:
		return "JOIN_TYPE_RIGHT_ANTI"
	case JoinTypeRightSingle:
		return "JOIN_TYPE_RIGHT_SINGLE"
	case JoinTypeLeftMark:
		return "JOIN_TYPE_LEFT_MARK"
	case JoinTypeRightMark:
		return "JOIN_TYPE_RIGHT_MARK"
	default:
		return strconv.Itoa(int(j))
	}
}

// JoinRel is a binary Join relational operator representing left-join-right,
// including various join types, a join condition and a post join filter expr.
type JoinRel struct {
	RelCommon

	left, right    Rel
	expr           expr.Expression
	postJoinFilter expr.Expression
	joinType       JoinType
	advExtension   *extensions.AdvancedExtension
}

// NewJoinRel assembles a JoinRel from already-decoded parts, without the
// validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewJoinRel(left, right Rel, joinType JoinType, cond, postJoinFilter expr.Expression, common RelCommon, advExtension *extensions.AdvancedExtension) *JoinRel {
	return &JoinRel{
		RelCommon:      common,
		left:           left,
		right:          right,
		expr:           cond,
		postJoinFilter: postJoinFilter,
		joinType:       joinType,
		advExtension:   advExtension,
	}
}

func (j *JoinRel) directOutputSchema() types.RecordType {
	var typeList []types.Type
	switch j.joinType {
	case JoinTypeInner:
		return j.JoinedRecordType()
	case JoinTypeLeftSemi:
		return j.left.RecordType()
	case JoinTypeOuter:
		return nullableRecordType(j.left.RecordType()).Concat(nullableRecordType(j.right.RecordType()))
	case JoinTypeLeft, JoinTypeLeftSingle:
		return j.left.RecordType().Concat(nullableRecordType(j.right.RecordType()))
	case JoinTypeRight, JoinTypeRightSingle:
		return nullableRecordType(j.left.RecordType()).Concat(j.right.RecordType())
	case JoinTypeLeftAnti:
		typeList = j.left.RecordType().Types()
	case JoinTypeRightSemi, JoinTypeRightAnti:
		return j.right.RecordType()
	case JoinTypeLeftMark, JoinTypeRightMark:
		input := j.left
		if j.joinType == JoinTypeRightMark {
			input = j.right
		}
		mark := &types.BooleanType{Nullability: types.NullabilityNullable}
		fields := slices.Concat(input.RecordType().Types(), []types.Type{mark})
		return *types.NewRecordTypeFromTypes(fields)
	}

	return *types.NewRecordTypeFromTypes(typeList)
}

func (j *JoinRel) RecordType() types.RecordType {
	return j.remap(j.directOutputSchema())
}

// DirectOutputSchema is the join's output schema before emit. Decoders bind the
// post-join filter against it.
func (j *JoinRel) DirectOutputSchema() types.RecordType {
	return j.directOutputSchema()
}

func (j *JoinRel) JoinedRecordType() types.RecordType {
	return j.left.RecordType().Concat(j.right.RecordType())
}

func (j *JoinRel) Left() Rel             { return j.left }
func (j *JoinRel) Right() Rel            { return j.right }
func (j *JoinRel) Expr() expr.Expression { return j.expr }
func (j *JoinRel) PostJoinFilter() expr.Expression {
	if j.postJoinFilter == nil {
		return defFilter
	}
	return j.postJoinFilter
}
func (j *JoinRel) RawPostJoinFilter() expr.Expression { return j.postJoinFilter }
func (j *JoinRel) Type() JoinType                     { return j.joinType }
func (j *JoinRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return j.advExtension
}
func (j *JoinRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := j.advExtension
	j.advExtension = advExtension
	return existing
}

func (j *JoinRel) GetInputs() []Rel {
	return []Rel{j.left, j.right}
}

func (j *JoinRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 2 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	join := *j
	join.left, join.right = newInputs[0], newInputs[1]
	return &join, nil
}

func (j *JoinRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 2 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	var err error
	currExprs := []expr.Expression{j.expr, j.postJoinFilter}
	exprs := make([]expr.Expression, 2)
	for i, e := range currExprs {
		if exprs[i], err = rewriteFunc(e); err != nil {
			return nil, err
		}
	}
	if slices.Equal(exprs, currExprs) && slices.Equal(newInputs, j.GetInputs()) {
		return j, nil
	}
	join := *j
	join.left, join.right = newInputs[0], newInputs[1]
	join.expr, join.postJoinFilter = exprs[0], exprs[1]
	return &join, nil
}

func (j *JoinRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(j, mapping)
}

// CrossRel is a cartesian product relational operator of two tables.
type CrossRel struct {
	RelCommon

	left, right  Rel
	advExtension *extensions.AdvancedExtension
}

// NewCrossRel assembles a CrossRel from already-decoded parts, without the
// validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewCrossRel(left, right Rel, common RelCommon, advExtension *extensions.AdvancedExtension) *CrossRel {
	return &CrossRel{RelCommon: common, left: left, right: right, advExtension: advExtension}
}

func (c *CrossRel) directOutputSchema() types.RecordType {
	return c.left.RecordType().Concat(c.right.RecordType())
}
func (c *CrossRel) RecordType() types.RecordType {
	return c.remap(c.directOutputSchema())
}
func (c *CrossRel) Left() Rel  { return c.left }
func (c *CrossRel) Right() Rel { return c.right }
func (c *CrossRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return c.advExtension
}
func (c *CrossRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := c.advExtension
	c.advExtension = advExtension
	return existing
}

func (c *CrossRel) GetInputs() []Rel {
	return []Rel{c.left, c.right}
}

func (c *CrossRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 2 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	cross := *c
	cross.left, cross.right = newInputs[0], newInputs[1]
	return &cross, nil
}

func (c *CrossRel) CopyWithExpressionRewrite(_ RewriteFunc, newInputs ...Rel) (Rel, error) {
	if slices.Equal(newInputs, c.GetInputs()) {
		return c, nil
	}
	return c.Copy(newInputs...)
}

func (c *CrossRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(c, mapping)
}

// FetchRel is a relational operator representing LIMIT/OFFSET or
// TOP type semantics.
type FetchRel struct {
	RelCommon

	input         Rel
	offset, count expr.Expression
	advExtension  *extensions.AdvancedExtension
}

// NewFetchRel assembles a FetchRel from already-decoded parts, without the
// validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewFetchRel(input Rel, offset, count expr.Expression, common RelCommon, advExtension *extensions.AdvancedExtension) *FetchRel {
	return &FetchRel{RelCommon: common, input: input, offset: offset, count: count, advExtension: advExtension}
}

func (f *FetchRel) directOutputSchema() types.RecordType { return f.input.RecordType() }
func (f *FetchRel) RecordType() types.RecordType {
	return f.remap(f.directOutputSchema())
}
func (f *FetchRel) Input() Rel { return f.input }

// Offset returns nil if no offset is set, otherwise returns the offset expression
func (f *FetchRel) Offset() expr.Expression { return f.offset }

// Count returns nil if no count is set, otherwise returns the count expression
func (f *FetchRel) Count() expr.Expression { return f.count }

func (f *FetchRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return f.advExtension
}
func (f *FetchRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := f.advExtension
	f.advExtension = advExtension
	return existing
}

func (f *FetchRel) GetInputs() []Rel {
	return []Rel{f.input}
}

func (f *FetchRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	fetch := *f
	fetch.input = newInputs[0]
	return &fetch, nil
}

func (f *FetchRel) CopyWithExpressionRewrite(rewrite RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}

	newOffset := f.offset
	if f.offset != nil {
		o, err := rewrite(f.offset)
		if err != nil {
			return nil, err
		}
		newOffset = o
	}

	newCount := f.count
	if f.count != nil {
		c, err := rewrite(f.count)
		if err != nil {
			return nil, err
		}
		newCount = c
	}

	offsetUnchanged := f.offset == nil || newOffset == f.offset
	countUnchanged := f.count == nil || newCount == f.count
	if newInputs[0] == f.input && offsetUnchanged && countUnchanged {
		return f, nil
	}
	fetch := *f
	fetch.input = newInputs[0]
	fetch.offset = newOffset
	fetch.count = newCount
	return &fetch, nil
}

func (f *FetchRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(f, mapping)
}

type AggRelMeasure struct {
	measure *expr.AggregateFunction
	filter  expr.Expression
}

// NewAggRelMeasure builds a single aggregate measure with its optional filter. It
// mainly exists as a construction seam for decoding. (issue #358)
func NewAggRelMeasure(measure *expr.AggregateFunction, filter expr.Expression) AggRelMeasure {
	return AggRelMeasure{measure: measure, filter: filter}
}

func (am *AggRelMeasure) Measure() *expr.AggregateFunction { return am.measure }
func (am *AggRelMeasure) Filter() expr.Expression {
	if am.filter == nil {
		return defFilter
	}
	return am.filter
}

func (am *AggRelMeasure) RawFilter() expr.Expression { return am.filter }

// AggregateRel is a relational operator representing a GROUP BY aggregate.
type AggregateRel struct {
	RelCommon

	input               Rel
	measures            []AggRelMeasure
	groupingExpressions []expr.Expression
	groupingReferences  [][]uint32
	advExtension        *extensions.AdvancedExtension
}

// NewAggregateRel assembles an AggregateRel from already-decoded parts, without
// the validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewAggregateRel(input Rel, measures []AggRelMeasure, groupingExpressions []expr.Expression, groupingReferences [][]uint32, common RelCommon, advExtension *extensions.AdvancedExtension) *AggregateRel {
	return &AggregateRel{
		RelCommon:           common,
		input:               input,
		measures:            measures,
		groupingExpressions: groupingExpressions,
		groupingReferences:  groupingReferences,
		advExtension:        advExtension,
	}
}

func appearsInAllGroupingSets(idx uint32, sets [][]uint32) bool {
	for _, s := range sets {
		if !slices.Contains(s, idx) {
			return false
		}
	}
	return true
}

func (ar *AggregateRel) directOutputSchema() types.RecordType {
	extra := 0
	if len(ar.groupingReferences) > 1 {
		extra = 1
	}
	groupTypes := make([]types.Type, 0, len(ar.groupingExpressions)+len(ar.measures)+extra)
	for i, expression := range ar.groupingExpressions {
		typ := expression.GetType()
		if typ != nil && !appearsInAllGroupingSets(uint32(i), ar.groupingReferences) {
			typ = typ.WithNullability(types.NullabilityNullable)
		}
		groupTypes = append(groupTypes, typ)
	}

	for _, m := range ar.measures {
		groupTypes = append(groupTypes, m.measure.GetType())
	}

	if len(ar.groupingReferences) > 1 {
		groupTypes = append(groupTypes, &types.Int32Type{Nullability: types.NullabilityRequired})
	}

	return *types.NewRecordTypeFromTypes(groupTypes)
}

func (ar *AggregateRel) RecordType() types.RecordType {
	return ar.remap(ar.directOutputSchema())
}

func (ar *AggregateRel) Input() Rel { return ar.input }

func (ar *AggregateRel) GroupingExpressions() []expr.Expression { return ar.groupingExpressions }
func (ar *AggregateRel) GroupingReferences() [][]uint32         { return ar.groupingReferences }
func (ar *AggregateRel) Measures() []AggRelMeasure              { return ar.measures }
func (ar *AggregateRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return ar.advExtension
}
func (ar *AggregateRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := ar.advExtension
	ar.advExtension = advExtension
	return existing
}

func (ar *AggregateRel) GetInputs() []Rel {
	return []Rel{ar.input}
}

func (ar *AggregateRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	aggregate := *ar
	aggregate.input = newInputs[0]
	return &aggregate, nil
}

// ToBuilder returns an AggregateRelBuilder made from the current AggregateRel.
// Copies are made to avoid changes to the original data.
func (ar *AggregateRel) ToBuilder() *AggregateRelBuilder {
	newInput := ar.input
	newMeasures := make([]AggRelMeasure, len(ar.measures))
	copy(newMeasures, ar.measures)
	newGroupingExpressions := make([]expr.Expression, len(ar.groupingExpressions))
	copy(newGroupingExpressions, ar.groupingExpressions)
	newGroupingReferences := make([][]uint32, len(ar.groupingReferences))
	copy(newGroupingReferences, ar.groupingReferences)
	return &AggregateRelBuilder{
		input: newInput, measures: newMeasures,
		groupingExpressions: newGroupingExpressions, groupingReferences: newGroupingReferences}
}

func (ar *AggregateRel) rewriteAggregateFunc(rewriteFunc RewriteFunc, f *expr.AggregateFunction) (*expr.AggregateFunction, error) {
	if f == nil {
		return f, nil
	}
	newF := f.Clone()
	argsAreEqual := true
	for i := 0; i < f.NArgs(); i++ {
		arg := f.Arg(i)
		if exp, ok := arg.(expr.Expression); ok {
			var newExp expr.Expression
			var err error
			if newExp, err = rewriteFunc(exp); err != nil {
				return nil, err
			}
			newF.SetArg(i, newExp)
			argsAreEqual = argsAreEqual && exp == newExp
		}
	}
	if argsAreEqual {
		return f, nil
	}
	return newF, nil
}

func (ar *AggregateRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	var err error
	groupsAreEqual := true
	newGroupingExpressions := make([]expr.Expression, len(ar.groupingExpressions))
	for i, e := range ar.groupingExpressions {
		if newGroupingExpressions[i], err = rewriteFunc(e); err != nil {
			return nil, err
		}
		groupsAreEqual = groupsAreEqual && newGroupingExpressions[i] == e
	}
	measuresAreEqual := true
	newMeasures := make([]AggRelMeasure, len(ar.measures))
	for i, m := range ar.measures {
		if newMeasures[i].filter, err = rewriteFunc(m.filter); err != nil {
			return nil, err
		}
		if newMeasures[i].measure, err = ar.rewriteAggregateFunc(rewriteFunc, m.measure); err != nil {
			return nil, err
		}
		measuresAreEqual = measuresAreEqual && newMeasures[i].filter == m.filter && newMeasures[i].measure == m.measure
	}
	if groupsAreEqual && measuresAreEqual && newInputs[0] == ar.input {
		return ar, nil
	}
	aggregate := *ar
	aggregate.input = newInputs[0]
	aggregate.groupingExpressions = newGroupingExpressions
	aggregate.measures = newMeasures
	return &aggregate, nil
}

func (ar *AggregateRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(ar, mapping)
}

func (ar *AggregateRel) SetInput(input Rel) {
	ar.input = input
}

func (ar *AggregateRel) SetMeasures(measures []AggRelMeasure) {
	ar.measures = measures
}

func (ar *AggregateRel) SetGroupingExpressions(groupingExpressions []expr.Expression) {
	ar.groupingExpressions = groupingExpressions
}

func (ar *AggregateRel) SetGroupingReferences(groupingReferences [][]uint32) {
	ar.groupingReferences = groupingReferences
}

// SortRel is an ORDER BY relational operator, describing a base relation,
// it includes a list of fields to sort on.
type SortRel struct {
	RelCommon

	input        Rel
	sorts        []expr.SortField
	advExtension *extensions.AdvancedExtension
}

// NewSortRel assembles a SortRel from already-decoded parts, without the
// validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewSortRel(input Rel, sorts []expr.SortField, common RelCommon, advExtension *extensions.AdvancedExtension) *SortRel {
	return &SortRel{RelCommon: common, input: input, sorts: sorts, advExtension: advExtension}
}

func (sr *SortRel) directOutputSchema() types.RecordType { return sr.input.RecordType() }
func (sr *SortRel) RecordType() types.RecordType {
	return sr.remap(sr.directOutputSchema())
}
func (sr *SortRel) Input() Rel              { return sr.input }
func (sr *SortRel) Sorts() []expr.SortField { return sr.sorts }
func (sr *SortRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return sr.advExtension
}
func (sr *SortRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := sr.advExtension
	sr.advExtension = advExtension
	return existing
}

func (sr *SortRel) GetInputs() []Rel {
	return []Rel{sr.input}
}

func (sr *SortRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	proj := *sr
	proj.input = newInputs[0]
	return &proj, nil
}

func (sr *SortRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	var err error
	sortExpressionsAreEqual := true
	sorts := make([]expr.SortField, len(sr.sorts))
	for i, s := range sr.sorts {
		if sorts[i].Expr, err = rewriteFunc(s.Expr); err != nil {
			return nil, err
		}
		sortExpressionsAreEqual = sortExpressionsAreEqual && sorts[i].Expr == s.Expr
		sorts[i].Kind = s.Kind
	}
	if sortExpressionsAreEqual && newInputs[0] == sr.input {
		return sr, nil
	}
	sort := *sr
	sort.input = newInputs[0]
	sort.sorts = sorts
	return &sort, nil
}

func (sr *SortRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(sr, mapping)
}

// FilterRel is a relational operator capturing simple filters (
// as in the WHERE clause of a SQL query).
type FilterRel struct {
	RelCommon

	input        Rel
	cond         expr.Expression
	advExtension *extensions.AdvancedExtension
}

// NewFilterRel assembles a FilterRel from already-decoded parts, without the
// validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewFilterRel(input Rel, cond expr.Expression, common RelCommon, advExtension *extensions.AdvancedExtension) *FilterRel {
	return &FilterRel{RelCommon: common, input: input, cond: cond, advExtension: advExtension}
}

func (fr *FilterRel) directOutputSchema() types.RecordType { return fr.input.RecordType() }
func (fr *FilterRel) RecordType() types.RecordType {
	return fr.remap(fr.directOutputSchema())
}
func (fr *FilterRel) Input() Rel                 { return fr.input }
func (fr *FilterRel) Condition() expr.Expression { return fr.cond }
func (fr *FilterRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return fr.advExtension
}
func (fr *FilterRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := fr.advExtension
	fr.advExtension = advExtension
	return existing
}

func (fr *FilterRel) GetInputs() []Rel {
	return []Rel{fr.input}
}

func (fr *FilterRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	proj := *fr
	proj.input = newInputs[0]
	return &proj, nil
}

func (fr *FilterRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	cond, err := rewriteFunc(fr.cond)
	if err != nil {
		return nil, err
	}
	if newInputs[0] == fr.input && cond == fr.cond {
		return fr, nil
	}
	filter := *fr
	filter.input = newInputs[0]
	filter.cond = cond
	return &filter, nil
}

func (fr *FilterRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(fr, mapping)
}

// SetOp identifies the relational set operator applied by a SetRel.
type SetOp int32

const (
	SetOpUnspecified             SetOp = 0
	SetOpMinusPrimary            SetOp = 1
	SetOpMinusMultiset           SetOp = 2
	SetOpIntersectionPrimary     SetOp = 3
	SetOpIntersectionMultiset    SetOp = 4
	SetOpUnionDistinct           SetOp = 5
	SetOpUnionAll                SetOp = 6
	SetOpMinusPrimaryAll         SetOp = 7
	SetOpIntersectionMultisetAll SetOp = 8
)

// String returns the protobuf enum name for the set operation.
func (o SetOp) String() string {
	switch o {
	case SetOpUnspecified:
		return "SET_OP_UNSPECIFIED"
	case SetOpMinusPrimary:
		return "SET_OP_MINUS_PRIMARY"
	case SetOpMinusMultiset:
		return "SET_OP_MINUS_MULTISET"
	case SetOpIntersectionPrimary:
		return "SET_OP_INTERSECTION_PRIMARY"
	case SetOpIntersectionMultiset:
		return "SET_OP_INTERSECTION_MULTISET"
	case SetOpUnionDistinct:
		return "SET_OP_UNION_DISTINCT"
	case SetOpUnionAll:
		return "SET_OP_UNION_ALL"
	case SetOpMinusPrimaryAll:
		return "SET_OP_MINUS_PRIMARY_ALL"
	case SetOpIntersectionMultisetAll:
		return "SET_OP_INTERSECTION_MULTISET_ALL"
	default:
		return strconv.Itoa(int(o))
	}
}

// SetRel represents the relational set operators (intersection, union, etc.)
type SetRel struct {
	RelCommon

	inputs       []Rel
	op           SetOp
	advExtension *extensions.AdvancedExtension
}

// NewSetRel assembles a SetRel from already-decoded parts, without the
// validation the plan Builder performs. Prefer the Builder for new relations. (issue #358)
func NewSetRel(inputs []Rel, op SetOp, common RelCommon, advExtension *extensions.AdvancedExtension) *SetRel {
	return &SetRel{RelCommon: common, inputs: inputs, op: op, advExtension: advExtension}
}

func (s *SetRel) directOutputSchema() types.RecordType { return s.inputs[0].RecordType() }
func (s *SetRel) RecordType() types.RecordType {
	return s.remap(s.directOutputSchema())
}
func (s *SetRel) Inputs() []Rel { return s.inputs }
func (s *SetRel) Op() SetOp     { return s.op }
func (s *SetRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return s.advExtension
}
func (s *SetRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := s.advExtension
	s.advExtension = advExtension
	return existing
}

func (s *SetRel) GetInputs() []Rel {
	return s.inputs
}

func (s *SetRel) Copy(newInputs ...Rel) (Rel, error) {
	set := *s
	set.inputs = newInputs
	return &set, nil
}

func (s *SetRel) CopyWithExpressionRewrite(_ RewriteFunc, newInputs ...Rel) (Rel, error) {
	if slices.Equal(newInputs, s.GetInputs()) {
		return s, nil
	}
	return s.Copy(newInputs...)
}

func (s *SetRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(s, mapping)
}

// ExtensionRelDefinition provides flexibility for extension relations to define
// their own schema and expression handling behavior.
type ExtensionRelDefinition interface {
	// Schema returns the output schema for this extension given the input relations.
	Schema(inputs []Rel) types.RecordType

	// Build returns the protobuf Any type containing the extension details.
	Build(inputs []Rel) *anypb.Any

	// Expressions returns any expression trees within this extension.
	// This should return nil if the extension contains no expressions.
	Expressions(inputs []Rel) []expr.Expression
}

// UndecodedExtension wraps an *anypb.Any detail for extension relations parsed from protobuf
// that are not decoded
type UndecodedExtension struct {
	detail *anypb.Any
}

// NewUndecodedExtension wraps an extension detail that no decoder claimed.
func NewUndecodedExtension(detail *anypb.Any) *UndecodedExtension {
	return &UndecodedExtension{detail: detail}
}

// Schema returns an empty record type for unknown extensions.
func (ue *UndecodedExtension) Schema(inputs []Rel) types.RecordType {
	if len(inputs) == 1 {
		// XXX: the UndecodedExtension doesn't know its schema type. For now, we
		// guess that if there is exactly one input, its probably that record
		// type, otherwise, empty; that's not a very good choice, but its now
		// what we have backwards-compatibility-wise. We should probably hook
		// this into the ExtensionRegistry or similar so we can look it up and
		// get the correct schema.
		return inputs[0].RecordType()
	}
	return types.RecordType{}
}

// Build returns the wrapped detail.
func (ue *UndecodedExtension) Build(inputs []Rel) *anypb.Any {
	return ue.detail
}

// Expressions returns nil as we don't know the structure of unknown extensions.
func (ue *UndecodedExtension) Expressions(inputs []Rel) []expr.Expression {
	return nil
}

// ExtensionSingleRel is a stub to support extensions with a single input.
type ExtensionSingleRel struct {
	RelCommon

	input      Rel
	definition ExtensionRelDefinition
}

// NewExtensionSingleRel assembles an ExtensionSingleRel from already-decoded
// parts, without the validation the plan Builder performs. Prefer the Builder for
// new relations. (issue #358)
func NewExtensionSingleRel(input Rel, definition ExtensionRelDefinition, common RelCommon) *ExtensionSingleRel {
	return &ExtensionSingleRel{RelCommon: common, input: input, definition: definition}
}

func (es *ExtensionSingleRel) directOutputSchema() types.RecordType {
	return es.definition.Schema([]Rel{es.input})
}

func (es *ExtensionSingleRel) RecordType() types.RecordType {
	return es.remap(es.directOutputSchema())
}

func (es *ExtensionSingleRel) Input() Rel { return es.input }

// Detail returns the extension details.
func (es *ExtensionSingleRel) Detail() *anypb.Any {
	return es.definition.Build([]Rel{es.input})
}

// Definition returns the extension definition if present.
func (es *ExtensionSingleRel) Definition() ExtensionRelDefinition { return es.definition }

func (es *ExtensionSingleRel) GetInputs() []Rel {
	return []Rel{es.input}
}

func (es *ExtensionSingleRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	proj := *es
	proj.input = newInputs[0]
	return &proj, nil
}

func (es *ExtensionSingleRel) CopyWithExpressionRewrite(_ RewriteFunc, newInputs ...Rel) (Rel, error) {
	if slices.Equal(newInputs, es.GetInputs()) {
		return es, nil
	}
	return es.Copy(newInputs...)
}

func (es *ExtensionSingleRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(es, mapping)
}

// ExtensionLeafRel is a stub to support extensions with zero inputs.
type ExtensionLeafRel struct {
	RelCommon

	definition ExtensionRelDefinition
}

// NewExtensionLeafRel assembles an ExtensionLeafRel from already-decoded parts,
// without the validation the plan Builder performs. Prefer the Builder for new
// relations. (issue #358)
func NewExtensionLeafRel(definition ExtensionRelDefinition, common RelCommon) *ExtensionLeafRel {
	return &ExtensionLeafRel{RelCommon: common, definition: definition}
}

func (el *ExtensionLeafRel) directOutputSchema() types.RecordType {
	return el.definition.Schema([]Rel{})
}
func (el *ExtensionLeafRel) RecordType() types.RecordType {
	return el.remap(el.directOutputSchema())
}

// Detail returns the extension details.
func (el *ExtensionLeafRel) Detail() *anypb.Any {
	return el.definition.Build([]Rel{})
}

// Definition returns the extension definition if present.
func (el *ExtensionLeafRel) Definition() ExtensionRelDefinition { return el.definition }

func (el *ExtensionLeafRel) GetInputs() []Rel {
	return []Rel{}
}

func (el *ExtensionLeafRel) Copy(_ ...Rel) (Rel, error) {
	return el, nil
}

func (el *ExtensionLeafRel) CopyWithExpressionRewrite(_ RewriteFunc, _ ...Rel) (Rel, error) {
	return el, nil
}

func (el *ExtensionLeafRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(el, mapping)
}

// ExtensionMultiRel is a stub to support extensions with multiple inputs.
type ExtensionMultiRel struct {
	RelCommon

	inputs     []Rel
	definition ExtensionRelDefinition
}

// NewExtensionMultiRel assembles an ExtensionMultiRel from already-decoded parts,
// without the validation the plan Builder performs. Prefer the Builder for new
// relations. (issue #358)
func NewExtensionMultiRel(inputs []Rel, definition ExtensionRelDefinition, common RelCommon) *ExtensionMultiRel {
	return &ExtensionMultiRel{RelCommon: common, inputs: inputs, definition: definition}
}

func (em *ExtensionMultiRel) directOutputSchema() types.RecordType {
	return em.definition.Schema(em.inputs)
}
func (em *ExtensionMultiRel) RecordType() types.RecordType {
	return em.remap(em.directOutputSchema())
}
func (em *ExtensionMultiRel) Inputs() []Rel { return em.inputs }

// Detail returns the extension details.
func (em *ExtensionMultiRel) Detail() *anypb.Any {
	return em.definition.Build(em.inputs)
}

// Definition returns the extension definition if present.
func (em *ExtensionMultiRel) Definition() ExtensionRelDefinition { return em.definition }

func (em *ExtensionMultiRel) GetInputs() []Rel {
	return em.inputs
}

func (em *ExtensionMultiRel) Copy(newInputs ...Rel) (Rel, error) {
	proj := *em
	proj.inputs = newInputs
	return &proj, nil
}

func (em *ExtensionMultiRel) CopyWithExpressionRewrite(_ RewriteFunc, newInputs ...Rel) (Rel, error) {
	if slices.Equal(newInputs, em.GetInputs()) {
		return em, nil
	}
	return em.Copy(newInputs...)
}

func (em *ExtensionMultiRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(em, mapping)
}

type HashMergeJoinType int8

const (
	HashMergeUnspecified HashMergeJoinType = iota
	HashMergeInner
	HashMergeOuter
	HashMergeLeft
	HashMergeRight
	HashMergeLeftSemi
	HashMergeRightSemi
	HashMergeLeftAnti
	HashMergeRightAnti
	HashMergeLeftSingle
	HashMergeRightSingle
	HashMergeLeftMark
	HashMergeRightMark
)

// outputSchema applies the physical join type before emit mapping.
// HashMergeJoinType and JoinType use different values for semi, anti and single joins.
func (t HashMergeJoinType) outputSchema(left, right types.RecordType) types.RecordType {
	switch t {
	case HashMergeInner:
		return left.Concat(right)
	case HashMergeLeftSemi, HashMergeLeftAnti:
		return left
	case HashMergeRightSemi, HashMergeRightAnti:
		return right
	case HashMergeOuter:
		return nullableRecordType(left).Concat(nullableRecordType(right))
	case HashMergeLeft, HashMergeLeftSingle:
		return left.Concat(nullableRecordType(right))
	case HashMergeRight, HashMergeRightSingle:
		return nullableRecordType(left).Concat(right)
	case HashMergeLeftMark:
		return left.Concat(*types.NewRecordTypeFromTypes([]types.Type{&types.BooleanType{Nullability: types.NullabilityNullable}}))
	case HashMergeRightMark:
		return right.Concat(*types.NewRecordTypeFromTypes([]types.Type{&types.BooleanType{Nullability: types.NullabilityNullable}}))
	default:
		return left.Concat(right)
	}
}

func nullableRecordType(record types.RecordType) types.RecordType {
	fields := make([]types.Type, record.FieldCount())
	for i, field := range record.Types() {
		// Outer references can have unresolved types until their scope is bound.
		if field != nil {
			fields[i] = field.WithNullability(types.NullabilityNullable)
		}
	}
	return *types.NewRecordTypeFromTypes(fields)
}

// SimpleComparisonType describes one of the predefined comparison behaviors
// used by a ComparisonJoinKey.
type SimpleComparisonType int32

const (
	SimpleComparisonTypeUnspecified       SimpleComparisonType = 0
	SimpleComparisonTypeEq                SimpleComparisonType = 1
	SimpleComparisonTypeIsNotDistinctFrom SimpleComparisonType = 2
	SimpleComparisonTypeMightEqual        SimpleComparisonType = 3
)

// String returns the protobuf enum name for the comparison type.
func (t SimpleComparisonType) String() string {
	switch t {
	case SimpleComparisonTypeUnspecified:
		return "SIMPLE_COMPARISON_TYPE_UNSPECIFIED"
	case SimpleComparisonTypeEq:
		return "SIMPLE_COMPARISON_TYPE_EQ"
	case SimpleComparisonTypeIsNotDistinctFrom:
		return "SIMPLE_COMPARISON_TYPE_IS_NOT_DISTINCT_FROM"
	case SimpleComparisonTypeMightEqual:
		return "SIMPLE_COMPARISON_TYPE_MIGHT_EQUAL"
	default:
		return strconv.Itoa(int(t))
	}
}

// JoinKeyComparison describes how the two sides of a ComparisonJoinKey are
// compared. It is either a SimpleComparison or a CustomComparison. The
// unexported isJoinKeyComparison method seals it to this package.
type JoinKeyComparison interface {
	isJoinKeyComparison()
}

// SimpleComparison uses one of the predefined SimpleComparisonType behaviors.
type SimpleComparison struct {
	Type SimpleComparisonType
}

func (SimpleComparison) isJoinKeyComparison() {}

// CustomComparison references a binary function with a boolean return type
// describing a custom comparison behavior.
type CustomComparison struct {
	FunctionReference uint32
}

func (CustomComparison) isJoinKeyComparison() {}

// ComparisonJoinKey is a single key comparison used by HashJoinRel and
// MergeJoinRel, pairing a left and right field reference with the comparison
// describing how the two are matched.
type ComparisonJoinKey struct {
	left, right *expr.FieldReference
	comparison  JoinKeyComparison
}

// NewComparisonJoinKey creates a join key with an explicit comparison.
func NewComparisonJoinKey(left, right *expr.FieldReference, comparison JoinKeyComparison) *ComparisonJoinKey {
	return &ComparisonJoinKey{left: left, right: right, comparison: comparison}
}

// NewEqualityJoinKey creates a join key using the common
// SimpleComparisonTypeEq comparison.
func NewEqualityJoinKey(left, right *expr.FieldReference) *ComparisonJoinKey {
	return NewComparisonJoinKey(left, right, SimpleComparison{Type: SimpleComparisonTypeEq})
}

func (k *ComparisonJoinKey) Left() *expr.FieldReference    { return k.left }
func (k *ComparisonJoinKey) Right() *expr.FieldReference   { return k.right }
func (k *ComparisonJoinKey) Comparison() JoinKeyComparison { return k.comparison }

// leftJoinKeys returns the left-hand field references of the given join keys.
func leftJoinKeys(keys []*ComparisonJoinKey) []*expr.FieldReference {
	out := make([]*expr.FieldReference, len(keys))
	for i, k := range keys {
		out[i] = k.left
	}
	return out
}

// rightJoinKeys returns the right-hand field references of the given join keys.
func rightJoinKeys(keys []*ComparisonJoinKey) []*expr.FieldReference {
	out := make([]*expr.FieldReference, len(keys))
	for i, k := range keys {
		out[i] = k.right
	}
	return out
}

// HashJoinRel represents a relational operator to build a hash table out
// of the right input based on a set of join keys. It will then probe
// the hash table for incoming inputs, finding matches.
type HashJoinRel struct {
	RelCommon

	left, right    Rel
	keys           []*ComparisonJoinKey
	postJoinFilter expr.Expression
	joinType       HashMergeJoinType
	advExtension   *extensions.AdvancedExtension
}

// NewHashJoinRel constructs a hash join without validating its inputs.
// Use it at your own risk. (issue #358)
func NewHashJoinRel(left, right Rel, keys []*ComparisonJoinKey, joinType HashMergeJoinType, postJoinFilter expr.Expression, common RelCommon, advExtension *extensions.AdvancedExtension) *HashJoinRel {
	return &HashJoinRel{
		RelCommon:      common,
		left:           left,
		right:          right,
		keys:           keys,
		postJoinFilter: postJoinFilter,
		joinType:       joinType,
		advExtension:   advExtension,
	}
}

func (hr *HashJoinRel) directOutputSchema() types.RecordType {
	return hr.joinType.outputSchema(hr.left.RecordType(), hr.right.RecordType())
}

// DirectOutputSchema is the join's output schema before emit. Decoders bind the
// post-join filter against it.
func (hr *HashJoinRel) DirectOutputSchema() types.RecordType {
	return hr.directOutputSchema()
}

func (hr *HashJoinRel) RecordType() types.RecordType {
	return hr.remap(hr.directOutputSchema())
}

func (hr *HashJoinRel) Left() Rel                  { return hr.left }
func (hr *HashJoinRel) Right() Rel                 { return hr.right }
func (hr *HashJoinRel) Keys() []*ComparisonJoinKey { return hr.keys }

// LeftKeys returns the left-hand sides of the join keys.
//
// Deprecated: use Keys instead.
func (hr *HashJoinRel) LeftKeys() []*expr.FieldReference { return leftJoinKeys(hr.keys) }

// RightKeys returns the right-hand sides of the join keys.
//
// Deprecated: use Keys instead.
func (hr *HashJoinRel) RightKeys() []*expr.FieldReference { return rightJoinKeys(hr.keys) }
func (hr *HashJoinRel) PostJoinFilter() expr.Expression {
	if hr.postJoinFilter == nil {
		return defFilter
	}
	return hr.postJoinFilter
}
func (hr *HashJoinRel) RawPostJoinFilter() expr.Expression { return hr.postJoinFilter }
func (hr *HashJoinRel) Type() HashMergeJoinType            { return hr.joinType }
func (hr *HashJoinRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return hr.advExtension
}
func (hr *HashJoinRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := hr.advExtension
	hr.advExtension = advExtension
	return existing
}

func (hr *HashJoinRel) GetInputs() []Rel {
	return []Rel{hr.left, hr.right}
}

func (hr *HashJoinRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 2 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	join := *hr
	join.left, join.right = newInputs[0], newInputs[1]
	return &join, nil
}

func (hr *HashJoinRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 2 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	newExpr, err := rewriteFunc(hr.postJoinFilter)
	if err != nil {
		return nil, err
	}
	if newExpr == hr.postJoinFilter && slices.Equal(newInputs, hr.GetInputs()) {
		return hr, nil
	}
	join := *hr
	join.left, join.right = newInputs[0], newInputs[1]
	join.postJoinFilter = newExpr
	return &join, nil
}

func (hr *HashJoinRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(hr, mapping)
}

// MergeJoinRel represents a join done by taking advantage of two sets
// that are sorted on the join keys. This allows the join operation to
// be done in a streaming fashion.
type MergeJoinRel struct {
	RelCommon

	left, right    Rel
	keys           []*ComparisonJoinKey
	postJoinFilter expr.Expression
	joinType       HashMergeJoinType
	advExtension   *extensions.AdvancedExtension
}

// NewMergeJoinRel constructs a merge join without validating its inputs.
// Use it at your own risk. (issue #358)
func NewMergeJoinRel(left, right Rel, keys []*ComparisonJoinKey, joinType HashMergeJoinType, postJoinFilter expr.Expression, common RelCommon, advExtension *extensions.AdvancedExtension) *MergeJoinRel {
	return &MergeJoinRel{
		RelCommon:      common,
		left:           left,
		right:          right,
		keys:           keys,
		postJoinFilter: postJoinFilter,
		joinType:       joinType,
		advExtension:   advExtension,
	}
}

func (mr *MergeJoinRel) directOutputSchema() types.RecordType {
	return mr.joinType.outputSchema(mr.left.RecordType(), mr.right.RecordType())
}

// DirectOutputSchema is the join's output schema before emit. Decoders bind the
// post-join filter against it.
func (mr *MergeJoinRel) DirectOutputSchema() types.RecordType {
	return mr.directOutputSchema()
}

func (mr *MergeJoinRel) RecordType() types.RecordType {
	return mr.remap(mr.directOutputSchema())
}

func (mr *MergeJoinRel) Left() Rel                  { return mr.left }
func (mr *MergeJoinRel) Right() Rel                 { return mr.right }
func (mr *MergeJoinRel) Keys() []*ComparisonJoinKey { return mr.keys }

// LeftKeys returns the left-hand sides of the join keys.
//
// Deprecated: use Keys instead.
func (mr *MergeJoinRel) LeftKeys() []*expr.FieldReference { return leftJoinKeys(mr.keys) }

// RightKeys returns the right-hand sides of the join keys.
//
// Deprecated: use Keys instead.
func (mr *MergeJoinRel) RightKeys() []*expr.FieldReference { return rightJoinKeys(mr.keys) }
func (mr *MergeJoinRel) PostJoinFilter() expr.Expression {
	if mr.postJoinFilter == nil {
		return defFilter
	}
	return mr.postJoinFilter
}
func (mr *MergeJoinRel) RawPostJoinFilter() expr.Expression { return mr.postJoinFilter }
func (mr *MergeJoinRel) Type() HashMergeJoinType            { return mr.joinType }
func (mr *MergeJoinRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return mr.advExtension
}
func (mr *MergeJoinRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := mr.advExtension
	mr.advExtension = advExtension
	return existing
}

func (mr *MergeJoinRel) GetInputs() []Rel {
	return []Rel{mr.left, mr.right}
}

func (mr *MergeJoinRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 2 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	merge := *mr
	merge.left, merge.right = newInputs[0], newInputs[1]
	return &merge, nil
}

func (mr *MergeJoinRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 2 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	newExpr, err := rewriteFunc(mr.postJoinFilter)
	if err != nil {
		return nil, err
	}
	if newExpr == mr.postJoinFilter && slices.Equal(newInputs, mr.GetInputs()) {
		return mr, nil
	}
	merge := *mr
	merge.left, merge.right = newInputs[0], newInputs[1]
	merge.postJoinFilter = newExpr
	return &merge, nil
}

func (mr *MergeJoinRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(mr, mapping)
}

// WriteOp describes the kind of write a NamedTableWriteRel performs.
type WriteOp int32

const (
	WriteOpUnspecified WriteOp = 0
	WriteOpInsert      WriteOp = 1
	WriteOpDelete      WriteOp = 2
	WriteOpUpdate      WriteOp = 3
	WriteOpCTAS        WriteOp = 4
)

// String returns the protobuf enum name for the write operation.
func (o WriteOp) String() string {
	switch o {
	case WriteOpUnspecified:
		return "WRITE_OP_UNSPECIFIED"
	case WriteOpInsert:
		return "WRITE_OP_INSERT"
	case WriteOpDelete:
		return "WRITE_OP_DELETE"
	case WriteOpUpdate:
		return "WRITE_OP_UPDATE"
	case WriteOpCTAS:
		return "WRITE_OP_CTAS"
	default:
		return strconv.Itoa(int(o))
	}
}

// OutputMode describes what records a NamedTableWriteRel returns.
type OutputMode int32

const (
	OutputModeUnspecified     OutputMode = 0
	OutputModeNoOutput        OutputMode = 1
	OutputModeModifiedRecords OutputMode = 2
)

// String returns the protobuf enum name for the output mode.
func (m OutputMode) String() string {
	switch m {
	case OutputModeUnspecified:
		return "OUTPUT_MODE_UNSPECIFIED"
	case OutputModeNoOutput:
		return "OUTPUT_MODE_NO_OUTPUT"
	case OutputModeModifiedRecords:
		return "OUTPUT_MODE_MODIFIED_RECORDS"
	default:
		return strconv.Itoa(int(m))
	}
}

// NamedTableWriteRel is a relational operator that writes data to a table. The list of strings
// that make up the names are to represent namespacing (e.g. mydb.mytable).
// This assumes a shared catalog between systems exchanging a message.
// op as WriteOpCTAS is a special case of write operation where the output is written to a new table.
type NamedTableWriteRel struct {
	RelCommon

	names        []string
	advExtension *extensions.AdvancedExtension

	tableSchema types.NamedStruct
	op          WriteOp
	input       Rel
	outputMode  OutputMode
}

// NewNamedTableWriteRel assembles a NamedTableWriteRel from already-decoded parts,
// without the validation the plan Builder performs. Prefer the Builder for new
// relations. (issue #358)
func NewNamedTableWriteRel(tableSchema types.NamedStruct, op WriteOp, input Rel, outputMode OutputMode, common RelCommon, names []string, advExtension *extensions.AdvancedExtension) *NamedTableWriteRel {
	return &NamedTableWriteRel{
		RelCommon:    common,
		tableSchema:  tableSchema,
		op:           op,
		input:        input,
		outputMode:   outputMode,
		names:        names,
		advExtension: advExtension,
	}
}

func (wr *NamedTableWriteRel) directOutputSchema() types.RecordType {
	switch wr.outputMode {
	case OutputModeNoOutput:
		return types.RecordType{}
	case OutputModeModifiedRecords:
		return *types.NewRecordTypeFromStruct(wr.tableSchema.Struct)
	case OutputModeUnspecified:
		panic("output mode not specified")
	}
	return types.RecordType{}
}

func (wr *NamedTableWriteRel) RecordType() types.RecordType {
	return wr.remap(wr.directOutputSchema())
}

func (wr *NamedTableWriteRel) Names() []string { return wr.names }
func (wr *NamedTableWriteRel) NamedTableAdvancedExtension() *extensions.AdvancedExtension {
	return wr.advExtension
}

func (wr *NamedTableWriteRel) TableSchema() types.NamedStruct {
	return wr.tableSchema
}
func (wr *NamedTableWriteRel) Op() WriteOp { return wr.op }
func (wr *NamedTableWriteRel) Input() Rel  { return wr.input }
func (wr *NamedTableWriteRel) OutputMode() OutputMode {
	return wr.outputMode
}

func (wr *NamedTableWriteRel) GetInputs() []Rel {
	return []Rel{wr.input}
}

func (wr *NamedTableWriteRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 1 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	write := *wr
	write.input = newInputs[0]
	return &write, nil
}

func (wr *NamedTableWriteRel) CopyWithExpressionRewrite(_ RewriteFunc, newInputs ...Rel) (Rel, error) {
	if slices.Equal(newInputs, wr.GetInputs()) {
		return wr, nil
	}
	return wr.Copy(newInputs...)
}

func (wr *NamedTableWriteRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(wr, mapping)
}

// TableFunctionRel invokes a table function and returns the rows it
// generates. It has no input relation, but the function's arguments may
// reference outer rows in scope, such as the left row of a lateral join.
type TableFunctionRel struct {
	RelCommon

	function     *expr.TableFunction
	advExtension *extensions.AdvancedExtension
}

// NewTableFunctionRel assembles a TableFunctionRel from already-decoded parts,
// without the validation the plan Builder performs. Prefer the Builder for new
// relations. (issue #358)
func NewTableFunctionRel(function *expr.TableFunction, common RelCommon, advExtension *extensions.AdvancedExtension) *TableFunctionRel {
	return &TableFunctionRel{RelCommon: common, function: function, advExtension: advExtension}
}

func (t *TableFunctionRel) Function() *expr.TableFunction { return t.function }

func (t *TableFunctionRel) directOutputSchema() types.RecordType {
	return *types.NewRecordTypeFromStruct(*t.function.Schema())
}

func (t *TableFunctionRel) RecordType() types.RecordType {
	return t.remap(t.directOutputSchema())
}

func (t *TableFunctionRel) GetAdvancedExtension() *extensions.AdvancedExtension {
	return t.advExtension
}

func (t *TableFunctionRel) SetAdvancedExtension(advExtension *extensions.AdvancedExtension) *extensions.AdvancedExtension {
	existing := t.advExtension
	t.advExtension = advExtension
	return existing
}

func (t *TableFunctionRel) GetInputs() []Rel {
	return []Rel{}
}

func (t *TableFunctionRel) Copy(newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 0 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	out := *t
	return &out, nil
}

func (t *TableFunctionRel) CopyWithExpressionRewrite(rewriteFunc RewriteFunc, newInputs ...Rel) (Rel, error) {
	if len(newInputs) != 0 {
		return nil, substraitgo.ErrInvalidInputCount
	}
	newFunction := t.function.Clone()
	argsAreEqual := true
	for i := range t.function.NArgs() {
		if exp, ok := t.function.Arg(i).(expr.Expression); ok {
			newExp, err := rewriteFunc(exp)
			if err != nil {
				return nil, err
			}
			newFunction.SetArg(i, newExp)
			argsAreEqual = argsAreEqual && exp == newExp
		}
	}
	if argsAreEqual {
		return t, nil
	}
	out := *t
	out.function = newFunction
	return &out, nil
}

func (t *TableFunctionRel) Remap(mapping ...int32) (Rel, error) {
	return RemapHelper(t, mapping)
}

var (
	_ Rel = (*NamedTableReadRel)(nil)
	_ Rel = (*VirtualTableReadRel)(nil)
	_ Rel = (*LocalFileReadRel)(nil)
	_ Rel = (*ExtensionTableReadRel)(nil)
	_ Rel = (*ProjectRel)(nil)
	_ Rel = (*JoinRel)(nil)
	_ Rel = (*CrossRel)(nil)
	_ Rel = (*FetchRel)(nil)
	_ Rel = (*AggregateRel)(nil)
	_ Rel = (*FilterRel)(nil)
	_ Rel = (*SortRel)(nil)
	_ Rel = (*SetRel)(nil)
	_ Rel = (*ExtensionSingleRel)(nil)
	_ Rel = (*ExtensionLeafRel)(nil)
	_ Rel = (*ExtensionMultiRel)(nil)
	_ Rel = (*HashJoinRel)(nil)
	_ Rel = (*MergeJoinRel)(nil)
	_ Rel = (*NamedTableWriteRel)(nil)
	_ Rel = (*TableFunctionRel)(nil)

	_ MultiRel = (*SetRel)(nil)
	_ MultiRel = (*ExtensionMultiRel)(nil)

	_ BiRel = (*JoinRel)(nil)
	_ BiRel = (*CrossRel)(nil)
	_ BiRel = (*HashJoinRel)(nil)
	_ BiRel = (*MergeJoinRel)(nil)

	_ SingleInputRel = (*ProjectRel)(nil)
	_ SingleInputRel = (*FetchRel)(nil)
	_ SingleInputRel = (*AggregateRel)(nil)
	_ SingleInputRel = (*FilterRel)(nil)
	_ SingleInputRel = (*SortRel)(nil)
	_ SingleInputRel = (*ExtensionSingleRel)(nil)
	_ SingleInputRel = (*NamedTableWriteRel)(nil)
)
