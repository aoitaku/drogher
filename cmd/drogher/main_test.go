package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	t.Run("should fail if args are missing", func(t *testing.T) {
		// 出力をキャプチャするためのバッファ
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)

		// 引数なしで実行
		args := []string{}
		exitCode := run(args, stdout, stderr)

		// 検証: 終了コードは 1
		if exitCode != 1 {
			t.Errorf("Expected exit code 1, but got %d", exitCode)
		}

		// 検証: エラーメッセージが含まれているか
		if !strings.Contains(stderr.String(), "Error: Both -src and -dst arguments are required") {
			t.Errorf("Stderr should contain error message, got: %s", stderr.String())
		}
	})

	t.Run("should succeed with valid directories", func(t *testing.T) {
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)

		// テスト用の一時ディレクトリ作成
		src := t.TempDir()
		dst := t.TempDir()

		// ダミーファイル作成
		os.WriteFile(src+"/test.txt", []byte("hello"), 0644)

		// 正しい引数で実行 (-src ... -dst ...)
		args := []string{"-src", src, "-dst", dst}
		exitCode := run(args, stdout, stderr)

		// 検証: 終了コードは 0 (成功)
		if exitCode != 0 {
			t.Errorf("Expected exit code 0, but got %d. Stderr: %s", exitCode, stderr.String())
		}

		// 検証: 完了メッセージが出ているか
		if !strings.Contains(stdout.String(), "Mission Complete") {
			t.Errorf("Stdout should contain success message, got: %s", stdout.String())
		}

		// (オプション) 本当にGitリポジトリができているか確認
		if _, err := os.Stat(dst + "/.git"); os.IsNotExist(err) {
			t.Error(".git directory should be created")
		}
	})
	t.Run("should handle existing git repo correctly", func(t *testing.T) {
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)

		src := t.TempDir()
		dst := t.TempDir()

		// 1. 初期状態: ファイルを一つ作って初回同期を実行
		os.WriteFile(filepath.Join(src, "file1.txt"), []byte("v1"), 0644)

		exitCode := run([]string{"-src", src, "-dst", dst}, stdout, stderr)
		if exitCode != 0 {
			t.Fatalf("First run failed. Stderr: %s", stderr.String())
		}

		// 検証: 初回コミットができているはず (コミット数: 1)
		if countCommits(t, dst) != 1 {
			t.Fatal("Expected 1 commit after first run")
		}

		// --- ケースA: 差分がない場合 (何もしない) ---
		t.Run("no changes", func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()

			// 何も変更せずに2回目を実行
			exitCode := run([]string{"-src", src, "-dst", dst}, stdout, stderr)

			if exitCode != 0 {
				t.Fatalf("Second run failed: %s", stderr.String())
			}

			// 検証: コミット数は 1 のまま (増えていないこと)
			if count := countCommits(t, dst); count != 1 {
				t.Errorf("Commits should not increase. Got %d, want 1", count)
			}

			// 検証: "No changes to commit" 的なメッセージが出ているか確認
			// (gitutilの実装によっては標準出力に出るはず)
			// ※ もし実装側でメッセージを出していなければ、ここはスキップでもOK
		})

		// --- ケースB: 差分がある場合 (コミットする) ---
		t.Run("has changes", func(t *testing.T) {
			stdout.Reset()
			stderr.Reset()

			// src側でファイルを変更 & 追加
			os.WriteFile(filepath.Join(src, "file1.txt"), []byte("v2-updated"), 0644)
			os.WriteFile(filepath.Join(src, "file2.txt"), []byte("new-file"), 0644)

			// 3回目を実行
			exitCode := run([]string{"-src", src, "-dst", dst}, stdout, stderr)
			if exitCode != 0 {
				t.Fatalf("Third run failed: %s", stderr.String())
			}

			// 検証: コミット数が 2 に増えていること
			if count := countCommits(t, dst); count != 2 {
				t.Errorf("Commits should increase. Got %d, want 2", count)
			}

			// 検証: 最新のファイル内容が反映されているか
			content, _ := os.ReadFile(filepath.Join(dst, "file1.txt"))
			if string(content) != "v2-updated" {
				t.Errorf("File content mismatch. Got %s", string(content))
			}
		})
	})
}

// --- ヘルパー関数 ---

// countCommits は指定されたリポジトリの現在のコミット数を返します
func countCommits(t *testing.T, dir string) int {
	t.Helper()
	cmd := exec.Command("git", "rev-list", "--count", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		// まだコミットがない場合（エラー）は 0 を返す
		return 0
	}

	// 1. 余計な改行や空白を取り除く (重要！)
	// git rev-list は "1\n" のように改行付きで出力するため、
	// これをやらないと Atoi が "invalid syntax" エラーになります。
	countStr := strings.TrimSpace(string(out))

	// 2. 文字列を数値に変換
	count, err := strconv.Atoi(countStr)
	if err != nil {
		t.Fatalf("Failed to parse commit count: %v (input: %q)", err, countStr)
	}

	return count
}
