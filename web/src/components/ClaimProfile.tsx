import { useEffect, useState } from "react";
import { releaseClaim, signInHref, startClaim, useAuth, verifyClaim } from "../auth";
import ProfileIcon from "./ProfileIcon";

// Shows who can edit this profile and lets the right person claim it.
export default function ClaimProfile({ puuid }: { puuid: string }) {
  const { user, ready, setUser } = useAuth();
  const [challenge, setChallenge] = useState<{ icon_id: number; expires_at: string } | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [now, setNow] = useState(Date.now());

  useEffect(() => {
    setChallenge(null);
    setError(null);
  }, [puuid]);

  useEffect(() => {
    if (!challenge) return;
    const t = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(t);
  }, [challenge]);

  if (!ready) return null;
  const owns = !!user?.summoners.includes(puuid);

  async function run<T>(fn: () => Promise<T>, then: (v: T) => void) {
    setBusy(true);
    setError(null);
    try {
      then(await fn());
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong.");
    } finally {
      setBusy(false);
    }
  }

  if (!user)
    return (
      <p className="muted small claim">
        Is this you?{" "}
        <a className="btn btn-sm" href={signInHref(`/p/${encodeURIComponent(puuid)}`)}>
          Sign in
        </a>{" "}
        to tick off your workouts.
      </p>
    );

  if (owns)
    return (
      <p className="muted small claim">
        <span className="owner-badge">Your profile</span>{" "}
        <button
          className="btn btn-sm btn-quiet"
          disabled={busy}
          onClick={() =>
            run(
              () => releaseClaim(puuid),
              () => setUser({ ...user, summoners: user.summoners.filter((p) => p !== puuid) }),
            )
          }
        >
          This isn't me
        </button>
        {error && <span className="error"> {error}</span>}
      </p>
    );

  if (!challenge)
    return (
      <p className="muted small claim">
        <button className="btn btn-sm" disabled={busy} onClick={() => run(() => startClaim(puuid), setChallenge)}>
          This is me
        </button>
        {error && <span className="error"> {error}</span>}
      </p>
    );

  const left = Math.max(0, Math.round((new Date(challenge.expires_at).getTime() - now) / 1000));
  return (
    <div className="panel claim-box">
      <ProfileIcon id={challenge.icon_id} size={64} />
      <div>
        <p>
          To prove this account is yours, set your League profile icon to this one, then press <strong>Check</strong>.
          You can change it back afterwards.
        </p>
        <p className="muted small">
          {left > 0 ? `${Math.floor(left / 60)}:${String(left % 60).padStart(2, "0")} left` : "Time's up. Start again for a new icon."}
        </p>
        <div className="claim-actions">
          <button
            className="btn btn-primary"
            disabled={busy || left === 0}
            onClick={() =>
              run(
                () => verifyClaim(puuid),
                (u) => {
                  setUser(u);
                  setChallenge(null);
                },
              )
            }
          >
            {busy ? "Checking…" : "Check"}
          </button>
          <button className="btn" disabled={busy} onClick={() => run(() => startClaim(puuid), setChallenge)}>
            New icon
          </button>
          <button className="btn btn-quiet" onClick={() => setChallenge(null)}>
            Cancel
          </button>
        </div>
        {error && <p className="error small">{error}</p>}
      </div>
    </div>
  );
}
