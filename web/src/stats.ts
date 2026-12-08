import type { Exercise, MatchPunishment } from "./types";

export function startOfWeek(d: Date): Date {
  const x = new Date(d);
  x.setHours(0, 0, 0, 0);
  x.setDate(x.getDate() - ((x.getDay() + 6) % 7)); // Monday
  return x;
}

export type Week = { start: Date; owed: Record<Exercise, number>; done: Record<Exercise, number>; games: number };

const zero = (): Record<Exercise, number> => ({ pushups: 0, situps: 0, plank_minutes: 0, runs: 0 });

export function byWeek(matches: MatchPunishment[], isDone: (m: string, e: Exercise) => boolean): Week[] {
  if (matches.length === 0) return [];
  const map = new Map<number, Week>();
  for (const m of matches) {
    const start = startOfWeek(new Date(m.played_at));
    const k = start.getTime();
    let w = map.get(k);
    if (!w) {
      w = { start, owed: zero(), done: zero(), games: 0 };
      map.set(k, w);
    }
    w.games++;
    for (const ex of ["pushups", "situps", "plank_minutes", "runs"] as Exercise[]) {
      w.owed[ex] += m[ex];
      if (isDone(m.match_id, ex)) w.done[ex] += m[ex];
    }
  }
  // Fill empty weeks so the chart's time axis is honest.
  const keys = [...map.keys()].sort((a, b) => a - b);
  const out: Week[] = [];
  for (let t = new Date(keys[0]); t.getTime() <= keys[keys.length - 1]; t.setDate(t.getDate() + 7)) {
    const k = startOfWeek(t).getTime();
    out.push(map.get(k) ?? { start: new Date(k), owed: zero(), done: zero(), games: 0 });
  }
  return out;
}

export function totals(matches: MatchPunishment[], isDone: (m: string, e: Exercise) => boolean) {
  const owed = zero();
  const done = zero();
  for (const m of matches)
    for (const ex of ["pushups", "situps", "plank_minutes", "runs"] as Exercise[]) {
      owed[ex] += m[ex];
      if (isDone(m.match_id, ex)) done[ex] += m[ex];
    }
  return { owed, done };
}

// Compare the player's first games with their latest ones.
export function firstVsLatest(matches: MatchPunishment[], n = 10) {
  const chrono = [...matches].sort((a, b) => a.played_at.localeCompare(b.played_at));
  if (chrono.length < 4) return null;
  const size = Math.min(n, Math.floor(chrono.length / 2));
  const avg = (list: MatchPunishment[], f: (m: MatchPunishment) => number | null) => {
    const vals = list.map(f).filter((v): v is number => v != null && Number.isFinite(v));
    return vals.length ? vals.reduce((a, b) => a + b, 0) / vals.length : null;
  };
  const csMin = (m: MatchPunishment) => (m.cs != null && m.duration_sec ? m.cs / (m.duration_sec / 60) : null);
  const reps = (m: MatchPunishment) => m.pushups + m.situps;
  const first = chrono.slice(0, size);
  const latest = chrono.slice(-size);
  return {
    size,
    deaths: [avg(first, (m) => m.deaths), avg(latest, (m) => m.deaths)] as const,
    csMin: [avg(first, csMin), avg(latest, csMin)] as const,
    reps: [avg(first, reps), avg(latest, reps)] as const,
  };
}
