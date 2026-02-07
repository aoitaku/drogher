package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

const FileName = "drogher.toml"

type Config struct {
	Src string `toml:"src"`
	Dst string `toml:"dst"`
}

// Load はカレントディレクトリの drogher.toml を読み込みます
func Load() (*Config, error) {
	var cfg Config
	// ファイルが存在するか確認
	if _, err := os.Stat(FileName); os.IsNotExist(err) {
		return nil, fmt.Errorf("%s not found", FileName)
	}

	// 読み込み & パース
	if _, err := toml.DecodeFile(FileName, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", FileName, err)
	}

	return &cfg, nil
}

// Save は設定を drogher.toml に書き出します
// force=false の場合、既にファイルがあれば何もしません（上書き防止）
func Save(src, dst string) error {
	// 既に存在するかチェック
	if _, err := os.Stat(FileName); err == nil {
		// 既にある場合は何もしない（あるいは上書きするか聞く設計もありだが、今回は「なければ作る」）
		return nil
	}

	cfg := Config{Src: src, Dst: dst}

	f, err := os.Create(FileName)
	if err != nil {
		return fmt.Errorf("failed to create %s: %w", FileName, err)
	}
	defer f.Close()

	encoder := toml.NewEncoder(f)
	if err := encoder.Encode(cfg); err != nil {
		return fmt.Errorf("failed to encode toml: %w", err)
	}

	fmt.Printf("✨ Created %s for this project.\n", FileName)
	return nil
}
