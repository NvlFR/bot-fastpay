@echo off
:loop
echo [INFO] Starting Bot FastPay V4.0 
bot_fastpay.exe
echo.
echo [WARN] Bot Crashed or Stopped! Restarting in 3 seconds...
timeout /t 3
goto loop
