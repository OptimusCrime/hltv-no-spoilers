import { useQuery } from "@tanstack/react-query";
import { api } from "./api";
import type { Match } from "./types";

export const MIN_SEARCH_LENGTH = 2;

export function useTeamSearch(term: string) {
  return useQuery({
    queryKey: ["search", term],
    queryFn: () => api.searchTeams(term),
    enabled: term.length >= MIN_SEARCH_LENGTH,
    staleTime: 5 * 60_000,
  });
}

export function useTeamMatches(teamId: number) {
  return useQuery({
    queryKey: ["matches", teamId],
    queryFn: () => api.teamMatches(teamId),
    // Never refresh behind the user's back: what is revealed is tracked by
    // position in this list, so it must not shift while they watch.
    staleTime: Number.POSITIVE_INFINITY,
  });
}

export function useMatchVODs(match: Match, enabled: boolean) {
  return useQuery({
    queryKey: ["vods", match.id],
    queryFn: () => api.matchVODs(match),
    enabled,
    staleTime: 10 * 60_000,
  });
}
