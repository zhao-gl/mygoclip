@echo off
rem Builds mygoclip.exe: no console window (windowsgui), stripped symbols.
rem
rem The exe's own icon — what Task Manager and Explorer show — lives in
rem rsrc_windows_amd64.syso. It is checked in; rebuild it after changing
rem assets\icon.ico with rsrc (go install github.com/akavel/rsrc@latest).
where rsrc >nul 2>&1 && rsrc -arch amd64 -ico assets\icon.ico -o rsrc_windows_amd64.syso
go build -trimpath -ldflags "-s -w -H windowsgui" -o mygoclip.exe .
if errorlevel 1 exit /b 1
echo built mygoclip.exe
