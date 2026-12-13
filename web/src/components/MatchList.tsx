import { useState } from "react";
import type { Exercise, MatchPunishment } from "../types";
import { EXERCISES } from "../types";
import type { useTicks } from "../ticks";
import { isRanked, queueLabel } from "../queues";

type Props = { matches: MatchPunishment[]; ticks: ReturnType<typeof useTicks> };

const PAGE = 15;

export default function MatchList({ matches, ticks }: Props) {
  const [shown, setShown] = useState(PAGE);

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Punishments</h2>
        <span className="muted small">
          {ticks.isDemo
            ? "Demo: ticks are saved in this browser."
            : ticks.canEdit
              ? "Tick off workouts as you do them."
              : "Only this player can tick these off."}
        </span>
      </div>
      {ticks.error && <p className="error small">{ticks.error}</p>}
      {ticks.pendingImport > 0 && (
        <p className="import small">
          This browser has {ticks.pendingImport} game{ticks.pendingImport === 1 ? "" : "s"} of ticks saved from before you signed in.{" "}
          <button className="btn btn-sm btn-primary" onClick={ticks.importLocal}>
            Add them to your profile
          </button>{" "}
          <button className="btn btn-sm btn-quiet" onClick={ticks.dismissImport}>
            Discard
          </button>
        </p>
      )}
      <ul className="matches">
        {matches.slice(0, shown).map((m) => {
          const owed = EXERCISES.filter((ex) => m[ex.key] > 0);
          const allDone = owed.length > 0 && owed.every((ex) => ticks.isDone(m.match_id, ex.key));
          const won = m.plank_minutes === 0;
          const queue = queueLabel(m.queue_id, m.game_mode);
          return (
            <li key={m.match_id} className={allDone ? "match done" : "match"}>
              <div className="match-info">
                <span className={won ? "result win" : "result loss"}>{won ? "Win" : "Loss"}</span>
                <strong>{m.champion ?? "Unknown"}</strong>
                {queue && <span className={isRanked(m.queue_id) ? "queue ranked" : "queue"}>{queue}</span>}
                <span className="muted">
                  {m.kills ?? "?"}/{m.deaths ?? "?"}/{m.assists ?? "?"}
                  {statLine(m)}
                </span>
                <span className="muted small">
                  {new Date(m.played_at).toLocaleString(undefined, { month: "short", day: "numeric", hour: "numeric", minute: "2-digit" })}
                </span>
              </div>
              <div className="chips">
                {owed.length === 0 && <span className="muted">Nothing owed. Clean game!</span>}
                {owed.map((ex) => (
                  <Chip
                    key={ex.key}
                    label={chipText(ex.key, m[ex.key])}
                    color={ex.color}
                    done={ticks.isDone(m.match_id, ex.key)}
                    onToggle={ticks.canEdit ? () => ticks.toggle(m.match_id, ex.key) : undefined}
                  />
                ))}
                {owed.length > 1 && ticks.canEdit && (
                  <button className="btn btn-sm" onClick={() => ticks.setMatch(m.match_id, owed.map((ex) => ex.key), !allDone)}>
                    {allDone ? "Undo all" : "All done"}
                  </button>
                )}
              </div>
            </li>
          );
        })}
      </ul>
      {shown < matches.length && (
        <button className="btn more" onClick={() => setShown(shown + PAGE)}>
          Show more ({matches.length - shown} left)
        </button>
      )}
    </section>
  );
}

// Supports are punished on vision score, so show that instead of CS for them
function statLine(m: MatchPunishment) {
  if (!m.duration_sec) return "";
  const mins = m.duration_sec / 60;
  if (m.position === "SUPPORT" && m.vision_score != null) return ` · ${(m.vision_score / mins).toFixed(1)} vision/min`;
  if (m.cs != null) return ` · ${(m.cs / mins).toFixed(1)} CS/min`;
  return "";
}

function chipText(ex: Exercise, n: number) {
  switch (ex) {
    case "pushups":
      return `${n} push-up${n === 1 ? "" : "s"}`;
    case "situps":
      return `${n} sit-up${n === 1 ? "" : "s"}`;
    case "plank_minutes":
      return `${n} min plank`;
    case "runs":
      return `${n} run${n === 1 ? "" : "s"}`;
  }
}

function Chip({ label, color, done, onToggle }: { label: string; color: string; done: boolean; onToggle?: () => void }) {
  if (!onToggle)
    return (
      <span className={done ? "chip done readonly" : "chip readonly"} style={{ "--c": color } as React.CSSProperties}>
        <span className="box" aria-hidden>
          {done ? "✓" : ""}
        </span>
        {label}
        <span className="sr-only">{done ? " (done)" : " (not done yet)"}</span>
      </span>
    );
  return (
    <label className={done ? "chip done" : "chip"} style={{ "--c": color } as React.CSSProperties}>
      <input type="checkbox" checked={done} onChange={onToggle} />
      <span className="box" aria-hidden>
        {done ? "✓" : ""}
      </span>
      {label}
    </label>
  );
}
