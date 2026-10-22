package alertmanager

import "webtyp.com/model"

// The wire shapes of the operations the generic view drives (webtyp.com/view sends exactly these).

// DeleteIdsArgs is what view's delete sends: {"ids": [...]}.
type DeleteIdsArgs struct{ Ids []string }

func (a *DeleteIdsArgs) ModelName() string                { return "delete_ids_args" }
func (a *DeleteIdsArgs) Schema() []model.Field            { return nil }
func (a *DeleteIdsArgs) Pointers() []any                  { return nil }
func (a *DeleteIdsArgs) IsNil() bool                      { return a == nil }
func (a *DeleteIdsArgs) EncodeFields(w model.FieldWriter) { writeStrings(w, "ids", a.Ids) }
func (a *DeleteIdsArgs) DecodeFields(r model.FieldReader) { a.Ids = readStrings(r, "ids") }

func writeStrings(w model.FieldWriter, name string, values []string) {
	arr := w.Array(name, len(values))
	for _, v := range values {
		arr.String(v)
	}
	arr.Close()
}

func readStrings(r model.FieldReader, name string) []string {
	arr, ok := r.Array(name)
	if !ok {
		return nil
	}
	out := make([]string, arr.Len())
	for i := range out {
		out[i] = arr.String(i)
	}
	return out
}

// UpsertChannelArgs is what view's save sends: {"records": [...]}.
type UpsertChannelArgs struct{ Records []AlertChannel }

func (a *UpsertChannelArgs) ModelName() string     { return "upsert_channel_args" }
func (a *UpsertChannelArgs) Schema() []model.Field { return nil }
func (a *UpsertChannelArgs) Pointers() []any       { return nil }
func (a *UpsertChannelArgs) IsNil() bool           { return a == nil }
func (a *UpsertChannelArgs) EncodeFields(w model.FieldWriter) {
	arr := w.Array("records", len(a.Records))
	for i := range a.Records {
		arr.Object(&a.Records[i])
	}
	arr.Close()
}
func (a *UpsertChannelArgs) DecodeFields(r model.FieldReader) {
	if arr, ok := r.Array("records"); ok {
		a.Records = make([]AlertChannel, arr.Len())
		for i := 0; i < arr.Len(); i++ {
			arr.Object(i, &a.Records[i])
		}
	}
}

// UpdateChannelArgs is what view's update sends: the ids, the names of the fields to change and a record with their values.
type UpdateChannelArgs struct {
	Ids    []string
	Fields []string
	Record AlertChannel
}

func (a *UpdateChannelArgs) ModelName() string     { return "update_channel_args" }
func (a *UpdateChannelArgs) Schema() []model.Field { return nil }
func (a *UpdateChannelArgs) Pointers() []any       { return nil }
func (a *UpdateChannelArgs) IsNil() bool           { return a == nil }
func (a *UpdateChannelArgs) EncodeFields(w model.FieldWriter) {
	writeStrings(w, "ids", a.Ids)
	writeStrings(w, "fields", a.Fields)
	w.Object("record", &a.Record)
}
func (a *UpdateChannelArgs) DecodeFields(r model.FieldReader) {
	a.Ids = readStrings(r, "ids")
	a.Fields = readStrings(r, "fields")
	r.Object("record", &a.Record)
}

// UpsertSettingArgs is what view's save sends: {"records": [...]}.
type UpsertSettingArgs struct{ Records []AlertChannelSetting }

func (a *UpsertSettingArgs) ModelName() string     { return "upsert_setting_args" }
func (a *UpsertSettingArgs) Schema() []model.Field { return nil }
func (a *UpsertSettingArgs) Pointers() []any       { return nil }
func (a *UpsertSettingArgs) IsNil() bool           { return a == nil }
func (a *UpsertSettingArgs) EncodeFields(w model.FieldWriter) {
	arr := w.Array("records", len(a.Records))
	for i := range a.Records {
		arr.Object(&a.Records[i])
	}
	arr.Close()
}
func (a *UpsertSettingArgs) DecodeFields(r model.FieldReader) {
	if arr, ok := r.Array("records"); ok {
		a.Records = make([]AlertChannelSetting, arr.Len())
		for i := 0; i < arr.Len(); i++ {
			arr.Object(i, &a.Records[i])
		}
	}
}

// UpdateSettingArgs is what view's update sends: the ids, the names of the fields to change and a record with their values.
type UpdateSettingArgs struct {
	Ids    []string
	Fields []string
	Record AlertChannelSetting
}

