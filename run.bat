@echo off
title RabbitMQ Queue App

echo Starting Backend...
start "" cmd /k "cd Backend && go run ."

echo Starting Frontend...
start "" cmd /k "cd Frontend && npm run dev"

echo Waiting for frontend to boot...
timeout /t 6 >nul

echo Opening browser...
start "" http://localhost:5173

echo.
echo All systems launched!
echo When you're done using the app, come back to this window and press any key to stop servers...
pause >nul

echo Stopping backend and frontend...
taskkill /f /im go.exe >nul 2>&1
taskkill /f /im node.exe >nul 2>&1

echo Done. Servers stopped.
timeout /t 2 >nul
