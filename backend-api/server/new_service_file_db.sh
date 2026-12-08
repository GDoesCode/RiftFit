#!/bin/bash

#Configuration
WATCH_FOLDER="/home/justg/projects/rift_fit/backend/api"
FILE_TO_REMOVE="/home/justg/projects/rift_fit/backend/api/rift_fit_backend_database_api"
DB_NAME="rift_fit"
SERVICE_NAME="rift_fit_backend_database_api.service"

echo "Monitoring $WATCH_FOLDER for new files..."

# 1. Remove the specific file
rm -f "$FILE_TO_REMOVE"
echo "Removed $FILE_TO_REMOVE"

# 2. Only wipe the database when asked: ./new_service_file_db.sh --reset-db
#    A normal deploy keeps everyone's matches, punishments and rank history.
if [ "$1" = "--reset-db" ]; then
	read -r -p "This deletes ALL matches, summoners, live games, participants and punishments. Type RESET to continue: " confirm
	if [ "$confirm" = "RESET" ]; then
		psql -U justg -d "$DB_NAME" -c "DROP TABLE IF EXISTS matches CASCADE;
				DROP TABLE IF EXISTS summoners CASCADE;
				DROP TABLE IF EXISTS live_games CASCADE;
				DROP TABLE IF EXISTS participants CASCADE;
				DROP TABLE IF EXISTS punishments CASCADE;"
		echo "Database tables dropped."
	else
		echo "Reset cancelled. Tables kept."
	fi
else
	echo "Keeping existing database tables (pass --reset-db to wipe them)."
fi

# 3. inotifywait waits for a 'close_write' event (when a file is finished being written, or copied)
inotifywait -m -e close_write "$WATCH_FOLDER" | while read -r directory events filename; do
    echo "New file detected: $filename. Starting process..."

    # 4. Give run permissions
    chmod +x "$FILE_TO_REMOVE"
    echo "Permissions granted"

    # 5. Restart the systemd service
    sudo systemctl restart "$SERVICE_NAME"
    echo "Service $SERVICE_NAME restarted."

    # 6. Get the status of the service
    status=$(systemctl is-active "$SERVICE_NAME")
    echo "Service status: $status"
done