func (a *UpdateSettingArgs) ModelName() string     { return "update_setting_args" }
func (a *UpdateSettingArgs) Schema() []model.Field { return nil }
func (a *UpdateSettingArgs) Pointers() []any       { return nil }
func (a *UpdateSettingArgs) IsNil() bool           { return a == nil }
func (a *UpdateSettingArgs) EncodeFields(w model.FieldWriter) {
	writeStrings(w, "ids", a.Ids)
	writeStrings(w, "fields", a.Fields)
	w.Object("record", &a.Record)
}
func (a *UpdateSettingArgs) DecodeFields(r model.FieldReader) {
	a.Ids = readStrings(r, "ids")
	a.Fields = readStrings(r, "fields")
	r.Object("record", &a.Record)
}

// UpsertRuleArgs is what view's save sends: {"records": [...]}.
type UpsertRuleArgs struct{ Records []AlertRule }

func (a *UpsertRuleArgs) ModelName() string     { return "upsert_rule_args" }
func (a *UpsertRuleArgs) Schema() []model.Field { return nil }
func (a *UpsertRuleArgs) Pointers() []any       { return nil }
func (a *UpsertRuleArgs) IsNil() bool           { return a == nil }
func (a *UpsertRuleArgs) EncodeFields(w model.FieldWriter) {
	arr := w.Array("records", len(a.Records))
	for i := range a.Records {
		arr.Object(&a.Records[i])
	}
	arr.Close()
}
func (a *UpsertRuleArgs) DecodeFields(r model.FieldReader) {
	if arr, ok := r.Array("records"); ok {
		a.Records = make([]AlertRule, arr.Len())
		for i := 0; i < arr.Len(); i++ {
			arr.Object(i, &a.Records[i])
		}
	}
}

// UpdateRuleArgs is what view's update sends: the ids, the names of the fields to change and a record with their values.
type UpdateRuleArgs struct {
	Ids    []string
	Fields []string
	Record AlertRule
}

func (a *UpdateRuleArgs) ModelName() string     { return "update_rule_args" }
func (a *UpdateRuleArgs) Schema() []model.Field { return nil }
func (a *UpdateRuleArgs) Pointers() []any       { return nil }
func (a *UpdateRuleArgs) IsNil() bool           { return a == nil }
func (a *UpdateRuleArgs) EncodeFields(w model.FieldWriter) {
	writeStrings(w, "ids", a.Ids)
	writeStrings(w, "fields", a.Fields)
	w.Object("record", &a.Record)
}
func (a *UpdateRuleArgs) DecodeFields(r model.FieldReader) {
	a.Ids = readStrings(r, "ids")
	a.Fields = readStrings(r, "fields")
	r.Object("record", &a.Record)
}

// UpsertAssignmentArgs is what view's save sends: {"records": [...]}.
type UpsertAssignmentArgs struct{ Records []AlertAssignment }

func (a *UpsertAssignmentArgs) ModelName() string     { return "upsert_assignment_args" }
func (a *UpsertAssignmentArgs) Schema() []model.Field { return nil }
func (a *UpsertAssignmentArgs) Pointers() []any       { return nil }
func (a *UpsertAssignmentArgs) IsNil() bool           { return a == nil }
func (a *UpsertAssignmentArgs) EncodeFields(w model.FieldWriter) {
	arr := w.Array("records", len(a.Records))
	for i := range a.Records {
		arr.Object(&a.Records[i])
	}
	arr.Close()
}
func (a *UpsertAssignmentArgs) DecodeFields(r model.FieldReader) {
	if arr, ok := r.Array("records"); ok {
		a.Records = make([]AlertAssignment, arr.Len())
		for i := 0; i < arr.Len(); i++ {
			arr.Object(i, &a.Records[i])
		}
	}
}

// UpdateAssignmentArgs is what view's update sends: the ids, the names of the fields to change and a record with their values.
type UpdateAssignmentArgs struct {
	Ids    []string
	Fields []string
	Record AlertAssignment
}

func (a *UpdateAssignmentArgs) ModelName() string     { return "update_assignment_args" }
func (a *UpdateAssignmentArgs) Schema() []model.Field { return nil }
func (a *UpdateAssignmentArgs) Pointers() []any       { return nil }
func (a *UpdateAssignmentArgs) IsNil() bool           { return a == nil }
func (a *UpdateAssignmentArgs) EncodeFields(w model.FieldWriter) {
	writeStrings(w, "ids", a.Ids)
	writeStrings(w, "fields", a.Fields)
	w.Object("record", &a.Record)
}
func (a *UpdateAssignmentArgs) DecodeFields(r model.FieldReader) {
	a.Ids = readStrings(r, "ids")
	a.Fields = readStrings(r, "fields")
	r.Object("record", &a.Record)
}
