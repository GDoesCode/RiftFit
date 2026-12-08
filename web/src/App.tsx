import { useEffect, useState } from "react";
import Home from "./pages/Home";
import Profile from "./pages/Profile";
import Login from "./pages/Login";
import { AuthProvider, signInUrl, useAuth } from "./auth";

// Hash routes keep the site fully static: #/ and #/p/<puuid>
function useRoute() {
  const [hash, setHash] = useState(window.location.hash);
  useEffect(() => {
    const onChange = () => {
      setHash(window.location.hash);
      window.scrollTo(0, 0);
    };
    window.addEventListener("hashchange", onChange);
    return () => window.removeEventListener("hashchange", onChange);
  }, []);
  return hash.replace(/^#/, "") || "/";
}

export default function App() {
  return (
    <AuthProvider>
      <Shell />
    </AuthProvider>
  );
}

function Account({ route }: { route: string }) {
  const { user, ready, signOut } = useAuth();
  if (!ready) return null;
  if (!user) return <a href={signInUrl(route.startsWith("/login") ? "/" : route)}>Sign in</a>;
  return (
    <span className="account">
      {user.avatar_url && <img src={user.avatar_url} alt="" width={22} height={22} />}
      {user.summoners[0] ? <a href={`#/p/${encodeURIComponent(user.summoners[0])}`}>{user.display_name}</a> : user.display_name}
      <button className="link" onClick={signOut}>
        Sign out
      </button>
    </span>
  );
}

function Shell() {
  const route = useRoute();
  const profile = route.match(/^\/p\/([^?]+)/);
  const login = route.match(/^\/login\??(.*)$/);

  return (
    <div className="app">
      <header className="topbar">
        <a href="#/" className="brand">
          <img src="/favicon.svg" alt="" width={28} height={28} />
          RiftFit
        </a>
        <nav>
          <a href="https://github.com/GDoesCode/RiftFit/releases/latest">Download</a>
          <a href="https://discord.gg/YH7PfEc5Ku">Discord</a>
          <Account route={route} />
        </nav>
      </header>
      <main>
        {login ? <Login query={login[1]} /> : profile ? <Profile puuid={decodeURIComponent(profile[1])} /> : <Home />}
      </main>
      <footer className="footer">
        RiftFit isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone
        officially involved in producing or managing Riot Games properties.
      </footer>
    </div>
  );
}
