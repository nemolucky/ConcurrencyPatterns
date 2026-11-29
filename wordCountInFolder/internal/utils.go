package internal

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/nemolucky/ConcurrencyPatterns/wordCountInFolder/domain"
)

func listFiles(ctx context.Context, folderPath string, out chan<- domain.Component) error {
	return filepath.WalkDir(folderPath, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("обход %q: %w", path, walkErr)
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if !entry.Type().IsRegular() || filepath.Ext(path) != ".txt" {
			return nil
		}

		select {
		case out <- domain.NewFile(entry.Name(), path):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})
}
