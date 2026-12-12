// Made-up data so the site can be previewed without the server. Search "demo".
import type { MatchPunishment, RankPoint, Summoner } from "./types";
import { fromLadder, toLadder } from "./rank";

export const DEMO_PUUID = "demo";

export const demoSummoner: Summoner = {
  puuid: DEMO_PUUID,
  game_name: "Demo Player",
  profile_icon_id: 29,
  summoner_level: 187,
};

const SUPPORTS = new Set(["Thresh", "Lux", "Leona"]);
const CHAMPS = ["Garen", "Ahri", "Jinx", "Thresh", "Lee Sin", "Lux", "Darius", "Ezreal", "Leona", "Yasuo"];

function rng(seed: number) {
  return () => {
    seed = (seed * 1664525 + 1013904223) % 4294967296;
    return seed / 4294967296;
  };
}

let cache: { matches: MatchPunishment[]; ranks: RankPoint[] } | null = null;

function build() {
  if (cache) return cache;
  const rand = rng(42);
  const matches: MatchPunishment[] = [];
  const ranks: RankPoint[] = [];
  const now = Date.now();
  const games = 90;
  let ladder = toLadder("SILVER", "III", 40);
  for (let i = 0; i < games; i++) {
    const progress = i / games; // the player slowly gets better
    const at = new Date(now - (games - i) * 1.1 * 86400000 + rand() * 3600000 * 6);
    const deaths = Math.max(0, Math.round(8 - progress * 4 + (rand() - 0.5) * 6));
    const csPerMin = 5 + progress * 2.5 + (rand() - 0.5) * 2;
    const duration = 1500 + Math.round(rand() * 900);
    const won = rand() < 0.42 + progress * 0.3;
    const before = fromLadder(ladder);
    ladder = Math.max(0, ladder + 5 + (won ? 18 + Math.round(rand() * 6) : -(16 + Math.round(rand() * 6))));
    const after = fromLadder(ladder);
    const demoted = !won && toLadder(after.tier, after.division, 0) < toLadder(before.tier, before.division, 0);
    const id = `NA1_${5000000000 + i}`;
    const champion = CHAMPS[Math.floor(rand() * CHAMPS.length)];
    const support = SUPPORTS.has(champion);
    // Supports barely farm and are punished on vision score instead (target 2.5/min, 4 sit-ups per point short)
    const visionPerMin = support ? 1.2 + progress * 1.1 + (csPerMin - 6.25) * 0.3 : 0.5 + progress * 0.3;
    const farm = support ? csPerMin / 5 : csPerMin;
    matches.push({
      match_id: id,
      played_at: at.toISOString(),
      queue_id: i % 7 === 3 ? 450 : i % 5 === 2 ? 440 : 420,
      game_mode: i % 7 === 3 ? "ARAM" : "CLASSIC",
      duration_sec: duration,
      champion,
      kills: Math.round(rand() * 10 + progress * 3),
      deaths,
      assists: Math.round(rand() * 12),
      cs: Math.round((farm * duration) / 60),
      position: support ? "SUPPORT" : "MIDDLE",
      vision_score: Math.round((visionPerMin * duration) / 60),
      pushups: deaths,
      situps: support ? Math.round(Math.max(0, 2.5 - visionPerMin) * 4) : Math.max(0, Math.round(10 - csPerMin)),
      plank_minutes: won ? 0 : 1,
      runs: demoted ? 1 : 0,
    });
    ranks.push({ match_id: id, queue_type: "RANKED_SOLO_5x5", ...after, at: at.toISOString() });
  }
  matches.reverse(); // the API returns newest first
  cache = { matches, ranks };
  return cache;
}

export const demoPunishments = () => build().matches;
export const demoRanks = () => build().ranks;
