@echo off
pyinstaller.exe .\rift_fitness_tracker.spec

:: ==========================================
:: CONFIGURATION
:: ==========================================
:: Set the directory whose CONTENTS you want to zip (No trailing backslash)
set "SOURCE_DIR=C:\Users\G\Documents\Projects\Rift-Fitness-Tracker\dist"

:: Set the path where you want the resulting .zip file saved
set "OUTPUT_ZIP=C:\Users\G\Documents\Projects\Rift-Fitness-Tracker\Rift Fitness Tracker v.zip"
:: ==========================================

echo Zipping the contents of: %SOURCE_DIR%
echo Saving archive to:       %OUTPUT_ZIP%

:: 1. Change directory to the source folder so we only zip its contents
cd /d "%SOURCE_DIR%"
rm user_config.json

:: 2. Create the zip using native tar
tar -a -cf "%OUTPUT_ZIP%" *

echo Done!