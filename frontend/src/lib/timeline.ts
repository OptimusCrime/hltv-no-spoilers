import type { Match, MatchDay } from "./types";

export type StartingPoint = "one-week" | "two-weeks" | "one-month" | "way-back";

export const STARTING_POINTS: { value: StartingPoint; label: string }[] = [
  { value: "one-week", label: "1 week ago" },
  { value: "two-weeks", label: "2 weeks ago" },
  { value: "one-month", label: "1 month ago" },
  { value: "way-back", label: "Way back" },
];

const DAY_MS = 24 * 60 * 60 * 1000;

const DAYS_BACK: Record<Exclude<StartingPoint, "way-back">, number> = {
  "one-week": 7,
  "two-weeks": 14,
  "one-month": 30,
};

/** A match together with the day it was played on (YYYY-MM-DD). */
export interface TimelineMatch extends Match {
  date: string;
}

/**
 * Flattens the API's days (newest first, each oldest match first) into a
 * single list in the order the matches were played: oldest first.
 */
export function toTimeline(days: MatchDay[]): TimelineMatch[] {
  return days.toReversed().flatMap((day) => day.matches.map((m) => ({ ...m, date: day.date.slice(0, 10) })));
}

/**
 * Where in the timeline to start revealing.
 *
 * "Way back" starts at the oldest match. Otherwise it starts on the most
 * recent day at or before the cut-off, at that day's first match. If every
 * match is newer than the cut-off, it starts at the oldest one.
 */
export function startIndex(timeline: TimelineMatch[], point: StartingPoint, now: number): number {
  if (point === "way-back") return 0;

  const cutoff = now - DAYS_BACK[point] * DAY_MS;
  let i = timeline.findLastIndex((m) => Date.parse(m.date) <= cutoff);
  if (i < 0) return 0;
  while (i > 0 && timeline[i - 1].date === timeline[i].date) i--;
  return i;
}

/** The revealed stretch of the timeline: [start, end). Null before the first reveal. */
export type Revealed = { start: number; end: number } | null;

/**
 * Reveals one more match: the starting match on the first call, then the
 * next newer match each time. Returns the same object once there are no
 * more, so callers can tell nothing changed.
 */
export function revealNext(revealed: Revealed, timeline: TimelineMatch[], point: StartingPoint, now: number): Revealed {
  if (timeline.length === 0) return revealed;
  if (revealed === null) {
    const start = startIndex(timeline, point, now);
    return { start, end: start + 1 };
  }
  if (revealed.end >= timeline.length) return revealed;
  return { start: revealed.start, end: revealed.end + 1 };
}

export interface DayGroup {
  date: string;
  matches: TimelineMatch[];
}

/** Groups matches by day for display: newest day first, newest match first. */
export function groupByDay(matches: TimelineMatch[]): DayGroup[] {
  const groups: DayGroup[] = [];
  for (const m of matches.toReversed()) {
    const last = groups.at(-1);
    if (last?.date === m.date) last.matches.push(m);
    else groups.push({ date: m.date, matches: [m] });
  }
  return groups;
}

const dayFormat = new Intl.DateTimeFormat("en-GB", {
  weekday: "long",
  day: "numeric",
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});

/** "Wednesday 2 December 2026" for "2026-12-02". */
export function formatDay(date: string): string {
  return dayFormat.format(new Date(`${date}T00:00:00Z`)).replace(",", "");
}
