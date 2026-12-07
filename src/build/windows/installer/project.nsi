Unicode true

####
## Please note: Template replacements don't work in this file. They are provided with default defines like
## mentioned underneath.
## If the keyword is not defined, "wails_tools.nsh" will populate them with the values from ProjectInfo.
## If they are defined here, "wails_tools.nsh" will not touch them. This allows to use this project.nsi manually
## from outside of Wails for debugging and development of the installer.
##
## For development first make a wails nsis build to populate the "wails_tools.nsh":
## > wails build --target windows/amd64 --nsis
## Then you can call makensis on this file with specifying the path to your binary:
## For a AMD64 only installer:
## > makensis -DARG_WAILS_AMD64_BINARY=..\..\bin\app.exe
## For a ARM64 only installer:
## > makensis -DARG_WAILS_ARM64_BINARY=..\..\bin\app.exe
## For a installer with both architectures:
## > makensis -DARG_WAILS_AMD64_BINARY=..\..\bin\app-amd64.exe -DARG_WAILS_ARM64_BINARY=..\..\bin\app-arm64.exe
####
## The following information is taken from the ProjectInfo file, but they can be overwritten here.
####
## !define INFO_PROJECTNAME    "MyProject" # Default "{{.Name}}"
## !define INFO_COMPANYNAME    "MyCompany" # Default "{{.Info.CompanyName}}"
## !define INFO_PRODUCTNAME    "MyProduct" # Default "{{.Info.ProductName}}"
## !define INFO_PRODUCTVERSION "1.1.0"     # Default "{{.Info.ProductVersion}}"
## !define INFO_COPYRIGHT      "Copyright" # Default "{{.Info.Copyright}}"
###
## !define PRODUCT_EXECUTABLE  "Application.exe"      # Default "${INFO_PROJECTNAME}.exe"
## !define UNINST_KEY_NAME     "UninstKeyInRegistry"  # Default "${INFO_COMPANYNAME}${INFO_PRODUCTNAME}"
####
## Start as a normal user. Elevation is requested only after the user chooses
## "All users", so the common per-user install does not trigger UAC.
####
!define REQUEST_EXECUTION_LEVEL "user"

####
## Include the wails tools
####
!include "wails_tools.nsh"
!include "LogicLib.nsh"
!include "StrFunc.nsh"
${Using:StrFunc} StrStr
${Using:StrFunc} UnStrStr
${Using:StrFunc} UnStrRep

!define SLD_MODE_KEY "Software\CORESYSTEM VN\Simple Label Designer"
!define SLD_MODE_VALUE "InstallMode"

# The version information for this two must consist of 4 parts
VIProductVersion "${INFO_PRODUCTVERSION}.0"
VIFileVersion    "${INFO_PRODUCTVERSION}.0"

VIAddVersionKey "CompanyName"     "${INFO_COMPANYNAME}"
VIAddVersionKey "FileDescription" "${INFO_PRODUCTNAME} Installer"
VIAddVersionKey "ProductVersion"  "${INFO_PRODUCTVERSION}"
VIAddVersionKey "FileVersion"     "${INFO_PRODUCTVERSION}"
VIAddVersionKey "LegalCopyright"  "${INFO_COPYRIGHT}"
VIAddVersionKey "ProductName"     "${INFO_PRODUCTNAME}"

# Enable HiDPI support. https://nsis.sourceforge.io/Reference/ManifestDPIAware
ManifestDPIAware true

!include "MUI.nsh"
!include "nsDialogs.nsh"

!define MUI_ICON "..\icon.ico"
!define MUI_UNICON "..\icon.ico"
# !define MUI_WELCOMEFINISHPAGE_BITMAP "resources\leftimage.bmp" #Include this to add a bitmap on the left side of the Welcome Page. Must be a size of 164x314
!define MUI_FINISHPAGE_NOAUTOCLOSE # Wait on the INSTFILES page so the user can take a look into the details of the installation steps
!define MUI_FINISHPAGE_TEXT_REBOOT "Setup has finished installing ${INFO_PRODUCTNAME}.$\r$\n$\r$\nA restart is recommended so the SLD tray and service start automatically. Choose whether to restart now or later."
!define MUI_FINISHPAGE_REBOOTLATER_DEFAULT
!define MUI_ABORTWARNING # This will warn the user if they exit from the installer.

Var SldInstallMode
Var SldAutoMode
Var SldSilent
Var SldModePage
Var SldModeCurrent
Var SldModeAll

