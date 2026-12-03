package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// CheckOptimizationLaunch runs the installed client against a temporary game
// directory and requires the bridge to observe a responsive title screen.
func (s *Service) CheckOptimizationLaunch(ctx context.Context, id, directory, bridge string, options LaunchOptions) error {
	r, err := s.readReceipt(id)
	if err != nil {
		return errors.New("сначала подготовь сборку на этом компьютере для проверки запуска")
	}
	if bridge == "" {
		return errors.New("не удалось подготовить проверку запуска Minecraft")
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	options.gameDirectoryOverride = directory
	options.customJVMArgs, err = parseJVMArguments(options.JVMArguments)
	if err != nil {
		return err
	}
	r.GameDir = directory
	if err := prepareOptimizationProbeOptions(directory); err != nil {
		return err
	}
	if options.AutoMemoryTotalMB > 0 {
		options.MemoryMB = planMemoryForDirectory(directory, options.AutoMemoryTotalMB, r.Loader).MemoryMB
	}
	if options.JavaPath == "" {
		r.Java, err = s.ensureJava(ctx, r.Profile.JavaVersion.MajorVersion)
	} else {
		err = checkJavaForProfile(ctx, options.JavaPath, r.Profile.JavaVersion.MajorVersion)
	}
	if err != nil {
		return err
	}
	if err = s.prepare(ctx, &r); err != nil {
		return err
	}
	spec, err := s.buildLaunch(r, "SintetProbe", options)
	if err != nil {
		return err
	}
	mappings, err := s.bridgeMappings(ctx, r)
	if err != nil {
		return err
	}
	logDir := filepath.Join(s.Root, ".sintet", "logs")
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return err
	}
	log, err := os.CreateTemp(logDir, "optimization-*.log")
	if err != nil {
		return err
	}
	defer log.Close()
	ready := filepath.Join(directory, ".sintet-title-ready")
	cmd := exec.CommandContext(ctx, spec.Java, append([]string{"-javaagent:" + bridge}, spec.Args...)...)
	cmd.Dir = directory
	cmd.Env = append(cmd.Environ(), "SINTET_STARTUP_PROBE="+ready, "SINTET_BRIDGE_MAPPINGS="+mappings)
	cmd.Stdout, cmd.Stderr = log, log
	hideProcess(cmd)
	if err = cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-done:
			return fmt.Errorf("Minecraft закрылся до подтверждения запуска (%v). Журнал: %s", err, log.Name())
		case <-ctx.Done():
			<-done
			return fmt.Errorf("Minecraft не подтвердил загрузку главного меню. Журнал: %s", log.Name())
		case <-tick.C:
			if _, err := os.Stat(ready); err == nil {
				select {
				case err := <-done:
					return fmt.Errorf("Minecraft закрылся во время проверки (%v). Журнал: %s", err, log.Name())
				default:
				}
				cancel()
				<-done
				return nil
			}
		}
	}
}

func prepareOptimizationProbeOptions(directory string) error {
	file := filepath.Join(directory, "options.txt")
	options, err := readGameOptions(file)
	if err != nil {
		return err
	}
	// The temporary copy can be brand new. Skip the welcome screen so the
	// startup check can observe the actual title screen without user input.
	return save(file, []byte(mergeGameOptions(options, []gameOption{{key: "onboardAccessibility", value: "false"}})))
}
