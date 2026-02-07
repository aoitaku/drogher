package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/aoitaku/drogher/internal/gitutil"
	"github.com/aoitaku/drogher/internal/syncer"
)

var lfsExtensions = []string{
	"png", "jpg", "jpeg", "gif", "psd", "ai",
	"mp3", "wav", "ogg", "m4a",
	"zip", "tar", "gz", "exe", "dll",
}

// main は単なるエントリーポイント（薄いラッパー）になります
func main() {
	// os.Args[1:] (プログラム名を除いた引数) を渡す
	exitCode := run(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(exitCode)
}

// run はテスト可能なメインロジックです
// 引数、標準出力、標準エラー出力を受け取り、終了コード(int)を返します
func run(args []string, stdout, stderr io.Writer) int {
	// 1. フラグセットの作成 (テスト時に引数を差し替えるため)
	fs := flag.NewFlagSet("drogher", flag.ContinueOnError)
	fs.SetOutput(stderr) // エラー出力先を指定

	src := fs.String("src", "", "Source Dropbox path (Required)")
	dst := fs.String("dst", "", "Destination Git repository path (Required)")

	// 引数の解析
	if err := fs.Parse(args); err != nil {
		return 1
	}

	// 2. 必須チェック
	if *src == "" || *dst == "" {
		fmt.Fprintln(stderr, "❌ Error: Both -src and -dst arguments are required.")
		fs.Usage() // 使い方を表示
		return 1
	}

	fmt.Fprintf(stdout, "🚀 Drogher launching...\nSrc: %s\nDst: %s\n", *src, *dst)

	// 3. 同期実行
	if err := syncer.Mirror(*src, *dst); err != nil {
		fmt.Fprintf(stderr, "❌ Sync failed: %v\n", err)
		return 1
	}

	// 4. Git操作
	repo := gitutil.New(*dst)

	if err := repo.EnsureRepo(lfsExtensions); err != nil {
		fmt.Fprintf(stderr, "❌ Git init failed: %v\n", err)
		return 1
	}

	if err := repo.Commit("Sync from Dropbox"); err != nil {
		fmt.Fprintf(stderr, "❌ Commit failed: %v\n", err)
		return 1
	}

	fmt.Fprintln(stdout, "🎉 Mission Complete.")
	return 0 // 成功
}
