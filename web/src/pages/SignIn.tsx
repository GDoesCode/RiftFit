import { useEffect, useState } from "react";
import { getProviders, providerStartUrl } from "../auth";
import type { Provider } from "../auth";

// #/signin?return=/p/<puuid> — pick how to sign in.
export default function SignIn({ query }: { query: string }) {
  const ret = new URLSearchParams(query).get("return") ?? "/";
  const [providers, setProviders] = useState<Provider[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    getProviders()
      .then(setProviders)
      .catch((err) => setError(err instanceof Error ? err.message : "Couldn't load sign-in options."));
  }, []);

  return (
    <section className="panel signin">
      <h2>Sign in to RiftFit</h2>
      <p className="muted">
        Use whichever account you like. You can link the other one later, and it signs in to the same RiftFit account.
        After signing in, claim your League profile to tick off your workouts.
      </p>
      {error && <p className="error">{error}</p>}
      {providers && providers.length === 0 && <p className="muted">Signing in isn't switched on yet. Check back soon.</p>}
      <div className="provider-buttons">
        {providers?.map((p) => (
          <a key={p.name} className={`btn provider ${p.name}`} href={providerStartUrl(p.name, ret)}>
            Continue with {p.label}
          </a>
        ))}
      </div>
    </section>
  );
}
