/** A team as returned by GET /v1/search. */
export interface Team {
  id: number;
  name: string;
  country?: string;
}

/** A finished match. Nothing in it gives away the result. */
export interface Match {
  id: number;
  team1: string;
  team2: string;
  eventName: string;
  /** HLTV's format label: "bo1", "bo3", or a map name. */
  type: string;
  /** The match page slug, e.g. "vitality-vs-g2-pgl-major-singapore-2026". */
  uri: string;
  /** The match page path on hltv.org. Opening it shows the result. */
  url: string;
}

/** The matches played on one day, as returned by GET /v1/team/{id}/matches. */
export interface MatchDay {
  /** Midnight UTC, as an ISO timestamp. */
  date: string;
  /** Oldest first. */
  matches: Match[];
}

/** The recording of one map, as returned by GET /v1/match/{id}. */
export interface VOD {
  title: string;
  url: string;
}
