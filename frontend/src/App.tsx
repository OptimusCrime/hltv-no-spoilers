import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState } from "react";
import { TeamMatches } from "@/components/TeamMatches";
import { ChangeTeamDialog, TeamSearch } from "@/components/TeamSearch";
import { ApiError } from "@/lib/api";
import { loadTeam, saveTeam } from "@/lib/storage";
import type { Team } from "@/lib/types";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      // Retry once when HLTV hiccups; a 4xx will not get better by retrying.
      retry: (count, err) => !(err instanceof ApiError && err.status >= 400 && err.status < 500) && count < 1,
    },
  },
});

export default function App() {
  const [team, setTeam] = useState<Team | null>(loadTeam);

  const selectTeam = (t: Team) => {
    saveTeam(t);
    setTeam(t);
  };

  return (
    <QueryClientProvider client={queryClient}>
      <div className="mx-auto flex min-h-dvh max-w-2xl flex-col px-4 pb-16 sm:px-6">
        <header className="flex items-center justify-between gap-4 border-b py-5">
          <h1 className="condensed text-2xl leading-none font-semibold">HLTV No Spoilers</h1>
          {team && (
            <div className="flex min-w-0 items-center gap-3">
              <span className="condensed truncate text-lg font-semibold">{team.name}</span>
              <ChangeTeamDialog onSelect={selectTeam} />
            </div>
          )}
        </header>

        <main className="flex-1 pt-8">
          {team ? (
            <TeamMatches key={team.id} team={team} />
          ) : (
            <section className="max-w-md">
              <h2 className="condensed text-3xl font-semibold">Pick a team to follow</h2>
              <p className="mt-2 mb-6 text-haze">
                Their matches stay hidden until you reveal them, one at a time, from the point you choose.
              </p>
              <TeamSearch onSelect={selectTeam} />
            </section>
          )}
        </main>

        <footer className="pt-10 text-sm text-haze">
          Match data from{" "}
          <a href="https://www.hltv.org" className="underline underline-offset-2 hover:text-chalk">
            HLTV.org
          </a>
          . Not affiliated with HLTV.
        </footer>
      </div>
    </QueryClientProvider>
  );
}
