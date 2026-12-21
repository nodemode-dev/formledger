@echo off
cd /d "%~dp0"
if /i "%~1 %~2"=="run mcp" goto runmcp
if /i "%~1"=="mcp" goto mcp
if /i "%~1"=="--mcp" goto mcp
if /i not "%~1"=="cli" goto boot
shift
if exist bin\formledger.exe (bin\formledger.exe cli %1 %2 %3 %4 %5 %6 %7 %8 %9) else (go run .\cmd\formledger cli %1 %2 %3 %4 %5 %6 %7 %8 %9)
exit /b %errorlevel%
:runmcp
shift
:mcp
shift
if exist bin\formledger.exe (bin\formledger.exe run mcp %1 %2 %3) else (go run .\cmd\formledger run mcp %1 %2 %3)
exit /b %errorlevel%
:boot
start "formledger backend" cmd /k "go run .\cmd\formledger"
start "formledger frontend" cmd /k "cd /d web && npm run dev"
echo FormLedger dev: open http://127.0.0.1:5340 (API on http://127.0.0.1:8340)
