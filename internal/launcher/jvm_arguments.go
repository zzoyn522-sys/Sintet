package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const maxJVMArgumentsLength = 4096

func parseJVMArguments(text string) ([]string, error) {
	if len([]rune(text)) > maxJVMArgumentsLength || strings.ContainsRune(text, 0) {
		return nil, errors.New("параметры Java содержат недопустимый символ или превышают 4096 символов")
	}
	var args []string
	var word strings.Builder
	var quote rune
	for _, ch := range text {
		switch {
		case quote != 0:
			if ch == quote {
				quote = 0
			} else {
				word.WriteRune(ch)
			}
		case ch == '"' || ch == '\'':
			quote = ch
		case unicode.IsSpace(ch):
			if word.Len() > 0 {
				args = append(args, word.String())
				word.Reset()
			}
		default:
			word.WriteRune(ch)
		}
	}
	if quote != 0 {
		return nil, errors.New("закройте кавычки в параметрах Java")
	}
	if word.Len() > 0 {
		args = append(args, word.String())
	}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		flag, _, hasValue := strings.Cut(arg, "=")
		switch flag {
		case "--add-opens", "--add-exports", "--add-reads", "--add-modules", "--limit-modules":
			if !hasValue && index+1 < len(args) && !strings.HasPrefix(args[index+1], "-") {
				args[index] += "=" + args[index+1]
				args = append(args[:index+1], args[index+2:]...)
				hasValue = true
			}
			if !hasValue || strings.HasSuffix(args[index], "=") {
				return nil, fmt.Errorf("укажите значение для %s", flag)
			}
		default:
			if err := validateJVMOption(arg, flag); err != nil {
				return nil, err
			}
		}
	}
	return args, nil
}

func validateJVMOption(arg, flag string) error {
	switch {
	case strings.HasPrefix(flag, "-Xms"), strings.HasPrefix(flag, "-Xmx"),
		flag == "-XX:InitialHeapSize", flag == "-XX:MaxHeapSize":
		return errors.New("задайте размер кучи Java в настройках оперативной памяти")
	case strings.HasPrefix(flag, "-XX:"):
		option := strings.TrimLeft(strings.TrimPrefix(flag, "-XX:"), "+-")
		switch option {
		case "", "Flags", "VMOptionsFile", "OnError", "OnOutOfMemoryError", "StartFlightRecording", "FlightRecorderOptions", "IgnoreUnrecognizedVMOptions":
			return fmt.Errorf("параметр %s недоступен в этом поле", flag)
		}
	case strings.HasPrefix(flag, "-Xbootclasspath"), strings.HasPrefix(flag, "-Xrun"), strings.HasPrefix(arg, "-Xloggc"),
		strings.HasPrefix(arg, "-Xlog:") && strings.Contains(arg, "file="):
		return fmt.Errorf("параметр %s недоступен в этом поле", flag)
	case strings.HasPrefix(arg, "-X") && len(arg) > 2,
		strings.HasPrefix(flag, "-D") && len(flag) > 2,
		flag == "-ea", flag == "-da", flag == "-esa", flag == "-dsa",
		strings.HasPrefix(flag, "-ea:"), strings.HasPrefix(flag, "-da:"):
		return nil
	default:
		return fmt.Errorf("неподдерживаемый параметр Java %q. Используйте параметры JVM, например -Dимя=значение или -XX:+UseG1GC", flag)
	}
	return nil
}

type JVMArgumentsCheck struct {
	JavaVersion string `json:"javaVersion,omitempty"`
}

func (s *Service) CheckJVMArguments(ctx context.Context, id, java, profile, text string) (JVMArgumentsCheck, error) {
	var result JVMArgumentsCheck
	args, err := parseJVMArguments(text)
	if err != nil || len(args) == 0 {
		return result, err
	}
	r, receiptErr := s.readReceipt(id)
	if java == "" {
		if receiptErr != nil {
			return result, nil
		}
		java = r.Java
		if _, err := os.Stat(java); err != nil {
			return result, nil
		}
	} else if !filepath.IsAbs(java) {
		return result, errors.New("укажите полный путь к " + JavaExecutable())
	}
	if strings.EqualFold(filepath.Base(java), "javaw.exe") {
		java = filepath.Join(filepath.Dir(java), "java.exe")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	info, err := CheckJava(ctx, java)
	if err != nil {
		return result, err
	}
	major := r.Profile.JavaVersion.MajorVersion
	if major == 0 {
		major = 8
	}
	if receiptErr == nil && info.Major != major {
		return result, fmt.Errorf("для выбранной игры нужна Java %d, а проверяется Java %d", major, info.Major)
	}
	options := LaunchOptions{JVMProfile: profile}
	flags := applyGlobalJVMArguments(applyJVMProfile([]string{"-Xms64M", "-Xmx512M"}, options, info.Major), args)
	probeDir, err := os.MkdirTemp("", "sintet-java-check-")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(probeDir)
	cmd := exec.CommandContext(ctx, java, append(flags, "-version")...)
	cmd.Dir = probeDir
	hideProcess(cmd)
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return result, errors.New("проверка параметров Java не завершилась вовремя")
	}
	if err != nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "Picked up ") && !strings.HasPrefix(line, "NOTE: Picked up ") {
				summary := []rune(line)
				return result, fmt.Errorf("Java отклонила параметры: %s", string(summary[:min(len(summary), 300)]))
			}
		}
		return result, fmt.Errorf("не удалось проверить параметры Java: %w", err)
	}
	result.JavaVersion = info.Version
	return result, nil
}

func applyGlobalJVMArguments(generated, custom []string) []string {
	for _, arg := range custom {
		if isJVMCollector(arg) {
			filtered := generated[:0]
			for _, flag := range generated {
				if !isJVMCollector(flag) {
					filtered = append(filtered, flag)
				}
			}
			return append(filtered, custom...)
		}
	}
	return append(generated, custom...)
}
