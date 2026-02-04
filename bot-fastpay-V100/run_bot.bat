@echo off
TITLE WAR TICKET H-45 (FASTPAY)
COLOR 0A
mode con: cols=120 lines=40

echo ========================================================
echo        STARTING FASTPAY BOT (WINDOWS EDITION)
echo ========================================================
echo.

if not exist bot_fastpay.exe (
    echo [ERROR] File bot_fastpay.exe tidak ditemukan!
    echo Pastikan file .exe ada di folder yang sama.
    pause
    exit
)

:run
bot_fastpay.exe
echo.
echo [INFO] Bot closed. Press any key to restart or close window...
pause
cls
goto run
