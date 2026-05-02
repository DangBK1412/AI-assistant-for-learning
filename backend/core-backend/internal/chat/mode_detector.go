package chat

import (
	"regexp"
	"strings"
)

type AIMode string

const (
	ModeSolve   AIMode = "solve"
	ModeHint    AIMode = "hint"
	ModeConfirm AIMode = "confirm"
)

var (
	confirmPatterns = []string{
		`phải không`, `đúng không`, `có đúng`, `=`, `kết quả.*đúng`,
	}

	hintPatterns = []string{
		`gợi ý`, `hint`, `chỉ cách`, `làm sao`, `hướng dẫn`,
	}

	solvePatterns = []string{
		`giải`, `tính`, `tìm`, `chứng minh`, `rút gọn`,
	}
)

func detectAIMode(content string) AIMode {
	c := strings.ToLower(content)

	// --- CONFIRM ưu tiên cao nhất ---
	for _, p := range confirmPatterns {
		if regexp.MustCompile(p).MatchString(c) {
			return ModeConfirm
		}
	}

	// --- HINT ---
	for _, p := range hintPatterns {
		if regexp.MustCompile(p).MatchString(c) {
			return ModeHint
		}
	}

	// --- SOLVE mặc định ---
	return ModeSolve
}