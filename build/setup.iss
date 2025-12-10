[Setup]
AppName=ErestoEdge
AppVersion=1.0
; --- Added Publisher Field ---
AppPublisher="Restrosoft Solutions Pvt. Ltd."
AppPublisherURL="https://eresto.in"
AppSupportURL="https://eresto.in/about_us#contact"
DefaultDirName={pf}\ErestoEdge
DefaultGroupName=Eresto Edge
OutputDir=.
OutputBaseFilename=ErestoEdgeAppSetup
DisableDirPage=no
PrivilegesRequired=admin

[Files]
; Include the application executable, dependencies, and sqlite3.dll dynamically from the source directory
Source: "{#SourcePath}\bin\erestoEdge.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SourcePath}\sqlite3.dll"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SourcePath}\PDFtoPrinter.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
; Create a start menu icon for the application
Name: "{group}\Eresto Edge"; Filename: "{app}\erestoEdge.exe"

[Run]
; Grant full control permissions to the application directory
Filename: "{sys}\icacls.exe"; Parameters: """{app}"" /grant Users:(OI)(CI)F /T"; Flags: runhidden
; Run the application after installation if the user chooses to
Filename: "{app}\erestoEdge.exe"; Description: "Launch My Eresto Edge Application"; Flags: nowait postinstall skipifsilent

[INI]
Filename: "{app}\pos.ini"; Section: "Settings"; Key:  "Base_Dir"; String: "{app}"
Filename: "{app}\pos.ini"; Section: "Settings"; Key:  "Port"; String: "50510"

[UninstallRun]
Filename: "{sys}\netsh.exe"; Parameters: "advfirewall firewall delete rule name=""Eresto Edge Application"""; Flags: runhidden
