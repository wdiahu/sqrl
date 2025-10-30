package sqrl

import (
	"errors"
	"reflect"
)

// StatementBuilderType is the type of StatementBuilder.
type StatementBuilderType struct {
	placeholderFormat PlaceholderFormat
	runWith           BaseRunner
	columnsCacher     columnsCacher
}

// Select returns a SelectBuilder for this StatementBuilder.
func (b StatementBuilderType) Select(columns ...string) *SelectBuilder {
	return NewSelectBuilder(b).Columns(columns...)
}

// Insert returns a InsertBuilder for this StatementBuilder.
func (b StatementBuilderType) Insert(into string) *InsertBuilder {
	return NewInsertBuilder(b).Into(into)
}

// Update returns a UpdateBuilder for this StatementBuilder.
func (b StatementBuilderType) Update(table string) *UpdateBuilder {
	return NewUpdateBuilder(b).Table(table)
}

// Delete returns a DeleteBuilder for this StatementBuilder.
func (b StatementBuilderType) Delete(what ...string) *DeleteBuilder {
	return NewDeleteBuilder(b).What(what...)
}

// PlaceholderFormat sets the PlaceholderFormat field for any child builders.
func (b StatementBuilderType) PlaceholderFormat(f PlaceholderFormat) StatementBuilderType {
	b.placeholderFormat = f
	return b
}

// RunWith sets the RunWith field for any child builders.
func (b StatementBuilderType) RunWith(runner BaseRunner) StatementBuilderType {
	b.runWith = wrapRunner(runner)
	return b
}

// SelectFromStruct according to the target returns a SelectBuilder for this StatementBuilder.
func (b StatementBuilderType) SelectFromStruct(target interface{}) *SelectBuilder {
	fields, err := b.columnsCacher.parseFields(target)
	if err != nil {
		return b.Select("*")
	}
	return b.Select(fields...)
}

// StatementBuilder is a basic statement builder, holds global configuration options
// like placeholder format or SQL runner
var StatementBuilder = StatementBuilderType{placeholderFormat: Question, columnsCacher: columnsCacher{cache: make(map[reflect.Type][]string)}}

// Select returns a new SelectBuilder, optionally setting some result columns.
//
// See SelectBuilder.Columns.
func Select(columns ...string) *SelectBuilder {
	return StatementBuilder.Select(columns...)
}

// SelectFromStruct returns a new SelectBuilder, according to the pojo object.
//
// See SelectBuilder.Columns.
func SelectFromStruct(target interface{}) *SelectBuilder {
	return StatementBuilder.SelectFromStruct(target)
}

// columnsCacher for store the pojo struct to columns
type columnsCacher struct {
	cache map[reflect.Type][]string
}

func (cacher *columnsCacher) parseFields(v interface{}) ([]string, error) {
	if v == nil {
		return nil, errors.New("must not be nil")
	}
	t := reflect.TypeOf(v)
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, errors.New("must be a struct")
	}
	if fields, ok := cacher.cache[t]; ok {
		return fields, nil
	}
	fields := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("db")
		if field.PkgPath == "" {
			if tag != "" && tag != "-" {
				fields = append(fields, tag)
			} else {
				fields = append(fields, field.Name)
			}
		}
	}
	cacher.cache[t] = fields
	return fields, nil
}

// Insert returns a new InsertBuilder with the given table name.
//
// See InsertBuilder.Into.
func Insert(into string) *InsertBuilder {
	return StatementBuilder.Insert(into)
}

// Update returns a new UpdateBuilder with the given table name.
//
// See UpdateBuilder.Table.
func Update(table string) *UpdateBuilder {
	return StatementBuilder.Update(table)
}

// Delete returns a new DeleteBuilder for given table names.
//
// See DeleteBuilder.Table.
func Delete(what ...string) *DeleteBuilder {
	return StatementBuilder.Delete(what...)
}

// Case returns a new CaseBuilder
// "what" represents case value
func Case(what ...interface{}) *CaseBuilder {
	b := &CaseBuilder{}

	switch len(what) {
	case 0:
	case 1:
		b = b.what(what[0])
	default:
		b = b.what(newPart(what[0], what[1:]...))

	}
	return b
}
