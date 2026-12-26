Unicode true
SetCompressor /SOLID lzma
RequestExecutionLevel admin
ManifestDPIAware true

!ifndef VERSION
  !define VERSION "0.1.0"
!endif

!define APPNAME "GoBridge"
!define EXENAME "gobridge.exe"
!define FIREWALLRULE "GoBridge"
!define ROOT "${__FILEDIR__}\..\.."

Name "GoBridge ${VERSION}"
Icon "${__FILEDIR__}\gobridge.ico"
UninstallIcon "${__FILEDIR__}\gobridge.ico"
OutFile "${ROOT}\dist\GoBridge-${VERSION}-win-amd64-setup.exe"
InstallDir "$PROGRAMFILES\GoBridge"
InstallDirRegKey HKLM "Software\GoBridge" "InstallDir"
BrandingText "GoBridge"
ShowInstDetails show
ShowUninstDetails show

Page directory
Page instfiles

UninstPage uninstConfirm
UninstPage instfiles

Section "Install"
  SetOutPath "$INSTDIR"
  File "${ROOT}\build\gobridge.exe"
  File "${__FILEDIR__}\README.txt"
  WriteUninstaller "$INSTDIR\uninstall.exe"

  CreateShortCut "$SMPROGRAMS\GoBridge.lnk" "$INSTDIR\${EXENAME}" "" "$INSTDIR\${EXENAME}" 0
  WriteRegStr HKLM "Software\GoBridge" "InstallDir" "$INSTDIR"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge" "DisplayName" "GoBridge ${VERSION}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge" "DisplayIcon" "$INSTDIR\${EXENAME},0"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge" "Publisher" "GoBridge"
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge" "NoModify" 1
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge" "NoRepair" 1

  nsExec::ExecToLog 'powershell -NoProfile -NonInteractive -Command "New-NetFirewallRule -DisplayName ${FIREWALLRULE} -Direction Inbound -LocalPort 8787 -Protocol TCP -Action Allow -Profile Any -ErrorAction SilentlyContinue"'
SectionEnd

Section "Uninstall"
  nsExec::ExecToLog 'powershell -NoProfile -NonInteractive -Command "Remove-NetFirewallRule -DisplayName ${FIREWALLRULE} -ErrorAction SilentlyContinue"'
  Delete "$SMPROGRAMS\GoBridge.lnk"
  Delete "$DESKTOP\GoBridge.lnk"
  Delete "$INSTDIR\${EXENAME}"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoBridge"
  DeleteRegKey HKLM "Software\GoBridge"
  MessageBox MB_OK "GoBridge removed. Files and settings in %LOCALAPPDATA%\GoBridge were kept."
SectionEnd
