package launcher

import (
	"os"
	"path/filepath"
	"strings"
)

type MemoryPlan struct {
	MemoryMB      int  `json:"memoryMB"`
	RecommendedMB int  `json:"recommendedMB"`
	Mods          int  `json:"mods"`
	Automatic     bool `json:"automatic"`
}

func recommendMemory(total, mods int, modded bool) MemoryPlan {
	target := 3072
	switch {
	case mods >= 200:
		target = 8192
	case mods > 50:
		target = 6144
	case modded:
		target = 4096
	}
	budget := total - max(2048, total/3)
	if total <= 4096 {
		budget = min(budget, 1536)
	}
	return MemoryPlan{MemoryMB: min(target, max(512, budget/256*256)), RecommendedMB: target, Mods: mods, Automatic: true}
}

func (s *Service) MemoryRecommendation(id, loader, mode string, total int) MemoryPlan {
	r, err := s.readReceipt(id)
	if err != nil {
		return recommendMemory(total, 0, loader != "" && loader != "vanilla")
	}
	return s.memoryForReceipt(r, mode, total)
}

func (s *Service) memoryForReceipt(r Receipt, mode string, total int) MemoryPlan {
	if r.Loader == "" || r.Loader == "vanilla" {
		return recommendMemory(total, 0, false)
	}
	entries, _ := os.ReadDir(filepath.Join(s.gameDirectory(r, mode), "mods"))
	mods := 0
	for _, entry := range entries {
		if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(entry.Name()), ".jar") {
			mods++
		}
	}
	return recommendMemory(total, mods, true)
}
