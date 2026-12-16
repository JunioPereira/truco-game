@echo off
setlocal
cd /d "%~dp0"
if not exist "frontend\dist\truco\browser\index.html" (
 call npm run build || goto fallback
)
if not exist "backend\bin" mkdir "backend\bin"
if not exist "backend\bin\Vira.exe" (
 set "GOWORK=off"
 go -C backend build -buildvcs=false -o bin\Vira.exe . || goto fallback
)
set "VIRA_ADDR=127.0.0.1:20506"
start "VIRA" /min "%~dp0backend\bin\Vira.exe" 2>>vira-start.log
powershell.exe -NoProfile -Command "$ErrorActionPreference='Stop'; $url='http://127.0.0.1:20506/'; for($i=0;$i -lt 4;$i++){ $ws=New-Object System.Net.WebSockets.ClientWebSocket; try { $client=New-Object System.Net.WebClient; $client.Proxy=$null; $page=$client.DownloadString($url); if($page -notmatch 'app-root'){throw 'Unexpected page'}; $ws.Options.Proxy=$null; $cancel=New-Object System.Threading.CancellationTokenSource(2500); $ws.ConnectAsync([uri]'ws://127.0.0.1:20506/ws',$cancel.Token).GetAwaiter().GetResult(); if($ws.State -eq 'Open'){exit 0} } catch { $_.Exception.Message | Add-Content vira-start.log; Start-Sleep -Milliseconds 500 } finally { $ws.Dispose() } }; exit 1"
if errorlevel 1 goto fallback
start "" "http://127.0.0.1:20506/"
exit /b 0
:fallback
if exist "Jogar-Truco.html" (
 start "" "%~dp0Jogar-Truco.html"
 exit /b 0
)
if exist vira-start.log type vira-start.log
pause
exit /b 1

