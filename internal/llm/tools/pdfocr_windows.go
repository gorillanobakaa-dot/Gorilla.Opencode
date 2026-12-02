package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// windowsPDFScript renders pages of $env:GORILLA_PDF into $env:GORILLA_PDF_DIR
// with Windows.Data.Pdf, the engine built into Windows 10 and 11. Same road as
// ocr_windows.go: no dependency, no download, offline.
const windowsPDFScript = `
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null = [Windows.Storage.StorageFile, Windows.Storage, ContentType = WindowsRuntime]
$null = [Windows.Storage.StorageFolder, Windows.Storage, ContentType = WindowsRuntime]
$null = [Windows.Data.Pdf.PdfDocument, Windows.Data.Pdf, ContentType = WindowsRuntime]
$methods = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 }
$asTask = ($methods | Where-Object { $_.GetParameters()[0].ParameterType.Name -eq ('IAsyncOperation' + [char]96 + '1') })[0]
$asAction = ($methods | Where-Object { $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction' })[0]
function Await($op, [Type]$type) {
  $task = $asTask.MakeGenericMethod($type).Invoke($null, @($op))
  [void]$task.Wait(-1)
  $task.Result
}
$file = Await ([Windows.Storage.StorageFile]::GetFileFromPathAsync($env:GORILLA_PDF)) ([Windows.Storage.StorageFile])
$doc = Await ([Windows.Data.Pdf.PdfDocument]::LoadFromFileAsync($file)) ([Windows.Data.Pdf.PdfDocument])
$folder = Await ([Windows.Storage.StorageFolder]::GetFolderFromPathAsync($env:GORILLA_PDF_DIR)) ([Windows.Storage.StorageFolder])
$count = [Math]::Min([int]$doc.PageCount, [int]$env:GORILLA_PDF_PAGES)
for ($i = 0; $i -lt $count; $i++) {
  $page = $doc.GetPage($i)
  $out = Await ($folder.CreateFileAsync(('page-{0:d3}.png' -f ($i + 1)))) ([Windows.Storage.StorageFile])
  $stream = Await ($out.OpenAsync([Windows.Storage.FileAccessMode]::ReadWrite)) ([Windows.Storage.Streams.IRandomAccessStream])
  $options = New-Object Windows.Data.Pdf.PdfPageRenderOptions
  $options.DestinationWidth = 1800
  [void]$asAction.Invoke($null, @($page.RenderToStreamAsync($stream, $options))).Wait(-1)
  $stream.Dispose()
  $page.Dispose()
}
`

func windowsRenderPDF(ctx context.Context, path, dir string, pages int) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, windowsPowerShell51(),
		"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-EncodedCommand", encodePS(windowsPDFScript))
	cmd.Env = append(os.Environ(), "GORILLA_PDF="+abs, "GORILLA_PDF_DIR="+dir, fmt.Sprintf("GORILLA_PDF_PAGES=%d", pages))
	hideConsole(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("Windows could not render the PDF: %s", firstLine(firstNonEmpty(string(out), err.Error())))
	}
	return nil
}
