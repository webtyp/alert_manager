package alertmanager

import "webtyp.com/router"

// Manejadores de las operaciones CRUD: decodifican, llaman al método, codifican; cada fallo pasa por writeError.

func (m *Module) opListChannels(ctx router.Context) {
	var args ListChannelsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	items, err := m.ListChannels(args)
	list := make(AlertChannelList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opUpsertChannel(ctx router.Context) {
	var args UpsertChannelArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Records) == 0 {
		writeError(ctx, ErrNoRecords)
		return
	}
	var last AlertChannel
	for _, rec := range args.Records {
		out, err := m.UpsertChannel(rec)
		if err != nil {
			writeError(ctx, err)
			return
		}
		last = out
	}
	answer(ctx, &last, nil)
}

func (m *Module) opUpdateChannel(ctx router.Context) {
	var args UpdateChannelArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchChannels(args.Ids, args.Fields, args.Record); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opDeleteChannel(ctx router.Context) {
	var args DeleteIdsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.DeleteChannels(args.Ids); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opListSettings(ctx router.Context) {
	var args ListSettingsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	items, err := m.ListSettings(args)
	list := make(AlertChannelSettingList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opUpsertSetting(ctx router.Context) {
	var args UpsertSettingArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Records) == 0 {
		writeError(ctx, ErrNoRecords)
		return
	}
	var last AlertChannelSetting
	for _, rec := range args.Records {
		out, err := m.UpsertSetting(rec)
		if err != nil {
			writeError(ctx, err)
			return
		}
		last = out
	}
	answer(ctx, &last, nil)
}

func (m *Module) opUpdateSetting(ctx router.Context) {
	var args UpdateSettingArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchSettings(args.Ids, args.Fields, args.Record); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opDeleteSetting(ctx router.Context) {
	var args DeleteIdsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.DeleteSettings(args.Ids); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opListRules(ctx router.Context) {
	var args ListRulesArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	items, err := m.ListRules(args)
	list := make(AlertRuleList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opUpsertRule(ctx router.Context) {
	var args UpsertRuleArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Records) == 0 {
		writeError(ctx, ErrNoRecords)
		return
	}
	var last AlertRule
	for _, rec := range args.Records {
		out, err := m.UpsertRule(rec)
		if err != nil {
			writeError(ctx, err)
			return
		}
		last = out
	}
	answer(ctx, &last, nil)
}

func (m *Module) opUpdateRule(ctx router.Context) {
	var args UpdateRuleArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchRules(args.Ids, args.Fields, args.Record); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opDeleteRule(ctx router.Context) {
	var args DeleteIdsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.DeleteRules(args.Ids); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opListAssignments(ctx router.Context) {
	var args ListAssignmentsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	items, err := m.ListAssignments(args)
	list := make(AlertAssignmentList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}

func (m *Module) opUpsertAssignment(ctx router.Context) {
	var args UpsertAssignmentArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Records) == 0 {
		writeError(ctx, ErrNoRecords)
		return
	}
	var last AlertAssignment
	for _, rec := range args.Records {
		out, err := m.UpsertAssignment(rec)
		if err != nil {
			writeError(ctx, err)
			return
		}
		last = out
	}
	answer(ctx, &last, nil)
}

func (m *Module) opUpdateAssignment(ctx router.Context) {
	var args UpdateAssignmentArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchAssignments(args.Ids, args.Fields, args.Record); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

func (m *Module) opDeleteAssignment(ctx router.Context) {
	var args DeleteIdsArgs
	if err := ctx.Decode(&args); err != nil {
		writeError(ctx, decodeError{err})
		return
	}
	if len(args.Ids) == 0 {
		writeError(ctx, ErrNoIds)
		return
	}
	if err := m.DeleteAssignments(args.Ids); err != nil {
		writeError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}
