import type { Exercise, MatchPunishment, RankPoint } from "../types";
import { EXERCISES } from "../types";
import { firstVsLatest, totals } from "../stats";
import { QUEUE_LABELS, rankText, toLadder } from "../rank";

type Props = { matches: MatchPunishment[]; ranks: RankPoint[]; isDone: (m: string, e: Exercise) => boolean };

function pickQueue(ranks: RankPoint[]): RankPoint[] {
  const solo = ranks.filter((r) => r.queue_type === "RANKED_SOLO_5x5");
  if (solo.length) return solo;
  const first = ranks[0]?.queue_type;
  return ranks.filter((r) => r.queue_type === first);
}

function Delta({ before, after, lowerIsBetter, digits = 1 }: { before: number | null; after: number | null; lowerIsBetter?: boolean; digits?: number }) {
  if (before == null || after == null) return <span className="muted">not enough data</span>;
  const diff = after - before;
  const better = lowerIsBetter ? diff < 0 : diff > 0;
  const same = Math.abs(diff) < 0.05;
  return (
    <span>
      {before.toFixed(digits)} → <strong>{after.toFixed(digits)}</strong>{" "}
      {!same && <span className={better ? "good" : "muted"}>{better ? "▲ better" : "▼"}</span>}
    </span>
  );
}

export default function SinceYouStarted({ matches, ranks, isDone }: Props) {
  const queue = pickQueue(ranks);
  const start = queue[0];
  const now = queue[queue.length - 1];
  const climbed = start && now ? toLadder(now.tier, now.division, now.lp) - toLadder(start.tier, start.division, start.lp) : null;
  const cmp = firstVsLatest(matches);
  const { owed, done } = totals(matches, isDone);
  const owedAll = owed.pushups + owed.situps + owed.plank_minutes + owed.runs;
  const doneAll = done.pushups + done.situps + done.plank_minutes + done.runs;
  const pct = owedAll ? Math.round((doneAll / owedAll) * 100) : 0;

  return (
    <section className="since">
      <h2>Since you started</h2>
      <div className="since-grid">
        <div className="card">
          <h3>In game</h3>
          {start && now ? (
            <>
              <p className="big">
                {rankText(now.tier, now.division, now.lp)}
                {climbed != null && climbed !== 0 && (
                  <span className={climbed > 0 ? "good" : "muted"}>
                    {" "}
                    {climbed > 0 ? "+" : ""}
                    {climbed} LP
                  </span>
                )}
              </p>
              <p className="muted">
                Started at {rankText(start.tier, start.division, start.lp)} in {QUEUE_LABELS[start.queue_type] ?? start.queue_type}
              </p>
            </>
          ) : (
            <p className="muted">No ranked games tracked yet.</p>
          )}
          {cmp && (
            <dl className="compare">
              <dt>Deaths per game</dt>
              <dd>
                <Delta before={cmp.deaths[0]} after={cmp.deaths[1]} lowerIsBetter />
              </dd>
              <dt>CS per minute</dt>
              <dd>
                <Delta before={cmp.csMin[0]} after={cmp.csMin[1]} />
              </dd>
            </dl>
          )}
          {cmp && <p className="footnote">Your first {cmp.size} games compared with your latest {cmp.size}.</p>}
        </div>

        <div className="card">
          <h3>In real life</h3>
          <div className="totals">
            {EXERCISES.map((ex) => (
              <div key={ex.key} className="total" style={{ borderColor: ex.color }}>
                <span className="num">{owed[ex.key].toLocaleString()}</span>
                <span className="muted">
                  {ex.label}
                  {ex.unit === "min" ? " (min)" : ""}
                </span>
              </div>
            ))}
          </div>
          <div className="meter" aria-label={`${pct}% of workouts ticked off`}>
            <div style={{ width: `${pct}%` }} />
          </div>
          <p className="muted">
            {doneAll > 0 && pct === 0 ? "<1" : pct}% ticked off ({doneAll.toLocaleString()} of {owedAll.toLocaleString()})
          </p>
          {cmp && (
            <dl className="compare">
              <dt>Reps earned per game</dt>
              <dd>
                <Delta before={cmp.reps[0]} after={cmp.reps[1]} lowerIsBetter />
              </dd>
            </dl>
          )}
        </div>
      </div>
    </section>
  );
}
