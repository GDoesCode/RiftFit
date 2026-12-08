// Riot match-v5 queueId -> a short label. Source: Riot's queues.json.
const QUEUES: Record<number, string> = {
  0: "Custom",
  400: "Normal Draft",
  420: "Ranked Solo/Duo",
  430: "Normal Blind",
  440: "Ranked Flex",
  450: "ARAM",
  480: "Swiftplay",
  490: "Quickplay",
  700: "Clash",
  720: "ARAM Clash",
  830: "Co-op vs AI",
  840: "Co-op vs AI",
  850: "Co-op vs AI",
  870: "Co-op vs AI",
  880: "Co-op vs AI",
  890: "Co-op vs AI",
  900: "ARURF",
  1020: "One for All",
  1300: "Nexus Blitz",
  1400: "Ultimate Spellbook",
  1700: "Arena",
  1710: "Arena",
  1900: "URF",
};

// Used when a newer queue isn't in the table yet.
const MODES: Record<string, string> = {
  CLASSIC: "Summoner's Rift",
  ARAM: "ARAM",
  URF: "URF",
  ONEFORALL: "One for All",
  NEXUSBLITZ: "Nexus Blitz",
  ULTBOOK: "Ultimate Spellbook",
  CHERRY: "Arena",
  CLASH: "Clash",
};

export function queueLabel(queueId: number | null, gameMode: string | null): string | null {
  if (queueId != null && QUEUES[queueId]) return QUEUES[queueId];
  if (gameMode && MODES[gameMode]) return MODES[gameMode];
  if (gameMode) return gameMode.charAt(0) + gameMode.slice(1).toLowerCase();
  return queueId != null ? `Queue ${queueId}` : null;
}

export const isRanked = (queueId: number | null) => queueId === 420 || queueId === 440;
