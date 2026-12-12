// Website accounts (issue #27): sign in to a RiftFit account with Google or
// Discord (you can link both), then claim your Riot account to tick off
// workouts. Visitors get a read-only view.
//
// The session token lives in localStorage and goes out as a Bearer header,
// because the API is on a different site from riftfit.win and browsers won't
// send its cookies from here.
import { createContext, useCallback, useContext, useEffect, useState } from "react";
import type { ReactNode } from "react";
import type { Exercise } from "./types";

const API_BASE = (import.meta.env.VITE_API_BASE ?? "https://homeserver.tailc3477d.ts.net").replace(/\/$/, "");
const TOKEN_KEY = "riftfit.session";

export type User = { id: number; display_name: string; avatar_url: string; summoners: string[]; providers: string[] };
export type Provider = { name: string; label: string };

export class AuthError extends Error {}

async function call<T>(method: string, path: string, body?: unknown): Promise<T> {
  const token = localStorage.getItem(TOKEN_KEY);
  const headers: Record<string, string> = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers["Content-Type"] = "application/json";
  let resp: Response;
  try {
    resp = await fetch(`${API_BASE}/api/web${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new Error("Couldn't reach the RiftFit server. Please try again in a moment.");
  }
  if (resp.status === 401) throw new AuthError("Please sign in again.");
  if (!resp.ok) {
    const msg = await resp
      .json()
      .then((j: { error?: string }) => j.error)
      .catch(() => undefined);
    throw new Error(msg ?? `The RiftFit server answered ${resp.status}.`);
  }
  if (resp.status === 204) return undefined as T;
  return resp.json() as Promise<T>;
}

export function providerStartUrl(provider: string, returnPath: string, linkTicket?: string) {
  let u = `${API_BASE}/api/web/auth/${encodeURIComponent(provider)}/start?return=${encodeURIComponent(returnPath)}`;
  if (linkTicket) u += `&link=${encodeURIComponent(linkTicket)}`;
  return u;
}

// The site's own sign-in page, which lists the providers that are set up.
export function signInHref(returnPath: string) {
  return `#/signin?return=${encodeURIComponent(returnPath)}`;
}

export const getProviders = () => call<Provider[]>("GET", "/auth/providers");

// Adds another provider to the signed-in account (full-page redirect).
export async function linkProvider(provider: string) {
  const { ticket } = await call<{ ticket: string }>("POST", "/auth/link-ticket");
  window.location.href = providerStartUrl(provider, "/account", ticket);
}

export const unlinkProvider = (provider: string) =>
  call<User>("DELETE", `/auth/identities/${encodeURIComponent(provider)}`);

export async function exchangeLoginCode(code: string): Promise<User> {
  const out = await call<{ token: string; user: User }>("POST", "/auth/exchange", { code });
  localStorage.setItem(TOKEN_KEY, out.token);
  return out.user;
}

export type Tick = { match_id: string; exercise: Exercise };
export type TickChange = { match_id: string; exercises: Exercise[]; done: boolean };

export const getTicks = (puuid: string) => call<Tick[]>("GET", `/summoners/${encodeURIComponent(puuid)}/ticks`);
export const putTicks = (puuid: string, changes: TickChange[]) =>
  call<void>("PUT", `/summoners/${encodeURIComponent(puuid)}/ticks`, changes);
export const startClaim = (puuid: string) =>
  call<{ icon_id: number; expires_at: string }>("POST", `/summoners/${encodeURIComponent(puuid)}/claim`);
export const verifyClaim = (puuid: string) => call<User>("POST", `/summoners/${encodeURIComponent(puuid)}/claim/verify`);
export const releaseClaim = (puuid: string) => call<void>("DELETE", `/summoners/${encodeURIComponent(puuid)}/claim`);

type AuthState = {
  user: User | null;
  ready: boolean;
  setUser: (u: User | null) => void;
  signOut: () => void;
};

const AuthContext = createContext<AuthState>({ user: null, ready: true, setUser: () => {}, signOut: () => {} });

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null);
  const [ready, setReady] = useState(() => !localStorage.getItem(TOKEN_KEY));

  useEffect(() => {
    if (!localStorage.getItem(TOKEN_KEY)) return;
    call<User>("GET", "/me")
      .then(setUser)
      .catch((err) => {
        if (err instanceof AuthError) localStorage.removeItem(TOKEN_KEY);
      })
      .finally(() => setReady(true));
  }, []);

  const signOut = useCallback(() => {
    call("POST", "/auth/logout").catch(() => {});
    localStorage.removeItem(TOKEN_KEY);
    setUser(null);
  }, []);

  return <AuthContext.Provider value={{ user, ready, setUser, signOut }}>{children}</AuthContext.Provider>;
}

export const useAuth = () => useContext(AuthContext);
