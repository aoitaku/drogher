package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/aoitaku/drogher/internal/config"
	"github.com/aoitaku/drogher/internal/gitutil"
	"github.com/aoitaku/drogher/internal/syncer"
)

// ビルド時に -ldflags で値を埋め込む変数
// デフォルト値は "dev" にしておくと、go run で動かした時に分かる
var (
	version  = "dev"
	revision = "none"
)

var lfsExtensions = []string{
	"png", "jpg", "jpeg", "gif", "psd", "ai",
	"mp3", "wav", "ogg", "m4a",
	"zip", "tar", "gz", "exe", "dll",
}

func main() {
	// os.Exit は main で呼ぶ
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("drogher", flag.ContinueOnError)
	fs.SetOutput(stderr)

	srcFlag := fs.String("src", "", "Source Dropbox path")
	dstFlag := fs.String("dst", "", "Destination Git repository path")
	verFlag := fs.Bool("version", false, "Print version information")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	// バージョンを表示して即終了
	if *verFlag {
		fmt.Fprintf(stdout, "Drogher %s (rev: %s)\n", version, revision)
		fmt.Fprintf(stdout, "Go: %s, OS/Arch: %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return 0
	}

	var src, dst string

	// ケースA: 引数が指定されている場合 -> 「初期設定 & 即実行」モード
	if *srcFlag != "" && *dstFlag != "" {
		src = *srcFlag
		dst = *dstFlag

		// drogher.toml がなければ作成する
		if err := config.Save(src, dst); err != nil {
			fmt.Fprintf(stderr, "⚠️ Warning: Failed to create config file: %v\n", err)
			// 設定ファイル作成失敗は致命的ではないので続行
		}

	} else {
		// ケースB: 引数がない場合 -> 「設定ファイル読み込み」モード
		fmt.Fprintln(stdout, "📂 Loading drogher.toml...")
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintf(stderr, "❌ Config error: %v\n", err)
			fmt.Fprintln(stderr, "To initialize, run with arguments:")
			fmt.Fprintln(stderr, "  drogher -src <DropboxPath> -dst <GitRepoPath>")
			return 1
		}
		src = cfg.Src
		dst = cfg.Dst
	}

	fmt.Fprintf(stdout, "🚀 Drogher launching...\nSrc: %s\nDst: %s\n", src, dst)

	// --- 以下、同期ロジック (変更なし) ---

	if err := syncer.Mirror(src, dst); err != nil {
		fmt.Fprintf(stderr, "❌ Sync failed: %v\n", err)
		return 1
	}

	repo := gitutil.New(dst)
	if err := repo.EnsureRepo(lfsExtensions); err != nil {
		fmt.Fprintf(stderr, "❌ Git init failed: %v\n", err)
		return 1
	}

	if err := repo.Commit("Sync from Dropbox"); err != nil {
		fmt.Fprintf(stderr, "❌ Commit failed: %v\n", err)
		return 1
	}

	fmt.Fprintln(stdout, "🎉 Mission Complete.")
	return 0
}
