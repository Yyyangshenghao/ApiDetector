@echo off
setlocal enabledelayedexpansion
title API Control

:menu
cls
echo.
echo =======================================
echo      API Change Detector Control
echo =======================================
echo.

REM 检查服务状态
set service_status=Not Running
set status_icon=[X]

REM 检查 exe 是否在运行
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if not errorlevel 1 (
    set service_status=Running
    set status_icon=[OK]
)

REM 检查端口是否被占用
netstat -ano | findstr ":9527" >nul 2>&1
if not errorlevel 1 (
    if "%service_status%"=="Not Running" (
        set service_status=Port Occupied
        set status_icon=[!]
    )
)

echo  Status: %status_icon% %service_status%
echo.
echo =======================================
echo.
echo   [1] Start Service
echo   [2] Stop Service
echo   [3] Restart Service
echo   [4] Build Program
echo   [5] Open Browser
echo   [6] Check Port
echo   [0] Exit
echo.
echo =======================================
echo.

set /p choice=Select option (0-6):

if "%choice%"=="1" goto start_service
if "%choice%"=="2" goto stop_service
if "%choice%"=="3" goto restart_service
if "%choice%"=="4" goto build
if "%choice%"=="5" goto open_browser
if "%choice%"=="6" goto check_port
if "%choice%"=="0" goto exit
goto menu

:start_service
cls
echo.
echo =======================================
echo           Start Service
echo =======================================
echo.

REM 检查是否已在运行
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if not errorlevel 1 (
    echo [!] Service is already running
    echo.
    pause
    goto menu
)

REM 检查端口占用
netstat -ano | findstr ":9527" >nul 2>&1
if not errorlevel 1 (
    echo [!] Warning: Port 9527 is occupied!
    echo.
    netstat -ano | findstr ":9527"
    echo.
    set /p kill_port=Kill the process? (Y/N, default Y):
    if "!kill_port!"=="" set kill_port=Y
    if /i "!kill_port!"=="Y" (
        for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":9527"') do (
            echo Killing process %%a...
            taskkill /f /pid %%a >nul 2>&1
        )
        echo [OK] Port cleared
        timeout /t 1 /nobreak >nul
    ) else (
        echo Cancelled
        pause
        goto menu
    )
)

REM 检查 exe 是否存在
if not exist "api-detector.exe" (
    echo [!] Executable not found
    echo.
    set /p auto_build=Build now? (Y/N, default Y):
    if "!auto_build!"=="" set auto_build=Y
    if /i "!auto_build!"=="Y" (
        goto build_then_start
    ) else (
        echo Cancelled
        pause
        goto menu
    )
)

REM 启动服务
echo Starting service...
start /min "" api-detector.exe
timeout /t 2 /nobreak >nul

REM 验证启动
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if errorlevel 1 (
    echo [X] Failed to start
    pause
    goto menu
)

echo [OK] Service started successfully!
echo URL: http://localhost:9527
echo.
set /p open_browser=Open browser? (Y/N, default Y):
if "!open_browser!"=="" set open_browser=Y
if /i "!open_browser!"=="Y" start http://localhost:9527

timeout /t 2 >nul
goto menu

:build_then_start
call :build
if errorlevel 1 goto menu
goto start_service

:stop_service
cls
echo.
echo =======================================
echo           Stop Service
echo =======================================
echo.

tasklist | findstr /i "api-detector.exe" >nul 2>&1
if errorlevel 1 (
    echo [!] Service is not running
    echo.
    pause
    goto menu
)

echo Stopping service...
taskkill /f /im api-detector.exe >nul 2>&1

REM 验证停止
timeout /t 1 /nobreak >nul
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if errorlevel 1 (
    echo [OK] Service stopped
) else (
    echo [X] Failed to stop
)

echo.
timeout /t 2 >nul
goto menu

:restart_service
cls
echo.
echo =======================================
echo           Restart Service
echo =======================================
echo.

echo Restarting service...
echo.

