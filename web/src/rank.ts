// Turn tier + division + LP into one number so rank can be charted.
// Each division is 100 points. Master and above share one band and add LP on top.
const TIERS = ["IRON", "BRONZE", "SILVER", "GOLD", "PLATINUM", "EMERALD", "DIAMOND", "MASTER", "GRANDMASTER", "CHALLENGER"];
const DIVISIONS = ["IV", "III", "II", "I"];
const APEX_START = TIERS.indexOf("MASTER") * 400;

export function toLadder(tier: string, division: string, lp: number): number {
  const t = TIERS.indexOf(tier.toUpperCase());
  if (t < 0) return 0;
  if (t >= TIERS.indexOf("MASTER")) return APEX_START + lp;
  const d = Math.max(0, DIVISIONS.indexOf(division.toUpperCase()));
  return t * 400 + d * 100 + Math.min(lp, 99);
}

export function fromLadder(value: number): { tier: string; division: string; lp: number } {
  if (value >= APEX_START) return { tier: "MASTER", division: "I", lp: value - APEX_START };
  const t = Math.floor(value / 400);
  const d = Math.floor((value % 400) / 100);
  return { tier: TIERS[t], division: DIVISIONS[d], lp: value % 100 };
}

export function ladderLabel(value: number): string {
  const r = fromLadder(value);
  if (value >= APEX_START) return `Master+ ${r.lp} LP`;
  return `${titleCase(r.tier)} ${r.division}`;
}

export function rankText(tier: string, division: string, lp: number): string {
  const apex = TIERS.indexOf(tier.toUpperCase()) >= TIERS.indexOf("MASTER");
  return `${titleCase(tier)}${apex ? "" : " " + division} · ${lp} LP`;
}

export function titleCase(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1).toLowerCase();
}

export const QUEUE_LABELS: Record<string, string> = {
  RANKED_SOLO_5x5: "Solo/Duo",
  RANKED_FLEX_SR: "Flex",
};
