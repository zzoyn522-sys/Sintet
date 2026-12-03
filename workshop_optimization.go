package main

import (
	"context"
	"errors"
	"strings"
	"time"

	"sintet/internal/launcher"
	"sintet/internal/workshop"
)

func automaticBuildJVM(options launcher.LaunchOptions) bool {
	return options.JavaPath == "" && options.JVMProfile == "" && options.JVMArguments == "" && len(options.JVMArgs) == 0
}

func (a *App) optimizationTarget(id string) (workshop.Target, bool, error) {
	if !strings.HasPrefix(id, "build-") || strings.HasPrefix(id, sharedProfilePrefix) || a.sharedWorkshopID(id) != "" {
		return workshop.Target{}, false, errors.New("оптимизация доступна для локальных сборок")
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	target, err := a.workshopTarget(id)
	if err != nil {
		return target, false, err
	}
	build, ok := a.workshopBuildByID(id)
	if !ok {
		return target, false, errors.New("сборка не найдена")
	}
	tune := a.settings.JVMProfile == "" && a.settings.JavaPath == "" && strings.TrimSpace(a.settings.JVMArguments) == ""
	if !build.UseGlobalSettings {
		tune = a.settings.JVMProfile == "" && build.JavaPath == "" && strings.TrimSpace(build.JVMArgs) == ""
	}
	return target, tune, nil
}

func (a *App) PrepareWorkshopOptimization(id string) (workshop.Plan, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if sharedID, ok := strings.CutPrefix(id, "shared:"); ok {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		return a.prepareSharedOptimization(ctx, sharedID)
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	target, tune, err := a.optimizationTarget(id)
	if err != nil {
		return workshop.Plan{}, err
	}
	return a.workshop.PrepareOptimization(ctx, target, tune)
}

func (a *App) ApplyWorkshopOptimization(buildID, planID string) (workshop.OptimizationReport, error) {
	a.contentMu.Lock()
	defer a.contentMu.Unlock()
	if state := a.State(); state.Busy || state.Running || a.workshopBusy() {
		return workshop.OptimizationReport{}, errors.New("закрой игру и дождись завершения установки")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	if sharedID, ok := strings.CutPrefix(buildID, "shared:"); ok {
		return a.applySharedOptimization(ctx, sharedID, planID)
	}
	target, tune, err := a.optimizationTarget(buildID)
	if err != nil {
		return workshop.OptimizationReport{}, err
	}
	return a.workshop.ApplyOptimization(ctx, planID, target, tune, 0, "")
}

func (a *App) RollbackWorkshopOptimization(id string) error {
	a.contentMu.Lock()
	defer a.contentMu.Unlock()
	if state := a.State(); state.Busy || state.Running || a.workshopBusy() {
		return errors.New("закрой игру и дождись завершения установки")
	}
	target, _, err := a.optimizationTarget(id)
	if err != nil {
		return err
	}
	return workshop.RollbackOptimization(target.Directory)
}