# Skip the Welcome page when this process was relaunched for /AllUsers.
!define MUI_PAGE_CUSTOMFUNCTION_PRE SldSkipWelcome
!insertmacro MUI_PAGE_WELCOME # Welcome to the installer page.
# !insertmacro MUI_PAGE_LICENSE "resources\eula.txt" # Adds a EULA page to the installer
Page custom SldModePageCreate SldModePageLeave # Install for all users or only this user.
!insertmacro MUI_PAGE_DIRECTORY # In which folder install page.
!insertmacro MUI_PAGE_INSTFILES # Installing page.
!insertmacro MUI_PAGE_FINISH # Finished installation page.

!insertmacro MUI_UNPAGE_INSTFILES # Uinstalling page

!insertmacro MUI_LANGUAGE "English" # Set the Language of the installer

## The following two statements can be used to sign the installer and the uninstaller. The path to the binaries are provided in %1
#!uninstfinalize 'signtool --file "%1"'
#!finalize 'signtool --file "%1"'

!macro sldAddToPath
  ${If} $SldInstallMode == "AllUsers"
    ReadRegStr $0 HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path"
  ${Else}
    ReadRegStr $0 HKCU "Environment" "Path"
  ${EndIf}
  ${StrStr} $1 "$0" "$INSTDIR\bin"
  StrCmp $1 "" 0 sld_path_done
  StrCmp $0 "" 0 sld_path_append
  StrCpy $0 "$INSTDIR\bin"
  Goto sld_path_write
  sld_path_append:
    StrCpy $0 "$0;$INSTDIR\bin"
  sld_path_write:
  ${If} $SldInstallMode == "AllUsers"
    WriteRegExpandStr HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path" "$0"
  ${Else}
    WriteRegExpandStr HKCU "Environment" "Path" "$0"
  ${EndIf}
  System::Call 'user32::SendMessageTimeoutW(i 0xffff, i 0x001A, i 0, w "Environment", i 0x0002, i 5000, *i .r0)'
  sld_path_done:
!macroend

!macro sldRemoveFromPath
  ${If} $SldInstallMode == "AllUsers"
    ReadRegStr $0 HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path"
  ${Else}
    ReadRegStr $0 HKCU "Environment" "Path"
  ${EndIf}
  ${UnStrRep} $0 "$0" ";$INSTDIR\bin" ""
  ${UnStrRep} $0 "$0" "$INSTDIR\bin;" ""
  ${UnStrRep} $0 "$0" "$INSTDIR\bin" ""
  ${If} $SldInstallMode == "AllUsers"
    WriteRegExpandStr HKLM "SYSTEM\CurrentControlSet\Control\Session Manager\Environment" "Path" "$0"
  ${Else}
    WriteRegExpandStr HKCU "Environment" "Path" "$0"
  ${EndIf}
  System::Call 'user32::SendMessageTimeoutW(i 0xffff, i 0x001A, i 0, w "Environment", i 0x0002, i 5000, *i .r0)'
!macroend

!macro sldCleanTrayShortcuts
  SetShellVarContext all
  Delete "$SMSTARTUP\SLD Tray.lnk"
  SetShellVarContext current
  Delete "$SMSTARTUP\SLD Tray.lnk"
  ${If} $SldInstallMode == "AllUsers"
    SetShellVarContext all
  ${Else}
    SetShellVarContext current
  ${EndIf}
!macroend

!macro sldWriteUninstaller
  WriteUninstaller "$INSTDIR\uninstall.exe"

  SetRegView 64
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0

  ${If} $SldInstallMode == "AllUsers"
    DeleteRegValue HKCU "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
    WriteRegStr HKLM "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}" "AllUsers"
    WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "${INFO_COMPANYNAME}"
    WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "${INFO_PRODUCTNAME}"
    WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${INFO_PRODUCTVERSION}"
    WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" "$\"$INSTDIR\uninstall.exe$\""
    WriteRegStr HKLM "${UNINST_KEY}" "QuietUninstallString" "$\"$INSTDIR\uninstall.exe$\" /S"
    WriteRegDWORD HKLM "${UNINST_KEY}" "EstimatedSize" "$0"
  ${Else}
    DeleteRegValue HKLM "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
    WriteRegStr HKCU "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}" "CurrentUser"
    WriteRegStr HKCU "${UNINST_KEY}" "Publisher" "${INFO_COMPANYNAME}"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayName" "${INFO_PRODUCTNAME}"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayVersion" "${INFO_PRODUCTVERSION}"
    WriteRegStr HKCU "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    WriteRegStr HKCU "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINST_KEY}" "UninstallString" "$\"$INSTDIR\uninstall.exe$\""
    WriteRegStr HKCU "${UNINST_KEY}" "QuietUninstallString" "$\"$INSTDIR\uninstall.exe$\" /S"
    WriteRegDWORD HKCU "${UNINST_KEY}" "EstimatedSize" "$0"
  ${EndIf}
