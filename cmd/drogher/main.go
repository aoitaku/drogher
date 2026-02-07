package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/aoitaku/drogher/internal/gitutil"
	"github.com/aoitaku/drogher/internal/syncer"
)

// LFS管理したい拡張子リスト
var lfsExtensions = []string{
	"png", "jpg", "jpeg", "gif", "psd", "ai",
	"mp3", "wav", "ogg", "m4a",
	"zip", "tar", "gz", "exe", "dll",
}

func main() {
	// 1. デフォルト値を空文字 "" に変更
	src := flag.String("src", "", "Source Dropbox path (Required)")
	dst := flag.String("dst", "", "Destination Git repository path (Required)")
	flag.Parse()

	// 2. 必須チェック (ガード節)
	if *src == "" || *dst == "" {
		fmt.Fprintln(os.Stderr, "❌ Error: Both -src and -dst arguments are required.")
		fmt.Fprintln(os.Stderr, "Usage:")
		flag.PrintDefaults() // 使い方を表示
		os.Exit(1)
	}

	// ※ テストデータ生成関数(prepareTestData)がもし残っていたら、削除してください。
	// 本番パスを指定した時に不要なファイルが作られるのを防ぐためです。

	fmt.Printf("🚀 Drogher launching...\nSrc: %s\nDst: %s\n", *src, *dst)

	// 3. 同期実行
	if err := syncer.Mirror(*src, *dst); err != nil {
		fmt.Printf("❌ Sync failed: %v\n", err)
		os.Exit(1)
	}

	// 4. Git操作
	repo := gitutil.New(*dst)

	if err := repo.EnsureRepo(lfsExtensions); err != nil {
		fmt.Printf("❌ Git init failed: %v\n", err)
		os.Exit(1)
	}

	if err := repo.Commit("Sync from Dropbox"); err != nil {
		fmt.Printf("❌ Commit failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("🎉 Mission Complete.")
}
