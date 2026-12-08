@echo off

start "Rift Fitness Tracker" "main.exe"
start /min "Rift Fitness Tracker Overlay" "overlay.exe"

cd ..
if exist "RiotClientServices.exe" (
	echo League Client Found!
	"RiotClientServices.exe" --launch-product=league_of_legends --launch-patchline=live
) else (
	echo League Client not found...
)

REM uncomment and replace above if using Deceive
REM if exist "Deceive.exe" (
	REM echo Deceive Found!
	REM "Deceive.exe"
REM ) else (
	REM	echo Deceive not found...

REM pause
exit