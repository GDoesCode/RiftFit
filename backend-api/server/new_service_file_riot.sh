#!/bin/bash

#Configuration
WATCH_FOLDER="/home/justg/projects/rift_fit/backend/api"
FILE_TO_REMOVE="/home/justg/projects/rift_fit/backend/api/rift_fit_backend_riot_api"
DB_NAME="rift_fit"
SERVICE_NAME="rift_fit_backend_riot_api.service"

echo "Monitoring $WATCH_FOLDER for new files..."

# 1. Remove the specific file
rm -f "$FILE_TO_REMOVE"
echo "Removed $FILE_TO_REMOVE"

# 2. inotifywait waits for a 'close_write' event (when a file is finished being written, or copied)
inotifywait -m -e close_write "$WATCH_FOLDER" | while read -r directory events filename; do
    echo "New file detected: $filename. Starting process..."

    # 3. Give run permissions
    chmod +x "$FILE_TO_REMOVE"
    echo "Permissions granted"

    # 4. Restart the systemd service
    sudo systemctl restart "$SERVICE_NAME"
    echo "Service $SERVICE_NAME restarted."

    # 5. Get the status of the service
    status=$(systemctl is-active "$SERVICE_NAME")
    echo "Service status: $status"
done

^C
