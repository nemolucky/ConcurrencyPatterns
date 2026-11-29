package internal

import (
	"context"

	"github.com/nemolucky/ConcurrencyPatterns/wordCountInFolder/domain"
	"golang.org/x/sync/errgroup"
)

func Generate(ctx context.Context, group *errgroup.Group, folderPath string) <-chan domain.Component {
	out := make(chan domain.Component)

	group.Go(func() error {
		defer close(out)
		return listFiles(ctx, folderPath, out)
	})

	return out
}
