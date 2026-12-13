import { useEffect, useState } from "react";
import { getProviders, linkProvider, signInHref, unlinkProvider, useAuth } from "../auth";
import type { Provider } from "../auth";

// #/account[?linked=google|error=..] — your sign-in methods and claimed profiles.
export default function Account({ query }: { query: string }) {
  const { user, ready, setUser, signOut } = useAuth();
  const params = new URLSearchParams(query);
  const [providers, setProviders] = useState<Provider[]>([]);
  const [error, setError] = useState<string | null>(params.get("error"));
  const [busy, setBusy] = useState(false);
  const linked = params.get("linked");

  useEffect(() => {
    getProviders().then(setProviders).catch(() => {});
  }, []);

  // A fresh link changes the provider list, so reload it from the server.
  useEffect(() => {
    if (linked && user && !user.providers.includes(linked)) window.location.reload();
  }, [linked, user]);

  if (!ready) return <p className="loading">Loading…</p>;
  if (!user)
    return (
      <section className="panel">
        <p>
          <a href={signInHref("/account")}>Sign in</a> to see your account.
        </p>
      </section>
    );

  const label = (name: string) => providers.find((p) => p.name === name)?.label ?? name;

  async function act(fn: () => Promise<void>) {
    setBusy(true);
    setError(null);
    try {
      await fn();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong.");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="account-page">
      <section className="panel">
        <h2>Your account</h2>
        <p className="muted">Signed in as {user.display_name}.</p>
        {linked && !error && <p className="good">{label(linked)} is now linked.</p>}
        {error && <p className="error">{error}</p>}

        <h3>Sign-in methods</h3>
        <ul className="plain">
          {user.providers.map((p) => (
            <li key={p}>
              {label(p)}{" "}
              {user.providers.length > 1 && (
                <button className="btn btn-sm btn-quiet" disabled={busy} onClick={() => act(async () => setUser(await unlinkProvider(p)))}>
                  Unlink
                </button>
              )}
            </li>
          ))}
        </ul>
        {providers
          .filter((p) => !user.providers.includes(p.name))
          .map((p) => (
            <button key={p.name} className={`btn provider ${p.name}`} disabled={busy} onClick={() => act(() => linkProvider(p.name))}>
              Link {p.label}
            </button>
          ))}

        <h3>Your League profiles</h3>
        {user.summoners.length === 0 ? (
          <p className="muted">None yet. Find yourself with the search, then press "This is me" on your profile.</p>
        ) : (
          <ul className="plain">
            {user.summoners.map((s) => (
              <li key={s}>
                <a href={`#/p/${encodeURIComponent(s)}`}>Open profile</a>
              </li>
            ))}
          </ul>
        )}

        <button className="btn sign-out" onClick={signOut}>
          Sign out
        </button>
      </section>
    </div>
  );
}
