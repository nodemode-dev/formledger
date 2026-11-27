@echo off
cd /d "%~dp0"
go mod download || exit /b 1
pushd web
if exist package-lock.json (call npm ci --no-audit --no-fund) else (call npm install --no-audit --no-fund)
set "STATUS=%ERRORLEVEL%"
popd
exit /b %STATUS%
