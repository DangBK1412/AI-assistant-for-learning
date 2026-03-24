package configs

import (
	"fmt"
	"log"
	"os"

	"github.com/daulet/tokenizers"
)

type AIConfig struct {
	Tokenizer *tokenizers.Tokenizer
	ModelPath string
}

func InitTokenizer(filePath string) (*AIConfig, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("tokenizer file không tồn tại tại: %s", filePath)
	}

	tk, err := tokenizers.FromFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("lỗi khởi tạo tokenizer: %v", err)
	}

	return &AIConfig{
		Tokenizer: tk,
		ModelPath: filePath,
	}, nil
}

func (a *AIConfig) Close() {
	if a.Tokenizer != nil {
		a.Tokenizer.Close()
	}
}

func (a *AIConfig) EncodeText(text string) ([]uint32, []string) {
	if a.Tokenizer == nil {
		log.Println("--- ERROR: Tokenizer is NIL ---")
		return nil, nil
	}

	ids, tokens := a.Tokenizer.Encode(text, false)

	log.Printf("Debug Tokenizer: Input='%s', OutputIDs=%v, Tokens=%v, Count=%d",
		text, ids, tokens, len(ids))

	return ids, tokens
}
