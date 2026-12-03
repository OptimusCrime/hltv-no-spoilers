import { describe, expect, it } from "vitest";
import {
  formatDay,
  groupByDay,
  type Revealed,
  revealNext,
  startIndex,
  type TimelineMatch,
  toTimeline,
} from "./timeline";
import type { Match, MatchDay } from "./types";

const match = (id: number): Match => ({
  id,
  team1: "A",
  team2: "B",
  eventName: "Cup",
  type: "bo3",
  uri: `a-vs-b-${id}`,
  url: `/matches/${id}/a-vs-b-${id}`,
});

const day = (date: string, ...ids: number[]): MatchDay => ({ date: `${date}T00:00:00Z`, matches: ids.map(match) });

// As the API sends it: newest day first, each day oldest match first.
const days: MatchDay[] = [
  day("2026-12-01", 7),
  day("2026-11-25", 5, 6),
  day("2026-11-17", 3, 4),
  day("2026-11-01", 1, 2),
];

const now = Date.parse("2026-12-03T12:00:00Z");
const ids = (ms: TimelineMatch[]) => ms.map((m) => m.id);

describe("toTimeline", () => {
  it("lists matches oldest first, with their day", () => {
    const timeline = toTimeline(days);
    expect(ids(timeline)).toEqual([1, 2, 3, 4, 5, 6, 7]);
    expect(timeline[0].date).toBe("2026-11-01");
    expect(timeline[6].date).toBe("2026-12-01");
  });

  it("does not modify its input", () => {
    const copy = structuredClone(days);
    toTimeline(days);
    expect(days).toEqual(copy);
  });
});

describe("startIndex", () => {
  const timeline = toTimeline(days);

  it("starts way back at the oldest match", () => {
    expect(startIndex(timeline, "way-back", now)).toBe(0);
  });

  it("starts at the first match of the latest day on or before the cut-off", () => {
    // One week back is 26 November: the latest day before it is 25 November.
    expect(timeline[startIndex(timeline, "one-week", now)].id).toBe(5);
    // Two weeks back is 19 November: 17 November.
    expect(timeline[startIndex(timeline, "two-weeks", now)].id).toBe(3);
    // One month back is 3 November: 1 November.
    expect(timeline[startIndex(timeline, "one-month", now)].id).toBe(1);
  });

  it("counts a day on the cut-off date", () => {
    // Exactly one week after midnight on 25 November.
    const onCutoff = Date.parse("2026-12-02T00:00:00Z");
    expect(timeline[startIndex(timeline, "one-week", onCutoff)].id).toBe(5);
    expect(timeline[startIndex(timeline, "one-week", onCutoff - 1)].id).toBe(3);
  });

  it("starts at the oldest match when every match is newer than the cut-off", () => {
    expect(startIndex(toTimeline([day("2026-12-01", 1, 2)]), "one-month", now)).toBe(0);
  });
});

describe("revealNext", () => {
  const timeline = toTimeline(days);

  it("reveals the starting match first, then newer ones one by one", () => {
    let revealed: Revealed = null;
    revealed = revealNext(revealed, timeline, "two-weeks", now);
    expect(revealed).toEqual({ start: 2, end: 3 });
    revealed = revealNext(revealed, timeline, "two-weeks", now);
    expect(revealed).toEqual({ start: 2, end: 4 });
  });

  it("returns the same object when there is nothing newer", () => {
    const all = { start: 0, end: timeline.length };
    expect(revealNext(all, timeline, "way-back", now)).toBe(all);
  });

  it("does nothing on an empty timeline", () => {
    expect(revealNext(null, [], "way-back", now)).toBeNull();
  });
});

describe("groupByDay", () => {
  it("puts the newest day and the newest match first", () => {
    const timeline = toTimeline(days);
    const groups = groupByDay(timeline.slice(2, 6));
    expect(groups.map((g) => g.date)).toEqual(["2026-11-25", "2026-11-17"]);
    expect(groups.map((g) => ids(g.matches))).toEqual([
      [6, 5],
      [4, 3],
    ]);
  });
});

describe("formatDay", () => {
  it("formats in UTC whatever the local time zone", () => {
    expect(formatDay("2026-12-02")).toBe("Wednesday 2 December 2026");
  });
});
