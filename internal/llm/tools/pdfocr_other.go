//go:build !windows

package tools

import (
	"context"
	"errors"
)

func windowsRenderPDF(context.Context, string, string, int) error {
	return errors.New("pdftoppm is not installed (package poppler-utils, or `brew install poppler`)")
}
