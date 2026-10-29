package alertmanager

import (
	"webtyp.com/rpc"
	"webtyp.com/router"
)

// Manejadores de las operaciones CRUD: decodifican, llaman al método, codifican; cada fallo pasa por rpc.WriteError.

func (m *Module) opListChannels(ctx router.Context) {
	var args ListChannelsArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	items, err := m.ListChannels(args)
	list := make(AlertChannelList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}


func (m *Module) opUpdateChannel(ctx router.Context) {
	var args UpdateChannelArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	if len(args.Ids) == 0 {
		rpc.WriteError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchChannels(args.Ids, args.Fields, args.Record); err != nil {
		rpc.WriteError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}


func (m *Module) opListSettings(ctx router.Context) {
	var args ListSettingsArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	items, err := m.ListSettings(args)
	list := make(AlertChannelSettingList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}


func (m *Module) opUpdateSetting(ctx router.Context) {
	var args UpdateSettingArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	if len(args.Ids) == 0 {
		rpc.WriteError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchSettings(args.Ids, args.Fields, args.Record); err != nil {
		rpc.WriteError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}


func (m *Module) opListRules(ctx router.Context) {
	var args ListRulesArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	items, err := m.ListRules(args)
	list := make(AlertRuleList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}


func (m *Module) opUpdateRule(ctx router.Context) {
	var args UpdateRuleArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	if len(args.Ids) == 0 {
		rpc.WriteError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchRules(args.Ids, args.Fields, args.Record); err != nil {
		rpc.WriteError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}


func (m *Module) opListAssignments(ctx router.Context) {
	var args ListAssignmentsArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	items, err := m.ListAssignments(args)
	list := make(AlertAssignmentList, len(items))
	for i := range items {
		list[i] = &items[i]
	}
	answer(ctx, &list, err)
}


func (m *Module) opUpdateAssignment(ctx router.Context) {
	var args UpdateAssignmentArgs
	if err := ctx.Decode(&args); err != nil {
		rpc.WriteError(ctx, ErrCannotRead)
		return
	}
	if len(args.Ids) == 0 {
		rpc.WriteError(ctx, ErrNoIds)
		return
	}
	if err := m.PatchAssignments(args.Ids, args.Fields, args.Record); err != nil {
		rpc.WriteError(ctx, err)
		return
	}
	ctx.WriteStatus(200)
}

