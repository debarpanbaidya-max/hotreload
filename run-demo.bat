@echo off
REM run-demo.bat — builds and runs the hotreload demo on Windows
REM Run this from the hotreload project root.

echo [hotreload] Building hotreload CLI...
go build -o hotreload.exe ./cmd/hotreload
if errorlevel 1 (
    echo [hotreload] ERROR: failed to build hotreload
    exit /b 1
)

echo [hotreload] Building test server...
if not exist testserver\bin mkdir testserver\bin
go build -o testserver\bin\server.exe ./testserver/cmd/server
if errorlevel 1 (
    echo [hotreload] ERROR: failed to build test server
    exit /b 1
)

echo [hotreload] Starting hot reload demo...
echo [hotreload] Edit files in testserver\ and the server will auto-rebuild.
echo [hotreload] Press Ctrl+C to stop.
echo.

hotreload.exe ^
    --root ./testserver ^
    --build "go build -o ./testserver/bin/server.exe ./testserver/cmd/server" ^
    --exec "./testserver/bin/server.exe"
