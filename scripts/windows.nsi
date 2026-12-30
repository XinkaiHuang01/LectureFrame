Unicode true
RequestExecutionLevel user
!include "MUI2.nsh"
!include "x64.nsh"
!include "WinVer.nsh"
Name "LectureFrame"
OutFile "../release/LectureFrame-2.0.1-Windows-x64-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\LectureFrame"
SetCompressor /SOLID zlib
VIProductVersion "2.0.1.0"
VIAddVersionKey "ProductName" "LectureFrame"
VIAddVersionKey "FileDescription" "LectureFrame 安装程序"
VIAddVersionKey "ProductVersion" "2.0.1"
VIAddVersionKey "FileVersion" "2.0.1"
VIAddVersionKey "LegalCopyright" "© 2026 XinkaiHuang01"
!define REGKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\LectureFrame"
!define MUI_ICON "../build/app.ico"
!define MUI_UNICON "../build/app.ico"
!define MUI_WELCOMEPAGE_TITLE "安装 LectureFrame 2.0.1"
!define MUI_WELCOMEPAGE_TEXT "请先退出正在运行的 LectureFrame。$\r$\n$\r$\n安装后，拖入课程录像即可选取画面，整理课件并导出 PDF。$\r$\n$\r$\n录像分析和页码识别都在本机完成。"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_RUN "$INSTDIR\LectureFrame.exe"
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"

Function .onInit
 ${IfNot} ${RunningX64}
 ${OrIfNot} ${AtLeastWin10}
  MessageBox MB_OK "请使用 64 位 Windows 10 或更高版本。"
  Abort
 ${EndIf}
FunctionEnd

Section
 SetOutPath "$INSTDIR"
 File "../build/windows/LectureFrame.exe"
 SetOutPath "$INSTDIR\bin"
 File "../build/windows/bin/*.exe"
 File "../build/windows/bin/*.dll"
 SetOutPath "$INSTDIR\bin\tessdata"
 File "../build/windows/bin/tessdata/eng.traineddata"
 SetOutPath "$INSTDIR\Licenses"
 File "../build/windows/Licenses/LectureWave-MIT.txt"
 File "../build/windows/Licenses/THIRD_PARTY_NOTICES.txt"
 SetOutPath "$INSTDIR"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$SMPROGRAMS\LectureFrame.lnk" "$INSTDIR\LectureFrame.exe"
 CreateShortcut "$DESKTOP\LectureFrame.lnk" "$INSTDIR\LectureFrame.exe"
 WriteRegStr HKCU "${REGKEY}" "DisplayName" "LectureFrame"
 WriteRegStr HKCU "${REGKEY}" "DisplayVersion" "2.0.1"
 WriteRegStr HKCU "${REGKEY}" "DisplayIcon" "$INSTDIR\LectureFrame.exe"
 WriteRegStr HKCU "${REGKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
 WriteRegDWORD HKCU "${REGKEY}" "NoModify" 1
 WriteRegDWORD HKCU "${REGKEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
 Delete "$SMPROGRAMS\LectureFrame.lnk"
 Delete "$DESKTOP\LectureFrame.lnk"
 !include "../build/remove-files.nsh"
 RMDir "$INSTDIR\bin\tessdata"
 RMDir "$INSTDIR\bin"
 RMDir "$INSTDIR\Licenses"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "${REGKEY}"
SectionEnd
