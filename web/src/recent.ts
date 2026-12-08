// Players looked up on this device, newest first, so the search bar can offer them again.
import type { Summoner } from "./types";

export type RecentPlayer = { puuid: string; name: string; icon: number | null };

const KEY = "riftfit.recentSearches";
const MAX = 8;

export function loadRecent(): RecentPlayer[] {
  try {
    const parsed = JSON.parse(localStorage.getItem(KEY) ?? "[]");
    return Array.isArray(parsed) ? parsed.filter((p) => p && typeof p.puuid === "string" && typeof p.name === "string") : [];
  } catch {
    return [];
  }
}

function save(list: RecentPlayer[]) {
  try {
    localStorage.setItem(KEY, JSON.stringify(list));
  } catch {
    // Storage full or blocked (private mode). Remembering is optional.
  }
}

export function rememberPlayer(s: Summoner) {
  if (!s.game_name) return;
  const entry: RecentPlayer = { puuid: s.puuid, name: s.game_name, icon: s.profile_icon_id };
  save([entry, ...loadRecent().filter((p) => p.puuid !== s.puuid)].slice(0, MAX));
}

export function forgetPlayer(puuid: string): RecentPlayer[] {
  const list = loadRecent().filter((p) => p.puuid !== puuid);
  save(list);
  return list;
}
