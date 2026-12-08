// Ticked-off exercises.
//
// Real profiles: ticks live on the server. Everyone can see them; only the
// signed-in owner can change them. The demo profile keeps ticks in this browser
// so visitors can try it out.
//
// Before accounts existed, ticks were saved in the browser under
// riftfit.ticks.<puuid>. The owner is offered a one-time import of those.
import { useCallback, useEffect, useState } from "react";
import type { Exercise } from "./types";
import { DEMO_PUUID } from "./demo";
import { getTicks, putTicks } from "./auth";
import type { TickChange } from "./auth";

type TickMap = Record<string, Partial<Record<Exercise, boolean>>>;

const localKey = (puuid: string) => `riftfit.ticks.${puuid}`;

function loadLocal(puuid: string): TickMap {
  try {
    return JSON.parse(localStorage.getItem(localKey(puuid)) ?? "{}") as TickMap;
  } catch {
    return {};
  }
}

function apply(map: TickMap, changes: TickChange[]): TickMap {
  const next = { ...map };
  for (const ch of changes) {
    const entry = { ...(next[ch.match_id] ?? {}) };
    for (const ex of ch.exercises) entry[ex] = ch.done;
    next[ch.match_id] = entry;
  }
  return next;
}

function localChanges(map: TickMap): TickChange[] {
  return Object.entries(map)
    .map(([match_id, entry]) => ({
      match_id,
      exercises: (Object.keys(entry) as Exercise[]).filter((ex) => entry[ex]),
      done: true,
    }))
    .filter((ch) => ch.exercises.length > 0);
}

export function useTicks(puuid: string, isOwner: boolean) {
  const isDemo = puuid === DEMO_PUUID;
  const [ticks, setTicks] = useState<TickMap>(() => (isDemo ? loadLocal(puuid) : {}));
  const [error, setError] = useState<string | null>(null);
  const [pendingImport, setPendingImport] = useState(0);

  useEffect(() => {
    setError(null);
    if (isDemo) {
      setTicks(loadLocal(puuid));
      return;
    }
    let cancelled = false;
    setTicks({});
    getTicks(puuid)
      .then((list) => {
        if (cancelled) return;
        const map: TickMap = {};
        for (const t of list) (map[t.match_id] ??= {})[t.exercise] = true;
        setTicks(map);
      })
      .catch((err) => !cancelled && setError(err instanceof Error ? err.message : "Couldn't load ticks."));
    return () => {
      cancelled = true;
    };
  }, [puuid, isDemo]);

  // Offer the owner the ticks this browser saved before accounts existed.
  useEffect(() => {
    setPendingImport(!isDemo && isOwner ? localChanges(loadLocal(puuid)).length : 0);
  }, [puuid, isDemo, isOwner]);

  const canEdit = isDemo || isOwner;

  const change = useCallback(
    (changes: TickChange[]) => {
      if (!canEdit) return;
      const before = ticks;
      const next = apply(ticks, changes);
      setTicks(next);
      if (isDemo) {
        localStorage.setItem(localKey(puuid), JSON.stringify(next));
        return;
      }
      setError(null);
      putTicks(puuid, changes).catch((err) => {
        setTicks(before);
        setError(err instanceof Error ? err.message : "Couldn't save that tick.");
      });
    },
    [canEdit, isDemo, puuid, ticks],
  );

  const toggle = useCallback(
    (matchId: string, ex: Exercise) => change([{ match_id: matchId, exercises: [ex], done: !ticks[matchId]?.[ex] }]),
    [change, ticks],
  );

  const setMatch = useCallback(
    (matchId: string, exercises: Exercise[], done: boolean) => change([{ match_id: matchId, exercises, done }]),
    [change],
  );

  const importLocal = useCallback(async () => {
    const changes = localChanges(loadLocal(puuid));
    if (!changes.length) return;
    try {
      await putTicks(puuid, changes);
      setTicks((cur) => apply(cur, changes));
      localStorage.removeItem(localKey(puuid));
      setPendingImport(0);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Couldn't import those ticks.");
    }
  }, [puuid]);

  const dismissImport = useCallback(() => {
    localStorage.removeItem(localKey(puuid));
    setPendingImport(0);
  }, [puuid]);

  const isDone = useCallback((matchId: string, ex: Exercise) => !!ticks[matchId]?.[ex], [ticks]);

  return { isDone, toggle, setMatch, canEdit, isDemo, error, pendingImport, importLocal, dismissImport };
}
