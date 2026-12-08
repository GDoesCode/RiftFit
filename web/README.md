# RiftFit website (riftfit.win)

Read-only progress site for RiftFit players: punishments per match with tick-offs, workouts per week, rank over time, and a "since you started" view of in-game and real-life progress.

## Run it locally

```bash
cd web
npm install
npm run dev
```

Open http://localhost:5173 and search `demo` (or go to `#/p/demo`) to see the site with made-up data. Real profiles need the server endpoints below.

## Server endpoints

The site reads from the database API at `VITE_API_BASE` (default `https://homeserver.tailc3477d.ts.net`, see `.env.example`). It uses these GET routes, from `backend-api/database_api/website_routes.go`:

- `GET /api/web/summoners/search?name=`
- `GET /api/web/summoners/:puuid`
- `GET /api/web/summoners/:puuid/punishments?limit=&offset=`
- `GET /api/web/summoners/:puuid/rank-history?queue=`

They must send CORS headers for `https://riftfit.win`.

## Deploy to Cloudflare Pages

1. Add `riftfit.win` to Cloudflare and switch the domain's nameservers to the ones Cloudflare gives you.
2. In Cloudflare Pages, connect this repo with **Root directory** `web`, **Build command** `npm run build` and **Output directory** `dist`.
3. Optionally set `VITE_API_BASE` as an environment variable.
4. Add `riftfit.win` as a custom domain on the Pages project.

## Notes

- Ticked-off exercises are saved in the browser (localStorage) until accounts arrive in v2, so they don't sync between devices.
- Riot ID tags aren't stored on the server yet, so search matches on the game name only.
