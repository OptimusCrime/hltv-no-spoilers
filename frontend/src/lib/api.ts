import type { Match, MatchDay, Team, VOD } from "./types";

// Development goes through the Vite proxy; production calls the API host.
const BASE = import.meta.env.VITE_API_BASE_URL ?? (import.meta.env.PROD ? "https://hltv.optimuscrime.net" : "");

export const HLTV_URL = "https://www.hltv.org";

export class ApiError extends Error {
  status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

async function get<T>(path: string): Promise<T> {
  let res: Response;
  try {
    res = await fetch(BASE + path);
  } catch {
    throw new ApiError(0, "Can't reach the server. Check your connection.");
  }
  if (!res.ok) {
    const body = (await res.json().catch(() => undefined)) as { error?: string } | undefined;
    throw new ApiError(res.status, body?.error ?? `Request failed (${res.status})`);
  }
  return (await res.json()) as T;
}

export const api = {
  searchTeams: (term: string) => get<Team[]>(`/v1/search?term=${encodeURIComponent(term)}`),
  teamMatches: (teamId: number) => get<MatchDay[]>(`/v1/team/${teamId}/matches`),
  matchVODs: (match: Pick<Match, "id" | "uri">) =>
    get<VOD[]>(`/v1/match/${match.id}?uri=${encodeURIComponent(match.uri)}`),
};
