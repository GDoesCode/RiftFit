import { useEffect, useState } from "react";
import { getPunishments, getRankHistory, getSummoner } from "../api";
import type { MatchPunishment, RankPoint, Summoner } from "../types";
import { useTicks } from "../ticks";
import { rememberPlayer } from "../recent";
import ProfileIcon from "../components/ProfileIcon";
import SinceYouStarted from "../components/SinceYouStarted";
import WorkoutChart from "../components/WorkoutChart";
import RankChart from "../components/RankChart";
import MatchList from "../components/MatchList";
import ClaimProfile from "../components/ClaimProfile";
import { useAuth } from "../auth";
import { DEMO_PUUID } from "../demo";

type Data = { summoner: Summoner; matches: MatchPunishment[]; ranks: RankPoint[] };

export default function Profile({ puuid }: { puuid: string }) {
  const [data, setData] = useState<Data | null>(null);
  const [error, setError] = useState<string | null>(null);
  const { user } = useAuth();
  const ticks = useTicks(puuid, !!user?.summoners.includes(puuid));

  useEffect(() => {
    let cancelled = false;
    setData(null);
    setError(null);
    Promise.all([getSummoner(puuid), getPunishments(puuid), getRankHistory(puuid)])
      .then(([summoner, matches, ranks]) => {
        if (cancelled) return;
        rememberPlayer(summoner);
        setData({ summoner, matches, ranks });
      })
      .catch((err) => !cancelled && setError(err instanceof Error ? err.message : "Something went wrong."));
    return () => {
      cancelled = true;
    };
  }, [puuid]);

  if (error)
    return (
      <section className="panel">
        <p className="error">{error}</p>
        <a href="#/">Back to search</a>
      </section>
    );
  if (!data) return <p className="loading">Loading profile…</p>;

  const { summoner, matches, ranks } = data;
  const since = matches.length ? new Date(matches[matches.length - 1].played_at) : null;

  return (
    <div className="profile">
      <section className="profile-head">
        <ProfileIcon id={summoner.profile_icon_id} size={72} />
        <div>
          <h1>{summoner.game_name}</h1>
          <p className="muted">
            {matches.length} games tracked
            {since && ` since ${since.toLocaleDateString(undefined, { month: "long", day: "numeric", year: "numeric" })}`}
            {summoner.puuid === DEMO_PUUID && " · demo data"}
          </p>
          {puuid !== DEMO_PUUID && <ClaimProfile puuid={puuid} />}
        </div>
      </section>

      {matches.length === 0 ? (
        <section className="panel">
          <p>No games tracked yet. Run RiftFit while you play and your punishments will show up here.</p>
        </section>
      ) : (
        <>
          <SinceYouStarted matches={matches} ranks={ranks} isDone={ticks.isDone} />
          <WorkoutChart matches={matches} isDone={ticks.isDone} />
          <RankChart ranks={ranks} />
          <MatchList matches={matches} ticks={ticks} />
        </>
      )}
    </div>
  );
}
