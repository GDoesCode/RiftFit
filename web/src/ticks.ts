// Ticked-off exercises. Until accounts exist (v2) they're saved in this browser only.
import { useCallback, useEffect, useState } from "react";
import type { Exercise } from "./types";

type TickMap = Record<string, Partial<Record<Exercise, boolean>>>;

const key = (puuid: string) => `riftfit.ticks.${puuid}`;

function load(puuid: string): TickMap {
  try {
    return JSON.parse(localStorage.getItem(key(puuid)) ?? "{}") as TickMap;
  } catch {
    return {};
  }
}

export function useTicks(puuid: string) {
  const [ticks, setTicks] = useState<TickMap>(() => load(puuid));

  useEffect(() => setTicks(load(puuid)), [puuid]);

  const save = useCallback(
    (next: TickMap) => {
      setTicks(next);
      localStorage.setItem(key(puuid), JSON.stringify(next));
    },
    [puuid],
  );

  const toggle = useCallback(
    (matchId: string, ex: Exercise) => {
      const cur = ticks[matchId] ?? {};
      save({ ...ticks, [matchId]: { ...cur, [ex]: !cur[ex] } });
    },
    [ticks, save],
  );

  const setMatch = useCallback(
    (matchId: string, exercises: Exercise[], done: boolean) => {
      const entry: Partial<Record<Exercise, boolean>> = {};
      for (const ex of exercises) entry[ex] = done;
      save({ ...ticks, [matchId]: entry });
    },
    [ticks, save],
  );

  const isDone = useCallback((matchId: string, ex: Exercise) => !!ticks[matchId]?.[ex], [ticks]);

  return { isDone, toggle, setMatch };
}
