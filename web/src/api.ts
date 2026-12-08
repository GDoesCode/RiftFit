import type { MatchPunishment, RankPoint, Summoner } from "./types";
import { demoPunishments, demoRanks, demoSummoner, DEMO_PUUID } from "./demo";

const API_BASE = (import.meta.env.VITE_API_BASE ?? "https://homeserver.tailc3477d.ts.net").replace(/\/$/, "");

async function get<T>(path: string): Promise<T> {
  let resp: Response;
  try {
    resp = await fetch(`${API_BASE}/api/web${path}`);
  } catch {
    throw new Error("Couldn't reach the RiftFit server. Please try again in a moment.");
  }
  if (resp.status === 404) throw new NotFoundError();
  if (!resp.ok) throw new Error(`The RiftFit server answered ${resp.status}.`);
  return resp.json() as Promise<T>;
}

export class NotFoundError extends Error {
  constructor() {
    super("We couldn't find that player.");
  }
}

export function searchSummoners(name: string): Promise<Summoner[]> {
  if (name.trim().toLowerCase() === "demo") return Promise.resolve([demoSummoner]);
  return get(`/summoners/search?name=${encodeURIComponent(name.trim())}`);
}

export function getSummoner(puuid: string): Promise<Summoner> {
  if (puuid === DEMO_PUUID) return Promise.resolve(demoSummoner);
  return get(`/summoners/${encodeURIComponent(puuid)}`);
}

export function getPunishments(puuid: string): Promise<MatchPunishment[]> {
  if (puuid === DEMO_PUUID) return Promise.resolve(demoPunishments());
  return get(`/summoners/${encodeURIComponent(puuid)}/punishments?limit=1000`);
}

export function getRankHistory(puuid: string): Promise<RankPoint[]> {
  if (puuid === DEMO_PUUID) return Promise.resolve(demoRanks());
  return get(`/summoners/${encodeURIComponent(puuid)}/rank-history`);
}
