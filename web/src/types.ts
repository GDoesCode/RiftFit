export type Summoner = {
  puuid: string;
  game_name: string;
  profile_icon_id: number | null;
  summoner_level: number | null;
};

export type MatchPunishment = {
  match_id: string;
  played_at: string;
  queue_id: number | null;
  game_mode: string | null;
  duration_sec: number | null;
  champion: string | null;
  kills: number | null;
  deaths: number | null;
  assists: number | null;
  cs: number | null;
  /** "SUPPORT", "MIDDLE", ... null for old rows. */
  position: string | null;
  /** Null for games stored before vision score was recorded. */
  vision_score: number | null;
  pushups: number;
  situps: number;
  plank_minutes: number;
  runs: number;
};

export type RankPoint = {
  match_id: string | null;
  queue_type: string;
  tier: string;
  division: string;
  lp: number;
  at: string;
};

export type Exercise = "pushups" | "situps" | "plank_minutes" | "runs";

export const EXERCISES: { key: Exercise; label: string; unit: string; color: string }[] = [
  { key: "pushups", label: "Push-ups", unit: "reps", color: "#c8aa6e" },
  { key: "situps", label: "Sit-ups", unit: "reps", color: "#0ac8b9" },
  { key: "plank_minutes", label: "Plank", unit: "min", color: "#7b8cde" },
  { key: "runs", label: "Runs", unit: "runs", color: "#e06c75" },
];
