import type { Team } from "./types";

// The key names are kept from earlier versions so returning visitors keep
// their team and their "seen before" markers.
const TEAM_ID = "hltv-no-spoiler-team-id";
const TEAM_NAME = "hltv-no-spoiler-team-name";
const lastShownKey = (teamId: number) => `HLTV_LAST_SHOWN_${teamId}`;

// localStorage can throw (private browsing, storage disabled); the app
// still works without it, it just forgets between visits.
function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function write(key: string, value: string) {
  try {
    localStorage.setItem(key, value);
  } catch {
    // See read.
  }
}

export function loadTeam(): Team | null {
  const id = Number(read(TEAM_ID));
  const name = read(TEAM_NAME);
  if (!Number.isInteger(id) || id <= 0 || !name) return null;
  return { id, name };
}

export function saveTeam(team: Team) {
  write(TEAM_ID, String(team.id));
  write(TEAM_NAME, team.name);
}

/** The newest match ID ever revealed for the team, or null if none. */
export function lastShownMatch(teamId: number): number | null {
  const id = Number(read(lastShownKey(teamId)));
  return Number.isInteger(id) && id > 0 ? id : null;
}

/** Records that a match was revealed. Only ever moves the marker forward. */
export function markShown(teamId: number, matchId: number) {
  const last = lastShownMatch(teamId);
  if (last === null || matchId > last) write(lastShownKey(teamId), String(matchId));
}
