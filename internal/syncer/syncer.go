package syncer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/otiai10/copy"
)

// 無視するファイル名のリスト（完全一致）
var ignoredFiles = map[string]bool{
	".DS_Store":   true,
	"desktop.ini": true,
	"Thumbs.db":   true,
	// 必要に応じてここに追加
}

// Mirror は src から dst へファイルを同期し、不要なファイルを削除します
func Mirror(src, dst string) error {
	fmt.Printf("📦 Syncing from %s to %s...\n", src, dst)

	// 1. コピー設定 (除外ロジック)
	opt := copy.Options{
		Skip: func(srcinfo os.FileInfo, srcfile, destfile string) (bool, error) {
			// .git フォルダは絶対に触らない
			if strings.Contains(destfile, ".git") {
				return true, nil
			}

			// ★追加: ゴミファイルを除外する
			name := filepath.Base(srcfile)
			if ignoredFiles[name] {
				// fmt.Printf("🙈 Ignoring: %s\n", name) // うるさい場合はコメントアウト
				return true, nil
			}

			// "~$" で始まる一時ファイル（Office系など）も無視
			if strings.HasPrefix(name, "~$") {
				return true, nil
			}

			return false, nil
		},
	}

	// 2. src -> dst へコピー
	if err := copy.Copy(src, dst, opt); err != nil {
		return fmt.Errorf("copy failed: %w", err)
	}

	// 3. dst 内の不要ファイル削除 (Mirroring)
	err := filepath.WalkDir(dst, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// .git, .gitattributes, .gitignore は保護
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}

		if d.Name() == ".gitattributes" || d.Name() == ".gitignore" {
			return nil
		}

		if path == dst {
			return nil
		}

		relPath, err := filepath.Rel(dst, path)
		if err != nil {
			return err
		}

		// 無視すべきファイルなら、削除チェックもしない（手元にあっても放置）
		if ignoredFiles[d.Name()] || strings.HasPrefix(d.Name(), "~$") {
			return nil
		}

		srcPath := filepath.Join(src, relPath)
		if _, err := os.Stat(srcPath); os.IsNotExist(err) {
			fmt.Printf("🗑️  Removing outdated: %s\n", relPath)
			return os.RemoveAll(path)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("cleanup failed: %w", err)
	}

	fmt.Println("✅ Mirroring complete.")
	return nil
}
