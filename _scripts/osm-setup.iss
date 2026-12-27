#define MyAppName "OSM"
#define MyAppVersion "1.0.0"
#define MyAppPublisher "REX"
#define MyAppExeName "osm.exe"

[Setup]
AppId={{6DFB5A4D-5A8D-4E60-9F6B-4F3D1F3A9D10}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={localappdata}\odex\bin
DefaultGroupName={#MyAppName}
UninstallDisplayIcon={app}\{#MyAppExeName}
OutputDir={#SourcePath}\dist
OutputBaseFilename=osm-setup
Compression=lzma
SolidCompression=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible arm64
ArchitecturesInstallIn64BitMode=x64compatible arm64

[Files]
Source: "{#SourcePath}\..\osm.exe"; DestDir: "{app}"; DestName: "{#MyAppExeName}"; Flags: ignoreversion

[Registry]
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{code:GetUserPath}"

[Code]
var
  PreviousUserPath: string;

function GetUserPath(Param: string): string;
var
  AppDir, UserPath: string;
begin
  AppDir := ExpandConstant('{app}');
  if not RegQueryStringValue(HKCU, 'Environment', 'Path', UserPath) then
    UserPath := '';

  if (Pos(LowerCase(AppDir), LowerCase(';' + UserPath + ';')) = 0) then
  begin
    if UserPath <> '' then
      UserPath := UserPath + ';';
    UserPath := UserPath + AppDir;
  end;
  Result := UserPath;
end;

procedure AddUserPath;
begin
  PreviousUserPath := GetUserPath('');
  RegWriteExpandStringValue(HKCU, 'Environment', 'Path', PreviousUserPath);
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
    AddUserPath;
end;
