import { useState } from "react";
import { Line } from "react-chartjs-2";
import "./charts";
import type { RankPoint } from "../types";
import { ladderLabel, QUEUE_LABELS, rankText, toLadder } from "../rank";

export default function RankChart({ ranks }: { ranks: RankPoint[] }) {
  const queues = [...new Set(ranks.map((r) => r.queue_type))].sort((a) => (a === "RANKED_SOLO_5x5" ? -1 : 1));
  const [queue, setQueue] = useState(queues[0]);
  const points = ranks.filter((r) => r.queue_type === queue);

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>Rank over time</h2>
        {queues.length > 1 && (
          <div className="toggle">
            {queues.map((q) => (
              <button key={q} className={q === queue ? "on" : ""} onClick={() => setQueue(q)}>
                {QUEUE_LABELS[q] ?? q}
              </button>
            ))}
          </div>
        )}
      </div>
      {points.length < 2 ? (
        <p className="muted">Play a couple of ranked games with RiftFit running to see your climb.</p>
      ) : (
        <div className="chart">
          <Line
            data={{
              labels: points.map((p) => new Date(p.at).toLocaleDateString(undefined, { month: "short", day: "numeric" })),
              datasets: [
                {
                  label: "Rank",
                  data: points.map((p) => toLadder(p.tier, p.division, p.lp)),
                  borderColor: "#c8aa6e",
                  backgroundColor: "rgba(200,170,110,0.12)",
                  fill: true,
                  tension: 0.25,
                  pointRadius: 0,
                  pointHitRadius: 8,
                },
              ],
            }}
            options={{
              maintainAspectRatio: false,
              responsive: true,
              interaction: { mode: "index", intersect: false },
              scales: {
                x: { grid: { display: false }, ticks: { maxTicksLimit: 8 } },
                y: { ticks: { stepSize: 100, callback: (v) => ladderLabel(Number(v)) } },
              },
              plugins: {
                legend: { display: false },
                tooltip: {
                  callbacks: { label: (item) => rankText(points[item.dataIndex].tier, points[item.dataIndex].division, points[item.dataIndex].lp) },
                },
              },
            }}
          />
        </div>
      )}
    </section>
  );
}
