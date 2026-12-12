import { useEffect, useRef, useState } from "react";
import { exchangeLoginCode, useAuth } from "../auth";

// Discord sends people back to #/login?code=..&return=/p/<puuid>
export default function Login({ query }: { query: string }) {
  const { setUser } = useAuth();
  const params = new URLSearchParams(query);
  const [error, setError] = useState<string | null>(params.get("error"));
  const started = useRef(false);

  useEffect(() => {
    const code = params.get("code");
    if (!code || started.current) return;
    started.current = true;
    const ret = params.get("return") ?? "/";
    exchangeLoginCode(code)
      .then((user) => {
        setUser(user);
        // replace() so Back doesn't land on the used-up code.
        window.location.replace(`#${ret.startsWith("/") ? ret : "/"}`);
      })
      .catch((err) => setError(err instanceof Error ? err.message : "Sign-in didn't work."));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  return (
    <section className="panel">
      {error ? (
        <>
          <p className="error">{error}</p>
          <a href="#/">Back to search</a>
        </>
      ) : (
        <p className="loading">Signing you in…</p>
      )}
    </section>
  );
}
