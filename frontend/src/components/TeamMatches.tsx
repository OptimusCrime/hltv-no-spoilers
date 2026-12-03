import { Eye } from "lucide-react";
import { useMemo, useState } from "react";
import { MatchRow } from "@/components/MatchRow";
import { ErrorText, Loading } from "@/components/Status";
import { Button } from "@/components/ui/button";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useTeamMatches } from "@/lib/queries";
import { lastShownMatch, markShown } from "@/lib/storage";
import {
  formatDay,
  groupByDay,
  type Revealed,
  revealNext,
  STARTING_POINTS,
  type StartingPoint,
  toTimeline,
} from "@/lib/timeline";
import type { Team } from "@/lib/types";

/**
 * A team's matches, all hidden at first. The user picks a starting point
 * and reveals matches one at a time, moving forward in time.
 */
export function TeamMatches({ team }: { team: Team }) {
  const matches = useTeamMatches(team.id);
  const timeline = useMemo(() => toTimeline(matches.data ?? []), [matches.data]);

  // Read once, so matches revealed during this visit don't get marked as
  // seen before while the user is looking at them.
  const [seenUpTo] = useState(() => lastShownMatch(team.id));
  const [point, setPoint] = useState<StartingPoint>("two-weeks");
  const [revealed, setRevealed] = useState<Revealed>(null);
  const [caughtUp, setCaughtUp] = useState(false);
  // How many maps have been revealed per match ID. Kept here rather than in
  // each row so it survives changing the starting point.
  const [mapsShown, setMapsShown] = useState<Record<number, number>>({});

  if (matches.isPending) {
    return <Loading>Loading {team.name}'s matches from HLTV…</Loading>;
  }
  if (matches.isError) {
    return (
      <div className="flex flex-col items-start gap-3">
        <ErrorText>Couldn't load {team.name}'s matches from HLTV.</ErrorText>
        <Button variant="outline" onClick={() => matches.refetch()}>
          Try again
        </Button>
      </div>
    );
  }
  if (timeline.length === 0) {
    return <p className="text-haze">HLTV has no results for {team.name} yet.</p>;
  }

  const reveal = () => {
    const next = revealNext(revealed, timeline, point, Date.now());
    if (next === revealed || next === null) {
      setCaughtUp(true);
      return;
    }
    setRevealed(next);
    markShown(team.id, timeline[next.end - 1].id);
  };

  const changePoint = (value: string) => {
    // Radix sends "" when the active item is clicked again; keep it selected.
    if (!value) return;
    setPoint(value as StartingPoint);
    setRevealed(null);
    setCaughtUp(false);
  };

  const days = groupByDay(revealed ? timeline.slice(revealed.start, revealed.end) : []);
  const pointLabel = STARTING_POINTS.find((p) => p.value === point)?.label.toLowerCase();

  return (
    <div className="flex flex-col gap-8">
      <section aria-label="Reveal matches" className="flex flex-col gap-4">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
          <div className="flex flex-col gap-2">
            <span id="start-from" className="text-sm text-haze">
              Start from
            </span>
            <ToggleGroup
              type="single"
              variant="outline"
              value={point}
              onValueChange={changePoint}
              aria-labelledby="start-from"
              className="w-full sm:w-auto"
            >
              {STARTING_POINTS.map((p) => (
                <ToggleGroupItem
                  key={p.value}
                  value={p.value}
                  className="flex-1 px-3 data-[state=on]:bg-chalk data-[state=on]:text-night sm:flex-none"
                >
                  {p.label}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          </div>
          <Button size="lg" onClick={reveal} className="font-semibold">
            <Eye aria-hidden />
            Reveal next match
          </Button>
        </div>

        <p className="text-sm text-haze" aria-live="polite">
          {caughtUp
            ? `You're caught up. HLTV has no newer matches for ${team.name}.`
            : revealed === null
              ? `Matches are revealed oldest first, starting ${pointLabel}.`
              : null}
        </p>
      </section>

      {days.map((day) => (
        <section key={day.date} aria-labelledby={`day-${day.date}`}>
          <h2 id={`day-${day.date}`} className="condensed border-b pb-2 text-lg font-medium text-haze">
            {formatDay(day.date)}
          </h2>
          <ol className="divide-y">
            {day.matches.map((match) => (
              <MatchRow
                key={match.id}
                match={match}
                seenBefore={seenUpTo !== null && match.id <= seenUpTo}
                mapsShown={mapsShown[match.id] ?? 0}
                onRevealMap={() => setMapsShown((s) => ({ ...s, [match.id]: (s[match.id] ?? 0) + 1 }))}
              />
            ))}
          </ol>
        </section>
      ))}
    </div>
  );
}
