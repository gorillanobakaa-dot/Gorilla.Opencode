; Gorilla OpenCode Windows installer (Inno Setup 6).
; Why: the release policy (.github/fieldkit-release.yaml) requires a real installer for
; every system, because a release once shipped loose files with no way to install them.
; Build: ISCC /DAppVersion=0.1.174 /DSourceExe=PATH\gorilla-opencode.exe /DOutDir=DIR gorilla-opencode.iss
; Per-user install, no administrator rights: the same folder the program always used.

#ifndef AppVersion
  #error AppVersion is required (/DAppVersion=0.1.174)
#endif
#ifndef SourceExe
  #error SourceExe is required (/DSourceExe=path\to\gorilla-opencode.exe)
#endif
#ifndef OutDir
  #define OutDir "."
#endif

[Setup]
AppId={{8F3C2B1E-6A4D-4F7B-9C1E-0A7D5B3E2F41}
AppName=Gorilla OpenCode
AppVersion={#AppVersion}
AppPublisher=Gorilla OpenCode
DefaultDirName={localappdata}\Programs\Gorilla OpenCode
DisableDirPage=yes
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir={#OutDir}
OutputBaseFilename=gorilla-opencode-{#AppVersion}-windows-x86_64-setup
Compression=lzma2/max
SolidCompression=yes
ChangesEnvironment=yes
UninstallDisplayName=Gorilla OpenCode {#AppVersion}
WizardStyle=modern
; Windows has no way to pin from an installer: the last page says how.
InfoAfterFile={#SourcePath}\pin-hint.txt
CloseApplications=no

[Files]
Source: "{#SourceExe}"; DestDir: "{app}"; DestName: "gorilla-opencode.exe"; Flags: ignoreversion

; Shortcuts: conhost + the exe, icon = the exe, AppUserModelID org.gorilla.OpenCode (checked by .github/scripts/installers-proof).
[Icons]
; Always conhost, never wt.exe: Windows Terminal owns the window and its taskbar icon (owner order 2026-12-17).
; Guard: cmd/install_shortcut_guard_test.go and scripts/check-shortcuts.sh.
Name: "{userprograms}\Gorilla OpenCode"; Filename: "{sys}\conhost.exe"; Parameters: """{app}\gorilla-opencode.exe"""; IconFilename: "{app}\gorilla-opencode.exe"; AppUserModelID: "org.gorilla.OpenCode"; WorkingDir: "{userdocs}"
Name: "{userdesktop}\Gorilla OpenCode"; Filename: "{sys}\conhost.exe"; Parameters: """{app}\gorilla-opencode.exe"""; IconFilename: "{app}\gorilla-opencode.exe"; AppUserModelID: "org.gorilla.OpenCode"; WorkingDir: "{userdocs}"

[Registry]
; Put the program folder on the user's PATH once, so `gorilla-opencode` works in any terminal.
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Check: NeedsAddPath(ExpandConstant('{app}'))

[Run]
Filename: "{app}\gorilla-opencode.exe"; Parameters: "--version"; Flags: runhidden waituntilterminated; StatusMsg: "Checking that the program starts..."

[Code]
function NeedsAddPath(Dir: string): Boolean;
var
  Path: string;
begin
  if not RegQueryStringValue(HKCU, 'Environment', 'Path', Path) then
  begin
    Result := True;
    exit;
  end;
  Result := Pos(';' + Uppercase(Dir) + ';', ';' + Uppercase(Path) + ';') = 0;
end;


procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  Path, Dir: string;
  P: Integer;
begin
  if CurUninstallStep <> usPostUninstall then exit;
  if not RegQueryStringValue(HKCU, 'Environment', 'Path', Path) then exit;
  Dir := ExpandConstant('{app}');
  P := Pos(';' + Uppercase(Dir), Uppercase(Path));
  if P > 0 then
  begin
    Delete(Path, P, Length(Dir) + 1);
    RegWriteExpandStringValue(HKCU, 'Environment', 'Path', Path);
  end;
end;
