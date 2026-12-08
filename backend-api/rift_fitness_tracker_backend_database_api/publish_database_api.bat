set GOOS=linux
set GOARCH=amd64
go build -o rift_fitness_tracker_backend_database_api main.go

scp rift_fitness_tracker_backend_database_api justg@homeserver:/home/justg/projects/rift_fitness_tracker/backend/api

pause