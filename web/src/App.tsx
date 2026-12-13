import { useEffect, useState } from "react";
import Home from "./pages/Home";
import Profile from "./pages/Profile";
import Login from "./pages/Login";
import SignIn from "./pages/SignIn";
import Account from "./pages/Account";
import { AuthProvider, signInHref, useAuth } from "./auth";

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

function AccountLink({ route }: { route: string }) {
  const { user, ready, signOut } = useAuth();
  if (!ready) return null;
  if (!user) return <a href={signInHref(/^\/(login|signin|account)/.test(route) ? "/" : route)}>Sign in</a>;
  return (
    <span className="account">
      {user.avatar_url && <img src={user.avatar_url} alt="" width={22} height={22} />}
      <a href="#/account">{user.display_name}</a>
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
  const signin = route.match(/^\/signin\??(.*)$/);
  const account = route.match(/^\/account\??(.*)$/);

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
          <AccountLink route={route} />
        </nav>
      </header>
      <main>
        {login ? (
          <Login query={login[1]} />
        ) : signin ? (
          <SignIn query={signin[1]} />
        ) : account ? (
          <Account query={account[1]} />
        ) : profile ? (
          <Profile puuid={decodeURIComponent(profile[1])} />
        ) : (
          <Home />
        )}
      </main>
      <footer className="footer">
        RiftFit isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone
        officially involved in producing or managing Riot Games properties.{" "}
        <a href="/privacy.html">Privacy policy</a>
      </footer>
    </div>
  );
}
