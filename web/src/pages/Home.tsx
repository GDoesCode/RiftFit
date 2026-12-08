import { useState } from "react";
import { searchSummoners } from "../api";
import type { Summoner } from "../types";
import ProfileIcon from "../components/ProfileIcon";

export default function Home() {
  const [query, setQuery] = useState("");
  const [results, setResults] = useState<Summoner[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    // People often paste Name#TAG. The tag isn't stored yet, so search on the name.
    const name = query.split("#")[0].trim();
    if (!name) return;
    setLoading(true);
    setError(null);
    try {
      const found = await searchSummoners(name);
      if (found.length === 1) {
        window.location.hash = `#/p/${encodeURIComponent(found[0].puuid)}`;
        return;
      }
      setResults(found);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <section className="hero">
      <h1>
        Every death is a push-up.
        <br />
        <span className="accent">See how far you've come.</span>
      </h1>
      <p className="lede">
        RiftFit turns your League games into workouts. Look up your Riot ID to see your punishments, your rank climb and
        how much stronger you've got since you started.
      </p>
      <form className="search" onSubmit={onSubmit}>
        <input
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          placeholder="Riot ID, e.g. HideOnBush#KR1"
          aria-label="Riot ID"
          autoFocus
        />
        <button type="submit" disabled={loading}>
          {loading ? "Searching…" : "Find me"}
        </button>
      </form>
      <p className="hint">
        Not using RiftFit yet? <a href="#/p/demo">Try the demo profile</a>.
      </p>
      {error && <p className="error">{error}</p>}
      {results && results.length === 0 && (
        <p className="error">No RiftFit player with that name yet. Play a game with the app running and try again.</p>
      )}
      {results && results.length > 1 && (
        <ul className="results">
          {results.map((s) => (
            <li key={s.puuid}>
              <a href={`#/p/${encodeURIComponent(s.puuid)}`}>
                <ProfileIcon id={s.profile_icon_id} size={36} />
                <span>{s.game_name}</span>
                {s.summoner_level != null && <span className="muted">Level {s.summoner_level}</span>}
              </a>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
