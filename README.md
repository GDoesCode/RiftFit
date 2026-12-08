# RiftFit
Turn your League of Legends games into a workout. RiftFit tracks your stats live and after every match, then tells you how many push-ups, sit-ups, planks and runs you owe.

# Join Discord: https://discord.gg/YH7PfEc5Ku

## Download

1. Go to the [latest release](https://github.com/GDoesCode/Rift-Fitness-Tracker/releases/latest).
2. Download `RiftFit.exe` (or `RiftFit-Windows.zip` and extract it).
3. Put it in its own folder and run it. Your settings (`user_config.json`) are saved next to wherever you run it from.

RiftFit is Windows only. On launch it checks GitHub for a newer release and offers to update itself in place.

## First run

Enter your Riot ID (e.g. `HideOnBush#KR1`). RiftFit looks up your account and remembers it, so next time it just says `Welcome back`. Delete `user_config.json` to switch accounts.

Then choose a mode:

```
Choose mode:
1. Track past 20 games
2. Track live game
3. Both (live in background)
4. Exit Application
```

Press Ctrl+C in any mode to return to the menu.

## Features

### Live game tracking (modes 2 and 3)
- Reads your K/D/A and CS from the League client running on your PC, so no API key is needed for the live part.
- Polls every second while you're in a game and slows down in the lobby, post-game or when League is closed.
- Saves a K/D/A snapshot every time it changes.
- When the game closes, fetches the finished match and works out your punishments.

### Overlay
While live tracking, a small always-on-top, click-through overlay appears in the top-left corner of your screen. It shows your deaths and CS/min with the push-ups and sit-ups you're racking up, or the current status (`SCANNING...`, `IN LOBBY`, `LOADING...`, `PROCESSING...`, `POST GAME`, `CLIENT CLOSED`).

### Past games (modes 1 and 3)
Pulls your last 20 matches, skips any already recorded, and calculates punishments for the rest.

### Punishments
After every game:
- **Deaths → Push-ups**: 1 push-up per death
- **Low CS → Sit-ups**: 1 sit-up for each CS/min below 10
- **Loss → Plank**: 1 minute plank if you lost
- **Demotion → Run**: 1 penalty run if you dropped a rank

Multipliers live in `src/rift_fitness_tracker/config.py`.

### Example output

```
[WORKER] 🎮 Match Found! (ID: 1234567890)
[LIVE STATS] KDA: 5/2/9 | CS/M: 7
[WORKER] 🏁 Game closed. Transitioning to processing...

[WORKOUT WORKBOOK REQUIRED]:
 -> 🏃 Push-ups: 2
 -> 🏋️ Sit-ups: 3
 -> 🪵 Planks: 0 min
 -> 👟 Penalty Runs: 0 km
```

## How it works

- **Live data**: the League Live Client Data API and the League client (LCU) on your own PC.
- **Riot API and database**: the app doesn't hold a Riot API key or connect to the database directly. Both go through a home server exposed with Tailscale Funnel (`PROXY_BASE_URL` in `config.py`), which proxies Riot API calls (`/api/riot`) and stores data in PostgreSQL (`/api`).
- **Region**: EUW (`PLATFORM_URL` / `REGION_URL` in `config.py`).

Tables: `summoners`, `matches`, `match_participants`, `live_games`, `punishments`, `rank_history`. See [database_schema.md](database_schema.md) for the full diagram.

## Running from source

Requires Windows and Python 3.13.

```bash
pip install -r requirements.txt
python src/rift_fitness_tracker/main.py
```

The update check is skipped when running from source.

### Building the exe

```bash
pyinstaller --noconfirm rift_fitness_tracker.spec
```

This produces `dist/RiftFit.exe`. Pushing a tag like `v1.2.3` runs the release workflow, which builds the exe and publishes `RiftFit.exe` and `RiftFit-Windows.zip` to a GitHub release.

RiftFit isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone officially involved in producing or managing Riot Games properties. Riot Games, and all associated properties are trademarks or registered trademarks of Riot Games, Inc.
