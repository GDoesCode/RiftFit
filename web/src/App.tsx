import { useEffect, useState } from "react";
import Home from "./pages/Home";
import Profile from "./pages/Profile";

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
  const route = useRoute();
  const profile = route.match(/^\/p\/(.+)$/);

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
        </nav>
      </header>
      <main>{profile ? <Profile puuid={decodeURIComponent(profile[1])} /> : <Home />}</main>
      <footer className="footer">
        RiftFit isn't endorsed by Riot Games and doesn't reflect the views or opinions of Riot Games or anyone
        officially involved in producing or managing Riot Games properties.
      </footer>
    </div>
  );
}
