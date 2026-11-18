$ErrorActionPreference = 'Stop'
$install = Join-Path $env:RUNNER_TEMP ('gorilla-install-' + [guid]::NewGuid())
if ([IO.Path]::GetExtension($env:FIELDKIT_INSTALLER) -eq '.msi') {
  $process = Start-Process msiexec.exe -ArgumentList "/i `"$env:FIELDKIT_INSTALLER`" /qn /norestart INSTALLDIR=`"$install`"" -Wait -PassThru
} else {
  $process = Start-Process -FilePath $env:FIELDKIT_INSTALLER -ArgumentList "/VERYSILENT /SUPPRESSMSGBOXES /NORESTART /DIR=`"$install`"" -Wait -PassThru
}
if ($process.ExitCode) { throw "Installer exited $($process.ExitCode)" }
$exe = @(Get-ChildItem -LiteralPath $install -File -Recurse -Filter 'gorilla-opencode.exe')
if ($exe.Count -ne 1) { throw 'Expected one installed Gorilla OpenCode executable' }
$version = & $exe[0].FullName --version
if ($LASTEXITCODE -or $version -cne "v$env:FIELDKIT_VERSION") { throw "Installed Gorilla OpenCode reported $version" }