!macroend

!macro sldDeleteUninstaller
  Delete "$INSTDIR\uninstall.exe"

  SetRegView 64
  ${If} $SldInstallMode == "AllUsers"
    DeleteRegKey HKLM "${UNINST_KEY}"
    DeleteRegValue HKLM "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
  ${Else}
    DeleteRegKey HKCU "${UNINST_KEY}"
    DeleteRegValue HKCU "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
  ${EndIf}
!macroend

Name "${INFO_PRODUCTNAME}"
OutFile "..\..\bin\${INFO_PROJECTNAME}-${ARCH}-installer.exe" # Name of the installer's file.
InstallDir "$PROGRAMFILES64\${INFO_PRODUCTNAME}"
ShowInstDetails show # This will always show the installation details.

Function SldSkipWelcome
  ${If} $SldAutoMode == "1"
    Abort
  ${EndIf}
FunctionEnd

Function SldApplyInstallMode
  ${If} $SldInstallMode == "AllUsers"
    SetShellVarContext all
    StrCpy $INSTDIR "$PROGRAMFILES64\${INFO_PRODUCTNAME}"
  ${Else}
    SetShellVarContext current
    StrCpy $INSTDIR "$LOCALAPPDATA\Programs\${INFO_PRODUCTNAME}"
  ${EndIf}
FunctionEnd

Function SldElevate
  ${If} $SldSilent == "1"
    ExecShell "runas" "$EXEPATH" "/S /AllUsers" SW_SHOWNORMAL
  ${Else}
    ExecShell "runas" "$EXEPATH" "/AllUsers" SW_SHOWNORMAL
  ${EndIf}
  IfErrors 0 sld_elevate_ok
  SetErrorLevel 1223
  ${If} $SldSilent != "1"
    MessageBox MB_OK|MB_ICONSTOP "Administrator approval is required for an all-users installation."
  ${EndIf}
  sld_elevate_ok:
  Quit
FunctionEnd

Function SldModePageCreate
  ${If} $SldAutoMode == "1"
    Abort
  ${EndIf}

  !insertmacro MUI_HEADER_TEXT "Installation scope" "Choose who can use this installation."
  nsDialogs::Create 1018
  Pop $SldModePage
  ${If} $SldModePage == error
    Abort
  ${EndIf}

  ${NSD_CreateLabel} 0 0 100% 24u "Choose the installation scope. You can change it later by uninstalling and running setup again."
  Pop $0

  ${NSD_CreateRadioButton} 8u 30u 100% 12u "Only me"
  Pop $SldModeCurrent
  ${NSD_CreateLabel} 22u 43u 100% 20u "Install under %LOCALAPPDATA%\Programs\Simple Label Designer. No administrator approval is required."
  Pop $0

  ${NSD_CreateRadioButton} 8u 68u 100% 12u "All users"
  Pop $SldModeAll
  ${NSD_CreateLabel} 22u 81u 100% 28u "Install under %ProgramFiles%\Simple Label Designer, with the SLD service and shared templates. Windows will ask for administrator approval."
  Pop $0

  ${If} $SldInstallMode == "AllUsers"
    ${NSD_SetState} $SldModeAll ${BST_CHECKED}
  ${Else}
    ${NSD_SetState} $SldModeCurrent ${BST_CHECKED}
  ${EndIf}

  nsDialogs::Show
FunctionEnd

Function SldModePageLeave
  ${NSD_GetState} $SldModeAll $0
  ${If} $0 == ${BST_CHECKED}
    StrCpy $SldInstallMode "AllUsers"
    System::Call 'shell32::IsUserAnAdmin() i .r0'
    ${If} $0 != 1
      Call SldElevate
    ${EndIf}
  ${Else}
    StrCpy $SldInstallMode "CurrentUser"
  ${EndIf}

  ${If} $SldInstallMode == "CurrentUser"
    ReadRegStr $0 HKLM "${UNINST_KEY}" "DisplayName"
    ${If} $0 != ""
      MessageBox MB_OK|MB_ICONSTOP "A machine-wide installation already exists. Choose All users, or uninstall the existing version first."
      Abort
    ${EndIf}
  ${EndIf}

  Call SldApplyInstallMode
