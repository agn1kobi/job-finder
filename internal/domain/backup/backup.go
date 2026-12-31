// Package backup says what a backup is. How it is made is up to infrastructure.
package backup

import (
	"context"
	"io"
)

type Maker interface {
	Make(ctx context.Context) (file io.ReadCloser, rows int, err error)
}
