@echo off
title Stop RabbitMQ Queue App

echo Stopping Go backend...
taskkill /f /im go.exe >nul 2>&1

echo Stopping Node/Vite frontend...
taskkill /f /im node.exe >nul 2>&1

echo All servers stopped.
pause