FunctionEnd

Function .onInit
  SetRegView 64
  !insertmacro wails.checkArchitecture

  StrCpy $SldAutoMode "0"
  StrCpy $SldSilent "0"
  StrCpy $SldInstallMode ""

  ${GetParameters} $R0
  ${StrStr} $R1 $R0 "/S"
  ${If} $R1 != ""
    StrCpy $SldSilent "1"
  ${EndIf}

  ${StrStr} $R1 $R0 "/AllUsers"
  ${If} $R1 != ""
    StrCpy $SldInstallMode "AllUsers"
    StrCpy $SldAutoMode "1"
  ${Else}
    ${StrStr} $R1 $R0 "/CurrentUser"
    ${If} $R1 != ""
      StrCpy $SldInstallMode "CurrentUser"
      StrCpy $SldAutoMode "1"
    ${EndIf}
  ${EndIf}

  ${If} $SldInstallMode == ""
    ReadRegStr $0 HKLM "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
    ${If} $0 == "AllUsers"
      StrCpy $SldInstallMode "AllUsers"
    ${Else}
      ReadRegStr $0 HKCU "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
      ${If} $0 == "CurrentUser"
        StrCpy $SldInstallMode "CurrentUser"
      ${ElseIf} $SldSilent == "1"
        System::Call 'shell32::IsUserAnAdmin() i .r0'
        ${If} $0 == 1
          StrCpy $SldInstallMode "AllUsers"
        ${Else}
          StrCpy $SldInstallMode "CurrentUser"
        ${EndIf}
      ${Else}
        StrCpy $SldInstallMode "CurrentUser"
      ${EndIf}
    ${EndIf}
  ${EndIf}

  # A per-user install must not run over a machine-wide one: stopping/removing
  # the service and writing Program Files needs elevation.
  ${If} $SldInstallMode == "CurrentUser"
    ReadRegStr $0 HKLM "${UNINST_KEY}" "DisplayName"
    ${If} $0 != ""
      ${If} $SldSilent == "1"
        SetErrorLevel 1603
      ${Else}
        MessageBox MB_OK|MB_ICONSTOP "A machine-wide installation already exists. Choose All users, or uninstall the existing version first."
      ${EndIf}
      Quit
    ${EndIf}
  ${EndIf}

  # Relaunch elevated only when All users was chosen from the command line or
  # a silent install needs machine scope.
  ${If} $SldInstallMode == "AllUsers"
    ${If} $SldAutoMode == "1"
    ${OrIf} $SldSilent == "1"
      System::Call 'shell32::IsUserAnAdmin() i .r0'
      ${If} $0 != 1
        Call SldElevate
      ${EndIf}
    ${EndIf}
  ${EndIf}

  Call SldApplyInstallMode
FunctionEnd

Function un.onInit
  SetRegView 64
  StrCpy $SldInstallMode ""

  ReadRegStr $0 HKLM "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
  ${If} $0 == "AllUsers"
    StrCpy $SldInstallMode "AllUsers"
  ${Else}
    ReadRegStr $0 HKCU "${SLD_MODE_KEY}" "${SLD_MODE_VALUE}"
    ${If} $0 == "CurrentUser"
      StrCpy $SldInstallMode "CurrentUser"
    ${Else}
      ReadRegStr $0 HKLM "${UNINST_KEY}" "DisplayName"
      ${If} $0 != ""
        StrCpy $SldInstallMode "AllUsers"
      ${Else}
        StrCpy $SldInstallMode "CurrentUser"
      ${EndIf}
    ${EndIf}
  ${EndIf}

  ${If} $SldInstallMode == "AllUsers"
    System::Call 'shell32::IsUserAnAdmin() i .r0'
    ${If} $0 != 1
      ${GetParameters} $1
      ${UnStrStr} $2 $1 "/S"
      ${If} $2 != ""
        ExecShell "runas" "$INSTDIR\uninstall.exe" "/S" SW_SHOWNORMAL
      ${Else}
        ExecShell "runas" "$INSTDIR\uninstall.exe" SW_SHOWNORMAL
      ${EndIf}
      IfErrors 0 sld_un_elevate_ok
      SetErrorLevel 1223
      sld_un_elevate_ok:
      Quit
    ${EndIf}
    SetShellVarContext all
  ${Else}
    SetShellVarContext current
  ${EndIf}
