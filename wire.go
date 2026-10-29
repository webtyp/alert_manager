package alertmanager

import "webtyp.com/model"

// The wire shapes of the operations the generic view drives (webtyp.com/view sends exactly these).



func writeStrings(w model.FieldWriter, name string, values []string) {
	arr := w.Array(name, len(values))
	for _, v := range values {
		arr.String(v)
	}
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
