import { ExternalLink, Film, History, Play } from "lucide-react";
import { ErrorText, Loading } from "@/components/Status";
import { Button } from "@/components/ui/button";
import { HLTV_URL } from "@/lib/api";
import { useMatchVODs } from "@/lib/queries";
import type { Match } from "@/lib/types";

interface MatchRowProps {
  match: Match;
  seenBefore: boolean;
  mapsShown: number;
  onRevealMap: () => void;
}

export function MatchRow({ match, seenBefore, mapsShown, onRevealMap }: MatchRowProps) {
  return (
    <li className="grid gap-4 py-5 sm:grid-cols-[1fr_15rem] sm:gap-6">
      <div className="min-w-0">
        <p className="condensed text-2xl leading-tight font-semibold">
          {match.team1} <span className="text-lg font-normal text-haze">vs</span> {match.team2}
        </p>
        <p className="mt-1 flex flex-wrap items-center gap-2 text-sm text-haze">
          {match.eventName}
          {match.type && (
            <span className="rounded border px-1.5 text-xs leading-5 text-chalk capitalize">{match.type}</span>
          )}
        </p>
        <div className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-sm text-haze">
          {seenBefore && (
            <span className="inline-flex items-center gap-1.5">
              <History className="size-3.5" aria-hidden />
              Seen before
            </span>
          )}
          <a
            href={HLTV_URL + match.url}
            target="_blank"
            rel="noopener noreferrer"
            className="inline-flex items-center gap-1.5 underline-offset-2 hover:text-chalk hover:underline"
          >
            HLTV match page (shows the result)
            <ExternalLink className="size-3.5" aria-hidden />
          </a>
        </div>
      </div>

      <MapReveal match={match} shown={mapsShown} onReveal={onRevealMap} />
    </li>
  );
}

/**
 * Reveals a match's map VODs one at a time. The button looks the same
 * however many maps are left, so it never hints at how long the series
 * went.
 */
function MapReveal({ match, shown, onReveal }: { match: Match; shown: number; onReveal: () => void }) {
  const vods = useMatchVODs(match, shown > 0);
  const list = vods.data ?? [];
  const noVODs = vods.isSuccess && list.length === 0;
  const exhausted = list.length > 0 && shown > list.length;

  const click = () => {
    // Nothing to reveal yet: ask HLTV again instead.
    if (vods.isError || noVODs) {
      void vods.refetch();
      return;
    }
    if (!exhausted) onReveal();
  };

  return (
    <div className="flex flex-col items-start gap-3 sm:border-l sm:pl-6">
      {shown > 0 && list.length > 0 && (
        <ol className="flex flex-col gap-1.5">
          {list.slice(0, shown).map((vod) => (
            <li key={vod.url + vod.title}>
              <a
                href={vod.url}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex items-center gap-2 underline-offset-2 hover:text-sand hover:underline"
              >
                <Play className="size-3.5 shrink-0 fill-current text-sand" aria-hidden />
                {vod.title}
              </a>
            </li>
          ))}
        </ol>
      )}

      {vods.isFetching ? (
        <Loading className="text-sm">Loading VODs…</Loading>
      ) : vods.isError ? (
        <ErrorText className="text-sm">Couldn't load VODs from HLTV.</ErrorText>
      ) : noVODs ? (
        <p className="text-sm text-haze">No VODs on HLTV yet.</p>
      ) : exhausted ? (
        <p className="text-sm text-haze">No more maps.</p>
      ) : null}

      <Button
        variant="outline"
        size="sm"
        onClick={click}
        disabled={vods.isFetching}
        className="border-sand/50 bg-transparent text-sand hover:bg-sand/10 hover:text-sand"
      >
        <Film aria-hidden />
        Reveal next map
      </Button>
    </div>
  );
}
