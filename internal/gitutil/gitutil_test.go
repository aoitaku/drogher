package gitutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 1. リポジトリ初期化と LFS 設定のテスト
func TestEnsureRepo(t *testing.T) {
	dir := t.TempDir()
	repo := New(dir)
	lfsExts := []string{"png", "mp3"}

	// 初回実行
	if err := repo.EnsureRepo(lfsExts); err != nil {
		t.Fatalf("First EnsureRepo failed: %v", err)
	}

	// 検証: .git があるか
	if _, err := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(err) {
		t.Error(".git directory not created")
	}

	// 検証: .gitattributes の中身
	attrPath := filepath.Join(dir, ".gitattributes")
	content, _ := os.ReadFile(attrPath)
	if !strings.Contains(string(content), "*.png filter=lfs") {
		t.Errorf("LFS config missing for png. Got: %s", string(content))
	}

	// 2回目実行 (冪等性の確認: エラーにならないこと)
	if err := repo.EnsureRepo(lfsExts); err != nil {
		t.Fatalf("Second EnsureRepo failed: %v", err)
	}
}

// 2. 変更検知 (HasChanges) のテスト
func TestHasChanges(t *testing.T) {
	dir := t.TempDir()
	repo := New(dir)
	_ = repo.EnsureRepo(nil) // ここで .gitattributes が作られる

	// ★追加: テスト開始前に .gitattributes をコミットして、リポジトリを綺麗な状態にする
	exec.Command("git", "-C", dir, "add", ".").Run()
	exec.Command("git", "-C", dir, "commit", "-m", "Initial setup").Run()

	// ケースA: 何もない状態 (これで本当にクリーンになる)
	if repo.HasChanges() {
		t.Error("Should report no changes on clean repo")
	}

	// ケースB: Untracked file (未追跡ファイル) がある状態
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("hello"), 0644)
	if !repo.HasChanges() {
		t.Error("Should report changes when untracked file exists")
	}

	// ケースC: Staged file (add済み) がある状態
	exec.Command("git", "-C", dir, "add", ".").Run()
	if !repo.HasChanges() {
		t.Error("Should report changes when file is staged")
	}
}

// 3. コミット成功のテスト
func TestCommit_Success(t *testing.T) {
	dir := t.TempDir()
	repo := New(dir)
	_ = repo.EnsureRepo(nil)

	// コミットできるように最低限のConfigを設定（テスト環境依存を防ぐ）
	setupGitIdentity(t, dir)

	// ファイル作成
	os.WriteFile(filepath.Join(dir, "test.txt"), []byte("v1"), 0644)

	// コミット実行
	if err := repo.Commit("Initial commit"); err != nil {
		t.Fatalf("Commit failed: %v", err)
	}

	// ログを確認
	cmd := exec.Command("git", "log", "--oneline")
	cmd.Dir = dir
	out, _ := cmd.Output()
	if !strings.Contains(string(out), "Initial commit") {
		t.Errorf("Commit log not found. Got: %s", string(out))
	}

	// 変更がない状態で再コミット -> エラーにならないはず (何もしない)
	if err := repo.Commit("Second commit"); err != nil {
		t.Errorf("Commit with no changes should not return error: %v", err)
	}
}

// 4. 異常系: Git Config不備によるコミット失敗のテスト
func TestCommit_Failure_NoConfig(t *testing.T) {
	dir := t.TempDir()
	repo := New(dir)
	_ = repo.EnsureRepo(nil)

	// ファイルを作る
	os.WriteFile(filepath.Join(dir, "fail.txt"), []byte("fail"), 0644)

	// ★重要: 環境変数を上書きして、Globalの .gitconfig を無視させる
	// これにより "user.email", "user.name" が未設定の状態を強制的に作る
	// Gitの仕様: GIT_CONFIG_NOSYSTEM=1, HOME=/dev/null 等で設定を無効化
	repo.run = func(args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		// 環境変数を空っぽに近い状態にする (PATHだけ残さないとgitが見つからない場合があるため注意)
		// Windows/Linuxで挙動が違うため、明示的に CONFIG 系の変数を無効化
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=",
			"GIT_AUTHOR_EMAIL=",
			"GIT_COMMITTER_NAME=",
			"GIT_COMMITTER_EMAIL=",
			"GIT_CONFIG_GLOBAL=/dev/null",
			"GIT_CONFIG_SYSTEM=/dev/null",
		)
		return cmd.Run()
	}

	// コミットを試みる -> 失敗するはず
	// (Author identity unknown エラーが出る)
	err := repo.Commit("Should fail")

	if err == nil {
		t.Error("Commit should fail when user identity is missing, but it succeeded")
	} else {
		t.Logf("Expected error received: %v", err)
	}
}
func TestEnsureRepo_Subdirectory(t *testing.T) {
	// 1. 親リポジトリ (Parent Repo) を作成
	parentDir := t.TempDir()

	// 親ディレクトリで git init しておく
	if err := exec.Command("git", "-C", parentDir, "init").Run(); err != nil {
		t.Fatalf("Failed to init parent repo: %v", err)
	}

	// コミットできるようにユーザー設定をしておく (以前作ったヘルパーを使用)
	setupGitIdentity(t, parentDir)

	// 親で一度コミットしておく（リポジトリを正常な状態にする）
	exec.Command("git", "-C", parentDir, "commit", "--allow-empty", "-m", "root commit").Run()

	// 2. 同期先となるサブディレクトリ (Child Dir) を作成
	// 例: parentDir/assets/dropbox_sync
	childDir := filepath.Join(parentDir, "assets", "dropbox_sync")
	if err := os.MkdirAll(childDir, 0755); err != nil {
		t.Fatal(err)
	}

	// 3. テスト対象を実行
	// childDir をターゲットにして gitutil を初期化
	repo := New(childDir)
	lfsExts := []string{"png", "jpg"}

	if err := repo.EnsureRepo(lfsExts); err != nil {
		t.Fatalf("EnsureRepo failed: %v", err)
	}

	// 4. 検証

	// A: childDir 直下に .git フォルダが「作られていない」こと
	//    (もし作られていたら、入れ子リポジトリになってしまっている！)
	if _, err := os.Stat(filepath.Join(childDir, ".git")); !os.IsNotExist(err) {
		t.Error("Should NOT run 'git init' inside a subdirectory of an existing repo")
	}

	// B: .gitattributes は childDir 直下に「作られている」こと
	//    (そのフォルダ専用の設定ファイルとして配置されるべき)
	attrPath := filepath.Join(childDir, ".gitattributes")
	if _, err := os.Stat(attrPath); os.IsNotExist(err) {
		t.Error(".gitattributes should be created in the target directory")
	}

	// C: 中身の確認
	content, _ := os.ReadFile(attrPath)
	if !strings.Contains(string(content), "*.png filter=lfs") {
		t.Errorf("LFS config missing. Got: %s", string(content))
	}

	// D: ちゃんと親リポジトリの一部として認識されているか？
	//    childDir 内で git rev-parse --show-toplevel を叩いて確認
	cmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	cmd.Dir = childDir
	if err := cmd.Run(); err != nil {
		t.Errorf("childDir should be inside a work tree")
	}
}

// --- ヘルパー ---

// テスト用のGitユーザー設定を行う
func setupGitIdentity(t *testing.T, dir string) {
	exec.Command("git", "-C", dir, "config", "user.email", "test@example.com").Run()
	exec.Command("git", "-C", dir, "config", "user.name", "Test User").Run()
}
