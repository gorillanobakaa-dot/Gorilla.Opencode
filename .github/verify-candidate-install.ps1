# Installs the Windows candidate for real (per user, default folder) and checks each item of the installer
# checklist on disk. Writes {id: true} to $env:FIELDKIT_CHECKS; an id that is not proven is left out and the
# release is refused. Used by release-candidate.yml and installers-proof.yml (one script, two callers).
$ErrorActionPreference = 'Stop'
$checks = [ordered]@{}
function Mark($id, $ok, $why) {
  if ($ok) { $checks[$id] = $true; Write-Host "PASS $id" } else { Write-Host "FAIL $id : $why" }
}
function Save { if ($env:FIELDKIT_CHECKS) { ($checks | ConvertTo-Json -Compress) | Set-Content -LiteralPath $env:FIELDKIT_CHECKS -Encoding ascii } }

$appName = 'Gorilla OpenCode'
$aumid = 'org.gorilla.OpenCode'
$dir = Join-Path $env:LOCALAPPDATA "Programs\$appName"
$exe = Join-Path $dir 'gorilla-opencode.exe'
$startLnk = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\$appName.lnk"
$deskLnk = Join-Path ([Environment]::GetFolderPath('Desktop')) "$appName.lnk"
$uninstKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\{8F3C2B1E-6A4D-4F7B-9C1E-0A7D5B3E2F41}_is1'

function Test-Shortcut($path) {
  if (-not (Test-Path -LiteralPath $path)) { return $false }
  $lnk = (New-Object -ComObject WScript.Shell).CreateShortcut($path)
  $iconFile = ($lnk.IconLocation -split ',')[0]
  $target = [IO.Path]::GetFileName($lnk.TargetPath).ToLowerInvariant()
  $bytes = [IO.File]::ReadAllBytes($path)
  # the AppUserModelID sits in the property store as UTF-16 at any byte offset: look at both alignments
  $hasId = [Text.Encoding]::Unicode.GetString($bytes).Contains($aumid) -or [Text.Encoding]::Unicode.GetString($bytes, 1, $bytes.Length - 1).Contains($aumid)
  $ok = ($target -eq 'conhost.exe') -and ($target -ne 'wt.exe') -and ($iconFile -ieq $exe) -and $hasId
  if (-not $ok) { Write-Host "  $path : target=$($lnk.TargetPath) args=$($lnk.Arguments) icon=$($lnk.IconLocation) aumid=$hasId" }
  return $ok
}

if (Test-Path -LiteralPath $dir) { throw "$dir exists before the install: the runner is not clean" }
if ([IO.Path]::GetExtension($env:FIELDKIT_INSTALLER) -eq '.msi') { throw 'An .msi is not the installer of this project; the checklist is for the Inno Setup setup.exe' }
$process = Start-Process -FilePath $env:FIELDKIT_INSTALLER -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru
if ($process.ExitCode) { throw "Installer exited $($process.ExitCode)" }

Mark 'install_dir' (Test-Path -LiteralPath $exe) "no $exe"
$version = if (Test-Path -LiteralPath $exe) { & $exe --version } else { '' }
if ($version -cne "v$env:FIELDKIT_VERSION" -and $version -cne "$env:FIELDKIT_VERSION") { throw "Installed Gorilla OpenCode reported '$version', wanted v$env:FIELDKIT_VERSION" }

Mark 'start_menu' (Test-Shortcut $startLnk) 'Start menu shortcut missing or wrong (target conhost, icon = exe, AppUserModelID)'
Mark 'desktop_shortcut' (Test-Shortcut $deskLnk) 'Desktop shortcut missing or wrong (target conhost, icon = exe, AppUserModelID)'

$userPath = (Get-Item 'HKCU:\Environment').GetValue('Path', '', 'DoNotExpandEnvironmentNames')
Mark 'on_path' (($userPath -split ';') -contains $dir) 'the program folder is not on the user PATH'

# no_shadow_copy: a new terminal's PATH (machine, then user) finds the installed exe first, and only that one; the
# Start menu and Desktop shortcuts point at it (Test-Shortcut checks their icon is $exe).
$machinePath = [Environment]::GetEnvironmentVariable('Path', 'Machine')
$found = @(([Environment]::ExpandEnvironmentVariables("$machinePath;$userPath") -split ';') | Where-Object { $_ } |
  ForEach-Object { Join-Path $_ 'gorilla-opencode.exe' } | Where-Object { Test-Path -LiteralPath $_ } |
  ForEach-Object { (Resolve-Path -LiteralPath $_).Path } | Select-Object -Unique)
Mark 'no_shadow_copy' (($found.Count -eq 1) -and ($found[0] -ieq $exe)) "another gorilla-opencode.exe is on PATH: $($found -join ', ')"

Add-Type -Namespace Fk -Name Icons -MemberDefinition '[System.Runtime.InteropServices.DllImport("shell32.dll", CharSet = System.Runtime.InteropServices.CharSet.Unicode)] public static extern uint ExtractIconEx(string file, int index, System.IntPtr[] large, System.IntPtr[] small, uint n);'
$icons = [Fk.Icons]::ExtractIconEx($exe, -1, $null, $null, 0)
Mark 'exe_icon' ($icons -ge 1) 'the .exe has no icon resource'

$entry = Get-ItemProperty -LiteralPath $uninstKey -ErrorAction SilentlyContinue
Mark 'apps_entry' ($entry -and $entry.UninstallString -and $entry.DisplayName -like "$appName*") 'no Settings > Apps entry with an uninstaller'

$hint = Get-Content -Raw -LiteralPath 'packaging/windows/pin-hint.txt' -ErrorAction SilentlyContinue
$iss = Get-Content -Raw -LiteralPath 'packaging/windows/gorilla-opencode.iss'
Mark 'pin_hint' (($hint -match 'Pin to taskbar') -and ($iss -match 'InfoAfterFile=.*pin-hint\.txt')) 'the last installer page does not say: right-click > Pin to taskbar'

$unins = Join-Path $dir 'unins000.exe'
$un = Start-Process -FilePath $unins -ArgumentList '/VERYSILENT /SUPPRESSMSGBOXES /NORESTART' -Wait -PassThru
Start-Sleep -Seconds 3
$userPathAfter = (Get-Item 'HKCU:\Environment').GetValue('Path', '', 'DoNotExpandEnvironmentNames')
$clean = ($un.ExitCode -eq 0) -and -not (Test-Path -LiteralPath $exe) -and -not (Test-Path -LiteralPath $startLnk) `
  -and -not (Test-Path -LiteralPath $deskLnk) -and -not (Test-Path -LiteralPath $uninstKey)
Mark 'uninstall_clean' $clean "files, shortcuts or the Apps entry are left after the uninstall (exit $($un.ExitCode))"
if ($userPathAfter -split ';' -contains $dir) { Write-Host "NOTE the PATH entry stays after uninstall"; $checks.Remove('uninstall_clean') }
Save
