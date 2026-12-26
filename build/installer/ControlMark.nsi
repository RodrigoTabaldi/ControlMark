Unicode true
!include "MUI2.nsh"
Name "ControlMark"
Icon "..\windows\icon.ico"
UninstallIcon "..\windows\icon.ico"
OutFile "ControlMark-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\ControlMark"
InstallDirRegKey HKCU "Software\ControlMark" "InstallDir"
RequestExecutionLevel user
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "PortugueseBR"
Section "ControlMark" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"
  File "..\bin\ControlMark.exe"
  File "..\..\third_party\d3d11-LICENSE.txt"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  WriteRegStr HKCU "Software\ControlMark" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ControlMark" "DisplayName" "ControlMark"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ControlMark" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ControlMark" "DisplayVersion" "0.1.0"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ControlMark" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ControlMark" "NoRepair" 1
  CreateDirectory "$SMPROGRAMS\ControlMark"
  CreateShortcut "$SMPROGRAMS\ControlMark\ControlMark.lnk" "$INSTDIR\ControlMark.exe"
SectionEnd
Section /o "Atalho na area de trabalho" SecDesktop
  CreateShortcut "$DESKTOP\ControlMark.lnk" "$INSTDIR\ControlMark.exe"
SectionEnd
Section "Uninstall"
  Delete "$SMPROGRAMS\ControlMark\ControlMark.lnk"
  RMDir "$SMPROGRAMS\ControlMark"
  Delete "$DESKTOP\ControlMark.lnk"
  Delete "$INSTDIR\ControlMark.exe"
  Delete "$INSTDIR\d3d11-LICENSE.txt"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\ControlMark"
  DeleteRegKey HKCU "Software\ControlMark"
SectionEnd
