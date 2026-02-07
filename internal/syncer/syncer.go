package syncer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/otiai10/copy"
)

// Mirror は src から dst へファイルを同期し、不要なファイルを削除します
func Mirror(src, dst string) error {
	fmt.Printf("📦 Syncing from %s to %s...\n", src, dst)

	// 1. コピー設定 (.git は絶対に触らせない)
	opt := copy.Options{
		Skip: func(srcinfo os.FileInfo, srcfile, destfile string) (bool, error) {
			if strings.Contains(destfile, ".git") {
				return true, nil
			}
			return false, nil
		},
	}

	// 2. src -> dst へコピー (追加・更新)
	if err := copy.Copy(src, dst, opt); err != nil {
		return fmt.Errorf("copy failed: %w", err)
	}

	// 3. dst 内の不要ファイル削除 (Mirroring)
	err := filepath.WalkDir(dst, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// .git フォルダ自体はスキップ
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}

		// Gitの設定ファイル系は削除チェックしない（保護する）
		if d.Name() == ".gitattributes" || d.Name() == ".gitignore" {
			return nil
		}

		// ルートディレクトリ自体はスキップ
		if path == dst {
			return nil
		}

		// 相対パスを取得 (例: "dst/img/logo.png" -> "img/logo.png")
		relPath, err := filepath.Rel(dst, path)
		if err != nil {
			return err
		}

		// src 側に同じファイルがあるか確認
		srcPath := filepath.Join(src, relPath)
		if _, err := os.Stat(srcPath); os.IsNotExist(err) {
			// src に無いので、dst から削除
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
