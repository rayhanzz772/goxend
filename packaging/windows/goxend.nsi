Unicode true
SetCompressor /SOLID lzma
RequestExecutionLevel admin
ManifestDPIAware true

!ifndef VERSION
  !define VERSION "0.1.0"
!endif

!define APPNAME "GoXend"
!define EXENAME "goxend.exe"
!define FIREWALLRULE "GoXend"
!define ROOT "${__FILEDIR__}\..\.."

Name "GoXend ${VERSION}"
Icon "${__FILEDIR__}\goxend.ico"
UninstallIcon "${__FILEDIR__}\goxend.ico"
OutFile "${ROOT}\dist\GoXend-${VERSION}-win-amd64-setup.exe"
InstallDir "$PROGRAMFILES\GoXend"
InstallDirRegKey HKLM "Software\GoXend" "InstallDir"
BrandingText "GoXend"
ShowInstDetails show
ShowUninstDetails show

Page directory
Page instfiles

UninstPage uninstConfirm
UninstPage instfiles

Section "Install"
  SetOutPath "$INSTDIR"
  File "${ROOT}\build\goxend.exe"
  File "${__FILEDIR__}\README.txt"
  WriteUninstaller "$INSTDIR\uninstall.exe"

  CreateShortCut "$SMPROGRAMS\GoXend.lnk" "$INSTDIR\${EXENAME}" "" "$INSTDIR\${EXENAME}" 0
  WriteRegStr HKLM "Software\GoXend" "InstallDir" "$INSTDIR"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend" "DisplayName" "GoXend ${VERSION}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend" "DisplayIcon" "$INSTDIR\${EXENAME},0"
  WriteRegStr HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend" "Publisher" "GoXend"
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend" "NoModify" 1
  WriteRegDWORD HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend" "NoRepair" 1

  nsExec::ExecToLog 'powershell -NoProfile -NonInteractive -Command "New-NetFirewallRule -DisplayName ${FIREWALLRULE} -Direction Inbound -LocalPort 8787 -Protocol TCP -Action Allow -Profile Any -ErrorAction SilentlyContinue"'
  nsExec::ExecToLog 'powershell -NoProfile -NonInteractive -Command "Get-NetFirewallRule -Direction Inbound -Action Block -ErrorAction SilentlyContinue | Where-Object { (Get-NetFirewallApplicationFilter -AssociatedNetFirewallRule $$_ -ErrorAction SilentlyContinue).Program -match ${EXENAME} } | Remove-NetFirewallRule -ErrorAction SilentlyContinue"'
SectionEnd

Section "Uninstall"
  nsExec::ExecToLog 'powershell -NoProfile -NonInteractive -Command "Remove-NetFirewallRule -DisplayName ${FIREWALLRULE} -ErrorAction SilentlyContinue"'
  Delete "$SMPROGRAMS\GoXend.lnk"
  Delete "$DESKTOP\GoXend.lnk"
  Delete "$INSTDIR\${EXENAME}"
  Delete "$INSTDIR\README.txt"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\GoXend"
  DeleteRegKey HKLM "Software\GoXend"
  MessageBox MB_OK "GoXend removed. Files and settings in %LOCALAPPDATA%\GoXend were kept."
SectionEnd