REM 停止服务
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if not errorlevel 1 (
    echo 1/2 Stopping old service...
    taskkill /f /im api-detector.exe >nul 2>&1
    timeout /t 2 /nobreak >nul
)

REM 启动服务
echo 2/2 Starting new service...
start /min "" api-detector.exe
timeout /t 2 /nobreak >nul

REM 验证
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if errorlevel 1 (
    echo [X] Restart failed
) else (
    echo [OK] Restart successful!
    echo URL: http://localhost:9527
)

echo.
timeout /t 2 >nul
goto menu

:build
cls
echo.
echo =======================================
echo           Build Program
echo =======================================
echo.

REM 检查服务是否在运行
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if not errorlevel 1 (
    echo [!] Service is running
    set /p stop_to_build=Need to stop service first, continue? (Y/N, default Y):
    if "!stop_to_build!"=="" set stop_to_build=Y
    if /i "!stop_to_build!"=="Y" (
        echo Stopping service...
        taskkill /f /im api-detector.exe >nul 2>&1
        timeout /t 1 /nobreak >nul
    ) else (
        echo Cancelled
        pause
        goto menu
    )
)

REM 备份旧版本
if exist "api-detector.exe" (
    echo Backing up old version...
    if exist "api-detector.exe.bak" del /f /q api-detector.exe.bak
    ren api-detector.exe api-detector.exe.bak
)

REM 检查 web.go 是否存在
if not exist "web.go" (
    echo [X] Error: web.go not found
    echo.
    REM 恢复备份
    if exist "api-detector.exe.bak" (
        echo Restoring old version...
        ren api-detector.exe.bak api-detector.exe
    )
    pause
    goto menu
)

echo Building web.go...
echo.
go build -o api-detector.exe web.go

if errorlevel 1 (
    echo.
    echo [X] Build failed!
    echo.
    echo Possible reasons:
    echo  - Go not installed correctly
    echo  - Syntax errors in web.go
    echo  - Missing dependencies (run: go mod tidy)
    echo.
    REM 恢复备份
    if exist "api-detector.exe.bak" (
        echo Restoring old version...
        ren api-detector.exe.bak api-detector.exe
    )
    pause
    exit /b 1
) else (
    echo.
    echo [OK] Build successful!
    REM 删除备份
    if exist "api-detector.exe.bak" del /f /q api-detector.exe.bak
    echo You can start the service now
)

echo.
pause
goto menu

:open_browser
echo.
echo Opening browser...
start http://localhost:9527
timeout /t 1 /nobreak >nul
goto menu

:check_port
cls
echo.
echo =======================================
echo         Check Port Status
echo =======================================
echo.

netstat -ano | findstr ":9527"
if errorlevel 1 (
    echo [OK] Port 9527 is available
) else (
    echo.
    echo [!] Port 9527 is occupied
    echo.
    set /p kill_process=Kill the process? (Y/N, default Y):
    if "!kill_process!"=="" set kill_process=Y
    if /i "!kill_process!"=="Y" (
        for /f "tokens=5" %%a in ('netstat -ano ^| findstr ":9527"') do (
            echo Killing process %%a...
            taskkill /f /pid %%a >nul 2>&1
        )
        echo [OK] Port cleared
    )
)

echo.
pause
goto menu

:exit
cls
echo.
echo =======================================
echo            Exit Program
echo =======================================
echo.

REM 检查服务是否在运行
tasklist | findstr /i "api-detector.exe" >nul 2>&1
if not errorlevel 1 (
    echo [!] Service is running
    set /p stop_on_exit=Stop service on exit? (Y/N, default Y):
    if "!stop_on_exit!"=="" set stop_on_exit=Y
    if /i "!stop_on_exit!"=="Y" (
        echo Stopping service...
        taskkill /f /im api-detector.exe >nul 2>&1
        echo [OK] Service stopped
    )
)

echo.
echo Thanks for using!
timeout /t 1 >nul
exit