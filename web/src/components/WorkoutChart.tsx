import { useState } from "react";
import { Bar } from "react-chartjs-2";
import "./charts";
import type { Exercise, MatchPunishment } from "../types";
import { EXERCISES } from "../types";
import { byWeek } from "../stats";

type Props = { matches: MatchPunishment[]; isDone: (m: string, e: Exercise) => boolean };

export default function WorkoutChart({ matches, isDone }: Props) {
  const [view, setView] = useState<"owed" | "done">("owed");
  const weeks = byWeek(matches, isDone);
  const labels = weeks.map((w) => w.start.toLocaleDateString(undefined, { month: "short", day: "numeric" }));

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Workouts per week</h2>
        <div className="toggle" role="tablist">
          <button className={view === "owed" ? "on" : ""} onClick={() => setView("owed")}>
            Earned
          </button>
          <button className={view === "done" ? "on" : ""} onClick={() => setView("done")}>
            Ticked off
          </button>
        </div>
      </div>
      <div className="chart">
        <Bar
          data={{
            labels,
            datasets: EXERCISES.map((ex) => ({
              label: ex.unit === "min" ? `${ex.label} (min)` : ex.label,
              data: weeks.map((w) => w[view][ex.key]),
              backgroundColor: ex.color,
              borderRadius: 3,
            })),
          }}
          options={{
            maintainAspectRatio: false,
            responsive: true,
            interaction: { mode: "index", intersect: false },
            scales: { x: { stacked: true, grid: { display: false } }, y: { stacked: true, beginAtZero: true } },
            plugins: {
              legend: { position: "bottom" },
              tooltip: {
                callbacks: {
                  footer: (items) => `${weeks[items[0].dataIndex].games} games`,
                },
              },
            },
          }}
        />
      </div>
    </section>
  );
}
