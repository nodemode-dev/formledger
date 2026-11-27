@echo off
cd /d "%~dp0"
start "formledger backend" cmd /k "go run .\cmd\formledger"
start "formledger frontend" cmd /k "cd /d web && npm run dev"
echo FormLedger dev: open http://127.0.0.1:5340 (API on http://127.0.0.1:8340)