FunctionEnd

Section
    !insertmacro wails.webview2runtime

    SetOutPath $INSTDIR

    # Stop a service left by a previous per-machine install before replacing
    # its sld.exe. Current-user setup never touches the service.
    ${If} $SldInstallMode == "AllUsers"
      nsExec::ExecToLog '"$SYSDIR\sc.exe" query SLDService'
      Pop $0
      ${If} $0 == 0
        nsExec::ExecToLog '"$SYSDIR\sc.exe" stop SLDService'
        Sleep 25000
      ${EndIf}
    ${EndIf}

    !insertmacro wails.files

    !ifdef ARG_WAILS_CLI_BINARY
      SetOutPath "$INSTDIR\bin"
      File "/oname=sld-cli.exe" "${ARG_WAILS_CLI_BINARY}"
      SetOutPath "$INSTDIR"
      !insertmacro sldAddToPath
    !endif

    !ifdef ARG_WAILS_SERVICE_BINARY
      SetOutPath "$INSTDIR"
      File "/oname=sld-service.exe" "${ARG_WAILS_SERVICE_BINARY}"
    !endif

    # A previous install may have created the tray shortcut in the other shell
    # context. Remove both then create the one matching this installation.
    !insertmacro sldCleanTrayShortcuts

    !ifdef ARG_WAILS_TRAY_BINARY
      SetOutPath "$INSTDIR"
      File "/oname=sld-tray.exe" "${ARG_WAILS_TRAY_BINARY}"
      CreateShortCut "$SMSTARTUP\SLD Tray.lnk" "$INSTDIR\sld-tray.exe"
    !endif

    !ifdef ARG_WAILS_SERVICE_BINARY
      ${If} $SldInstallMode == "AllUsers"
        # Shared settings/template folder used by both the GUI and the service.
        # Grant the built-in Users group modify rights so a normal user can add
        # templates and change the folder without elevation.
        CreateDirectory "$APPDATA\SLD\shared\templates"
        nsExec::ExecToLog 'icacls "$APPDATA\SLD\shared" /grant *S-1-5-32-545:(OI)(CI)M'
        nsExec::ExecToLog '"$SYSDIR\sc.exe" create SLDService binPath= "\"$INSTDIR\sld-service.exe\"" start= auto DisplayName= "SLD Service"'
        nsExec::ExecToLog '"$SYSDIR\sc.exe" start SLDService'
      ${EndIf}
    !endif

    CreateShortcut "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"
    CreateShortCut "$DESKTOP\${INFO_PRODUCTNAME}.lnk" "$INSTDIR\${PRODUCT_EXECUTABLE}"

    !insertmacro wails.associateFiles
    !insertmacro wails.associateCustomProtocols

    !insertmacro sldWriteUninstaller

    # The tray and service start with Windows. Recommend a restart on the
    # finish page so the new startup entries take effect immediately.
    SetRebootFlag true
SectionEnd

Section "uninstall"
    # User data stays in %APPDATA%\SLD. Do not delete it during uninstall.

    !ifdef ARG_WAILS_CLI_BINARY
      !insertmacro sldRemoveFromPath
    !endif

    !ifdef ARG_WAILS_SERVICE_BINARY
      ${If} $SldInstallMode == "AllUsers"
        nsExec::ExecToLog '"$SYSDIR\sc.exe" query SLDService'
        Pop $0
        ${If} $0 == 0
          nsExec::ExecToLog '"$SYSDIR\sc.exe" stop SLDService'
          Sleep 25000
          nsExec::ExecToLog '"$SYSDIR\sc.exe" delete SLDService'
          Sleep 1000
        ${EndIf}
      ${EndIf}
    !endif

    !insertmacro sldCleanTrayShortcuts

    RMDir /r $INSTDIR

    Delete "$SMPROGRAMS\${INFO_PRODUCTNAME}.lnk"
    Delete "$DESKTOP\${INFO_PRODUCTNAME}.lnk"

    !insertmacro wails.unassociateFiles
    !insertmacro wails.unassociateCustomProtocols

    !insertmacro sldDeleteUninstaller
SectionEnd
