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
	originalWd, _ := os.Getwd()
	defer os.Chdir(originalWd)

	workDir := t.TempDir()
	os.Chdir(workDir)
	defer os.Chdir(originalWd) // おまじない (念のため二重にかけておく)

	t.Run("should fail if args are missing and no config exists", func(t *testing.T) {
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)

		args := []string{}
		exitCode := run(args, stdout, stderr)

		if exitCode != 1 {
			t.Errorf("Expected exit code 1, but got %d", exitCode)
		}

		// "Config error" (設定ファイルが見つからないエラー)
		if !strings.Contains(stderr.String(), "Config error") {
			t.Errorf("Stderr should contain config error, got: %s", stderr.String())
		}
	})

	t.Run("should succeed with valid directories", func(t *testing.T) {
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)

		src := t.TempDir()
		dst := t.TempDir()

		os.WriteFile(filepath.Join(src, "test.txt"), []byte("hello"), 0644)

		args := []string{"-src", src, "-dst", dst}
		exitCode := run(args, stdout, stderr)

		if exitCode != 0 {
			t.Errorf("Expected exit code 0, but got %d. Stderr: %s", exitCode, stderr.String())
		}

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
	t.Run("should work inside an existing git repo (nested)", func(t *testing.T) {
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)

		// 1. 親リポジトリ (Parent) を作成 & init
		parentDir := t.TempDir()

		// 親で git init してコミット可能な状態にする
		exec.Command("git", "-C", parentDir, "init").Run()
		exec.Command("git", "-C", parentDir, "config", "user.email", "test@example.com").Run()
		exec.Command("git", "-C", parentDir, "config", "user.name", "Test User").Run()
		// 初回コミットをしておく（HEADを作るため）
		exec.Command("git", "-C", parentDir, "commit", "--allow-empty", "-m", "root").Run()

		// 2. Sync元 (Src) と Sync先 (Dst = Parent/Child) の準備
		src := t.TempDir()
		dst := filepath.Join(parentDir, "sub", "folder") // 2階層深くしてみる

		// データ作成
		os.WriteFile(filepath.Join(src, "data.txt"), []byte("nested data"), 0644)

		// 3. 実行
		// ※ dstフォルダが存在しなくても、syncer.Mirror が親切に作ってくれるはず
		exitCode := run([]string{"-src", src, "-dst", dst}, stdout, stderr)

		// 4. 検証
		if exitCode != 0 {
			t.Fatalf("Run failed: %s", stderr.String())
		}

		// A: Parentには .git があるはず
		if _, err := os.Stat(filepath.Join(parentDir, ".git")); os.IsNotExist(err) {
			t.Error("Parent .git should exist")
		}

		// B: Dst (Sub folder) には .git が「ない」はず (親を使うから)
		if _, err := os.Stat(filepath.Join(dst, ".git")); !os.IsNotExist(err) {
			t.Error("Nested .git directory should NOT be created (it should use parent repo)")
		}

		// C: Dst に .gitattributes はあるはず (そのフォルダ専用の設定)
		if _, err := os.Stat(filepath.Join(dst, ".gitattributes")); os.IsNotExist(err) {
			t.Error(".gitattributes should be created in the sub folder")
		}

		// D: コミットが成功しているか (Parent側でログ確認)
		//    git log で "Sync from Dropbox" が記録されているか
		cmd := exec.Command("git", "log", "--oneline", "--", "sub/folder")
		cmd.Dir = parentDir
		out, _ := cmd.Output()
		if !strings.Contains(string(out), "Sync from Dropbox") {
			t.Errorf("Commit log not found in parent repo. Got: %s", string(out))
		}
	})
}

func TestRun_ConfigBehavior(t *testing.T) {
	// テスト実行前のカレントディレクトリを保存（あとで戻すため）
	originalWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(originalWd)

	t.Run("Case 1: Auto-generate config when args provided", func(t *testing.T) {
		// 1. テスト用の作業ディレクトリを作成して移動
		workDir := t.TempDir()
		if err := os.Chdir(workDir); err != nil {
			t.Fatal(err)
		}
		defer os.Chdir(originalWd)

		// 同期用のダミーフォルダ作成
		src := t.TempDir()
		dst := t.TempDir()
		os.WriteFile(filepath.Join(src, "test.txt"), []byte("data"), 0644)

		// 2. 引数付きで実行
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)
		args := []string{"-src", src, "-dst", dst}

		exitCode := run(args, stdout, stderr)

		// 3. 検証
		if exitCode != 0 {
			t.Fatalf("Run failed: %s", stderr.String())
		}

		// drogher.toml が生成されているか？
		tomlPath := filepath.Join(workDir, "drogher.toml")
		if _, err := os.Stat(tomlPath); os.IsNotExist(err) {
			t.Error("drogher.toml should be created automatically")
		}

		// 中身にパスが含まれているか？
		content, _ := os.ReadFile(tomlPath)
		// Windowsパスのバックスラッシュ対応のため、パスをそのまま比較せず部分一致を見る
		if !strings.Contains(string(content), "src =") || !strings.Contains(string(content), "dst =") {
			t.Errorf("TOML content seems invalid: %s", string(content))
		}
	})

	t.Run("Case 2: Load existing config when no args", func(t *testing.T) {
		// 1. 作業ディレクトリ作成 & 移動
		workDir := t.TempDir()
		if err := os.Chdir(workDir); err != nil {
			t.Fatal(err)
		}
		defer os.Chdir(originalWd)

		src := t.TempDir()
		dst := t.TempDir()
		os.WriteFile(filepath.Join(src, "existing.txt"), []byte("data"), 0644)

		// 2. drogher.toml を手動で配置 (TOMLの形式で書く)
		// Windowsパスのエスケープ問題を避けるため、filepath.ToSlash を使うと安全
		tomlContent := `
src = "` + filepath.ToSlash(src) + `"
dst = "` + filepath.ToSlash(dst) + `"
`
		if err := os.WriteFile("drogher.toml", []byte(tomlContent), 0644); err != nil {
			t.Fatal(err)
		}

		// 3. 引数なしで実行
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)
		args := []string{} // 引数なし

		exitCode := run(args, stdout, stderr)

		// 4. 検証
		if exitCode != 0 {
			t.Fatalf("Run failed with config: %s", stderr.String())
		}

		// 設定ファイルが読み込まれたログが出ているか
		if !strings.Contains(stdout.String(), "Loading drogher.toml") {
			t.Error("Should log loading of config file")
		}

		// 実際に同期が行われたか (Gitリポジトリができているか)
		if _, err := os.Stat(filepath.Join(dst, ".git")); os.IsNotExist(err) {
			t.Error("Sync did not run correctly using config paths")
		}
	})

	t.Run("Case 3: Fail when no args and no config", func(t *testing.T) {
		// 1. 作業ディレクトリ作成 & 移動
		workDir := t.TempDir()
		if err := os.Chdir(workDir); err != nil {
			t.Fatal(err)
		}
		defer os.Chdir(originalWd)

		// drogher.toml は作らない

		// 2. 引数なし実行
		stdout := new(bytes.Buffer)
		stderr := new(bytes.Buffer)
		exitCode := run([]string{}, stdout, stderr)

		// 3. 検証: エラーになるはず
		if exitCode == 0 {
			t.Error("Should fail when config is missing")
		}
		if !strings.Contains(stderr.String(), "Config error") {
			t.Errorf("Should show config error, got: %s", stderr.String())
		}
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
