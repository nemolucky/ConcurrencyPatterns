package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/nemolucky/ConcurrencyPatterns/wordCountInFolder/internal"
	"golang.org/x/sync/errgroup"
)

func main() {
	os.Exit(run())
}

func run() int {
	dir := flag.String("dir", "", "папка с .txt-файлами")
	workers := flag.Int("workers", 5, "число воркеров")
	flag.Parse()

	if *dir == "" || *workers < 1 {
		fmt.Fprintln(os.Stderr, "Укажи -dir и задай -workers больше нуля")
		flag.Usage()
		return 2
	}

	info, err := os.Lstat(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "проверка папки %q: %v\n", *dir, err)
		return 1
	}
	if !info.IsDir() {
		fmt.Fprintf(os.Stderr, "%q: ожидается папка\n", *dir)
		return 1
	}

	parent, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	group, ctx := errgroup.WithContext(parent)

	files := internal.Generate(ctx, group, *dir)
	entries, done := internal.JobsWorkerPool(ctx, group, *workers, files)
	resultMap := internal.CollectResults(entries)

	err = <-done
	if parent.Err() != nil {
		fmt.Fprintln(os.Stderr, "Подсчет прерван")
		return 130
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}

	for path, count := range resultMap {
		if path == internal.TOTAL {
			continue
		}
		fmt.Printf("%s: %d\n", path, count)
	}

	fmt.Printf("%s: %d\n", internal.TOTAL, resultMap[internal.TOTAL])
	return 0
}
