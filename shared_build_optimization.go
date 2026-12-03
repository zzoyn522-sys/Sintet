package main

import (
	"context"
	"errors"
	"os"
	"strings"

	"sintet/internal/workshop"
)

func (a *App) withSharedOptimization(ctx context.Context, id string, preview bool,
	use func(sharedBuildSession, SharedBuild, workshop.Target) error) error {
	m := a.sharedBuilds
	if m == nil || !sharedUUID(id) {
		return errors.New("общая сборка не найдена")
	}
	if !m.operation.TryLock() {
		return errors.New("дождись окончания операции со сборкой")
	}
	defer m.operation.Unlock()
	s, err := m.session()
	if err != nil {
		return err
	}
	build, err := m.build(s, "detail", id, nil)
	if err != nil {
		return err
	}
	if reason := sharedEditProblem(build); reason != "" {
		return errors.New(reason)
	}
	directory, err := os.MkdirTemp("", "sintet-shared-optimize-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	target := workshop.Target{ID: "shared:" + id, SharedID: id, Directory: directory, Name: build.Name, Game: build.Game,
		Loader: build.Loader, LoaderVersion: build.LoaderVersion, RequiresApproval: build.Role == "editor"}
	if err := m.prepareSharedSintedot(ctx, s, build, target, preview, false, func(string, float64) {}); err != nil {
		return err
	}
	return use(s, build, target)
}

func (a *App) prepareSharedOptimization(ctx context.Context, id string) (workshop.Plan, error) {
	var plan workshop.Plan
	err := a.withSharedOptimization(ctx, id, true, func(s sharedBuildSession, build SharedBuild, target workshop.Target) error {
		var blocked []string
		for _, mod := range build.Mods {
			if mod.Enabled {
				continue
			}
			if id, ok := strings.CutPrefix(mod.Key, "mod:"); ok {
				blocked = append(blocked, strings.ToLower(id))
			}
			if mod.Metadata.Project != "" {
				blocked = append(blocked, mod.Metadata.Provider+":"+mod.Metadata.Project)
			}
		}
		var err error
		plan, err = a.workshop.PrepareSharedOptimization(ctx, target, build.DraftVersion, s.account, blocked)
		return err
	})
	return plan, err
}

func (a *App) applySharedOptimization(ctx context.Context, id, planID string, verifyLaunch bool) (workshop.OptimizationReport, error) {
	var report workshop.OptimizationReport
	err := a.withSharedOptimization(ctx, id, false, func(s sharedBuildSession, build SharedBuild, target workshop.Target) error {
		var check workshop.OptimizationCheck
		if verifyLaunch {
			check = a.optimizationLaunchCheck(a.sharedBuilds.localProfileID(s, build))
		}
		var err error
		report, err = a.workshop.ApplyOptimizationChecked(ctx, planID, target, false, build.DraftVersion, s.account, check)
		if err != nil {
			return err
		}
		active, err := a.sharedBuilds.session()
		if err != nil || active.account != s.account {
			return errors.New("аккаунт изменился")
		}
		mods, disabled, err := a.sharedBuilds.sintedotSharedPatch(ctx, s, build, target.Directory)
		if err != nil {
			return err
		}
		if len(disabled) != 0 || len(mods) != report.Installed {
			return errors.New("общая сборка изменилась; проверь план оптимизации ещё раз")
		}
		return applySharedSintedotPatch(ctx, s, build, mods, nil)
	})
	return report, err
}
