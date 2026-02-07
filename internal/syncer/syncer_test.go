package syncer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMirror(t *testing.T) {
	// 全体共通のセットアップ（describeのトップレベル相当）
	src := t.TempDir()
	dst := t.TempDir()

	// 1. テストデータの準備
	createFile(t, src, "new_file.txt")    // ケースA用
	createFile(t, dst, "old_garbage.txt") // ケースB用
	createDir(t, dst, ".git")             // ケースC用
	createFile(t, dst, ".git/config")     // ケースC用

	// 2. 実行 (Action)
	err := Mirror(src, dst)
	if err != nil {
		t.Fatalf("Mirror failed: %v", err)
	}

	// 3. 検証 (Assertion) - ここで t.Run を使う！

	t.Run("should copy new files from src", func(t *testing.T) {
		// "it should copy new files..." に相当
		target := filepath.Join(dst, "new_file.txt")
		if !exists(t, target) {
			t.Errorf("File not found: %s", target)
		}
	})

	t.Run("should remove outdated files from dst", func(t *testing.T) {
		// "it should remove outdated files..." に相当
		target := filepath.Join(dst, "old_garbage.txt")
		if exists(t, target) {
			t.Errorf("File should be removed: %s", target)
		}
	})

	t.Run("should NOT remove .git directory", func(t *testing.T) {
		// "it should protect .git..." に相当
		target := filepath.Join(dst, ".git", "config")
		if !exists(t, target) {
			t.Errorf(".git content should be protected: %s", target)
		}
	})
}

// --- ヘルパー関数 ---

// ファイルを作成する
func createFile(t *testing.T, dir, name string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("content"), 0644); err != nil {
		t.Fatal(err)
	}
}

// ディレクトリを作成する
func createDir(t *testing.T, dir, name string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
}

// ファイルが存在するか確認する
func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	return err == nil
}
