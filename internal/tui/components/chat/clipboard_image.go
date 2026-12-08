package chat

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/atotto/clipboard"
	"github.com/opencode-ai/opencode/internal/message"
	"github.com/opencode-ai/opencode/internal/osutil"
)

// readClipboardImageFunc and readClipboardTextFunc are replaceable in tests.
var (
	readClipboardImageFunc = readSystemClipboardPNG
	readClipboardTextFunc  = clipboard.ReadAll
)

// SetClipboardImageReaderForTest swaps the clipboard image reader and returns
// a restore function. For tests only.
func SetClipboardImageReaderForTest(fn func(context.Context) ([]byte, error)) func() {
	prev := readClipboardImageFunc
	readClipboardImageFunc = fn
	return func() { readClipboardImageFunc = prev }
}

// SetClipboardTextReaderForTest swaps the clipboard text reader and returns a
// restore function. For tests only.
func SetClipboardTextReaderForTest(fn func() (string, error)) func() {
	prev := readClipboardTextFunc
	readClipboardTextFunc = fn
	return func() { readClipboardTextFunc = prev }
}

// ReadClipboardText reads plain text from the system clipboard.
func ReadClipboardText() (string, error) {
	return readClipboardTextFunc()
}

// ReadClipboardImage reads a PNG image from the system clipboard (Windows,
// Linux Wayland via wl-paste, or Linux X11 via xclip). Returns (nil, nil) when
// the clipboard does not hold an image. Never triggered by right-click.
func ReadClipboardImage(ctx context.Context) (*message.Attachment, error) {
	data, err := readClipboardImageFunc(ctx)
	if err != nil || len(data) == 0 {
		return nil, err
	}
	name := fmt.Sprintf("clipboard-%d.png", time.Now().UnixNano())
	return &message.Attachment{
		FilePath: name,
		FileName: name,
		MimeType: "image/png",
		Content:  data,
	}, nil
}

func readSystemClipboardPNG(ctx context.Context) ([]byte, error) {
	tctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	switch runtime.GOOS {
	case "windows":
		tmp := filepath.Join(os.TempDir(), fmt.Sprintf("gorilla-clip-%d.png", time.Now().UnixNano()))
		defer os.Remove(tmp)
		script := fmt.Sprintf(
			"Add-Type -AssemblyName System.Windows.Forms; $img = [System.Windows.Forms.Clipboard]::GetImage(); if ($img -ne $null) { $img.Save('%s', [System.Drawing.Imaging.ImageFormat]::Png) }",
			tmp,
		)
		cmd := osutil.HideWindow(exec.CommandContext(tctx, "powershell", "-NoProfile", "-NonInteractive", "-STA", "-Command", script))
		if err := cmd.Run(); err != nil {
			return nil, nil
		}
		data, err := os.ReadFile(tmp)
		if err != nil || len(data) == 0 {
			return nil, nil
		}
		return data, nil

	case "linux":
		// Wayland first when WAYLAND_DISPLAY is set.
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if p, err := exec.LookPath("wl-paste"); err == nil {
				var out bytes.Buffer
				cmd := osutil.HideWindow(exec.CommandContext(tctx, p, "--no-newline", "--type", "image/png"))
				cmd.Stdout = &out
				if cmd.Run() == nil && out.Len() > 0 {
					return out.Bytes(), nil
				}
			}
		}
		// X11 fallback via xclip.
		if p, err := exec.LookPath("xclip"); err == nil {
			var out bytes.Buffer
			cmd := osutil.HideWindow(exec.CommandContext(tctx, p, "-selection", "clipboard", "-t", "image/png", "-o"))
			cmd.Stdout = &out
			if cmd.Run() == nil && out.Len() > 0 {
				return out.Bytes(), nil
			}
		}
		return nil, nil
	default:
		return nil, nil
	}
}

// formatPictureAttachmentSummary returns a one-line summary for attached
// pictures (e.g. "1 picture attached (Ctrl+R to remove)").
func formatPictureAttachmentSummary(attachments []message.Attachment) string {
	pics := 0
	for _, a := range attachments {
		if len(a.MimeType) >= 6 && a.MimeType[:6] == "image/" {
			pics++
		}
	}
	if pics == 0 {
		return ""
	}
	if pics == 1 {
		return "1 picture attached (Ctrl+R to remove)"
	}
	return fmt.Sprintf("%d pictures attached (Ctrl+R to remove)", pics)
}
