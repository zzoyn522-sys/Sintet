package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"sintet/internal/launcher"
	"sintet/internal/workshop"
)

func (a *App) optimizationLaunchCheck(profile string) workshop.OptimizationCheck {
	return func(ctx context.Context, target workshop.Target, downloaded string, additions map[string]workshop.Installed, tuneJava bool) error {
		a.mu.RLock()
		service, settings := a.service, a.settings
		build, custom := a.workshopBuildByID(profile)
		a.mu.RUnlock()
		options := settings.LaunchOptions(systemMemoryMB())
		if custom && !build.UseGlobalSettings {
			options.AutoMemoryTotalMB = 0
			options.MemoryMB, options.MinMemoryMB = build.MemoryMB, build.MinMemoryMB
			options.JavaPath = build.JavaPath
			options.JVMArguments, options.JVMArgs = "", strings.Fields(build.JVMArgs)
			options.Width, options.Height, options.Fullscreen = build.Width, build.Height, build.Fullscreen
		}
		local, err := service.ProfileDirectory(profile, settings.InstanceMode)
		if err != nil {
			return err
		}
		if automaticBuildJVM(options) && (tuneJava || workshop.OptimizationEnabled(local)) {
			options.JVMProfile = "g1gc"
		}
		bridge, err := a.prepareJavaBridge()
		if err != nil {
			return err
		}
		probe, err := os.MkdirTemp("", "sintet-opt-launch-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(probe)
		for _, name := range []string{"config", "defaultconfigs", "kubejs", "scripts", "resourcepacks", "shaderpacks", "options.txt", "optionsshaders.txt", "mods"} {
			if err := ctx.Err(); err != nil {
				return err
			}
			source := local
			if name == "mods" {
				source = target.Directory
			}
			from, to := filepath.Join(source, name), filepath.Join(probe, name)
			info, err := os.Lstat(from)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return err
			}
			switch {
			case info.IsDir():
				err = copyWorkshopTree(from, to)
			case info.Mode().IsRegular():
				err = copyWorkshopFile(from, to)
			default:
				err = errors.New("не удалось изолировать файлы сборки для проверки запуска")
			}
			if err != nil {
				return err
			}
		}
		mods := filepath.Join(probe, "mods")
		if err := os.MkdirAll(mods, 0700); err != nil {
			return err
		}
		for _, mod := range additions {
			if err := copyWorkshopFile(filepath.Join(downloaded, mod.Filename), filepath.Join(mods, mod.Filename)); err != nil {
				return err
			}
		}
		return service.CheckOptimizationLaunch(ctx, profile, probe, bridge, options)
	}
}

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

func (a *App) ApplyWorkshopOptimization(buildID, planID string, verifyLaunch bool) (workshop.OptimizationReport, error) {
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
		return a.applySharedOptimization(ctx, sharedID, planID, verifyLaunch)
	}
	target, tune, err := a.optimizationTarget(buildID)
	if err != nil {
		return workshop.OptimizationReport{}, err
	}
	var check workshop.OptimizationCheck
	if verifyLaunch {
		check = a.optimizationLaunchCheck(buildID)
	}
	return a.workshop.ApplyOptimizationChecked(ctx, planID, target, tune, 0, "", check)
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
