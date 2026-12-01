; Soppty Windows installer. The page order and finish-page actions follow
; the NSIS/MUI2 setup Viva generates for Motty; the identity and D: default are
; Soppty's.
Unicode true
SetCompressor /SOLID lzma
ManifestDPIAware true
ManifestSupportedOS Win7 Win8 Win8.1 Win10

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "WinVer.nsh"
!include "x64.nsh"

!define APP_NAME "Soppty"
!define APP_EXE "soppty.exe"
!define APP_PUBLISHER "Soppty contributors"

!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Soppty"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "${OUTPUT}"
BrandingText "${APP_NAME} ${APP_VERSION}"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\${APP_NAME}"

!define MUI_ABORTWARNING
!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Run Soppty"
!define MUI_FINISHPAGE_SHOWREADME
!define MUI_FINISHPAGE_SHOWREADME_TEXT "Create a desktop shortcut"
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION CreateDesktopShortcut

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"

LangString CLOSE_APP ${LANG_ENGLISH} "Close Soppty and try again."
LangString CLOSE_APP ${LANG_SIMPCHINESE} "请先关闭 Soppty，然后重试。"
LangString NEEDS_WINDOWS ${LANG_ENGLISH} "Soppty needs Windows 10 or later."
LangString NEEDS_WINDOWS ${LANG_SIMPCHINESE} "Soppty 需要 Windows 10 或更高版本。"
LangString NEEDS_ARCH ${LANG_ENGLISH} "Soppty needs 64-bit Windows."
LangString NEEDS_ARCH ${LANG_SIMPCHINESE} "Soppty 需要 64 位 Windows。"

VIProductVersion "${APP_VERSION}.0"
VIFileVersion "${APP_VERSION}.0"

; Motty's approach for a running copy: Windows lets the image be renamed, so
; move it aside instead of failing the upgrade; ask only when that fails too.
!macro EnsureClosed un
Function ${un}EnsureClosed
  retry:
  ${IfNot} ${FileExists} "$INSTDIR\${APP_EXE}"
    Return
  ${EndIf}
  ClearErrors
  Delete "$INSTDIR\${APP_EXE}"
  ${IfNot} ${Errors}
    Return
  ${EndIf}
  Push $1
  System::Call 'kernel32::GetTickCount()i .r1'
  ClearErrors
  Rename "$INSTDIR\${APP_EXE}" "$INSTDIR\${APP_EXE}.$1.old"
  ${IfNot} ${Errors}
    Pop $1
    Return
  ${EndIf}
  Pop $1
  MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "$(CLOSE_APP)" /SD IDCANCEL IDRETRY retry
  Abort
FunctionEnd
!macroend
!insertmacro EnsureClosed ""
!insertmacro EnsureClosed "un."

Function CreateDesktopShortcut
  CreateShortcut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  ${IfNot} ${Errors}
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "DesktopShortcut" 1
  ${EndIf}
FunctionEnd

Function .onInit
  ${IfNot} ${AtLeastWin10}
    MessageBox MB_OK|MB_ICONSTOP "$(NEEDS_WINDOWS)" /SD IDOK
    Abort
  ${EndIf}
  ${IfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONSTOP "$(NEEDS_ARCH)" /SD IDOK
    Abort
  ${EndIf}
  SetRegView 64
  SetShellVarContext current

  ReadRegStr $0 HKCU "${UNINSTALL_KEY}" "InstallLocation"
  ${If} $INSTDIR == "$LOCALAPPDATA\Programs\${APP_NAME}"
    ${If} $0 != ""
      StrCpy $INSTDIR $0
    ${Else}
      ${If} ${FileExists} "D:\*.*"
        StrCpy $INSTDIR "D:\soppty"
      ${EndIf}
    ${EndIf}
  ${EndIf}
FunctionEnd

Function un.onInit
  SetRegView 64
  SetShellVarContext current
FunctionEnd

Section "${APP_NAME}" SecMain
  SectionIn RO
  Call EnsureClosed
  Delete "$INSTDIR\${APP_EXE}.*.old"
  SetOutPath "$INSTDIR"
  SetDateSave off
  File /r "${STAGE}\*.*"
  WriteUninstaller "$INSTDIR\uninstall.exe"

  CreateShortcut "$SMPROGRAMS\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "Publisher" "${APP_PUBLISHER}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Call un.EnsureClosed
  Delete "$SMPROGRAMS\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"
  Delete "$DESKTOP\${APP_NAME}.lnk"
  RMDir /r "$INSTDIR"
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd
