import { Search } from "lucide-react";
import { type FormEvent, useState } from "react";
import { ErrorText, Loading } from "@/components/Status";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { MIN_SEARCH_LENGTH, useTeamSearch } from "@/lib/queries";
import type { Team } from "@/lib/types";

/**
 * Searches HLTV for a team. Each search goes to HLTV, so it runs when the
 * form is submitted rather than on every keystroke.
 */
export function TeamSearch({ onSelect }: { onSelect: (team: Team) => void }) {
  const [input, setInput] = useState("");
  const [term, setTerm] = useState("");
  const [tooShort, setTooShort] = useState(false);
  const search = useTeamSearch(term);

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const value = input.trim();
    setTooShort(value.length < MIN_SEARCH_LENGTH);
    if (value.length >= MIN_SEARCH_LENGTH) setTerm(value);
  };

  return (
    <div className="flex flex-col gap-4">
      <form onSubmit={submit} className="flex gap-2">
        <Input
          value={input}
          onChange={(e) => {
            setInput(e.target.value);
            setTooShort(false);
          }}
          placeholder="Team name, like Vitality"
          aria-label="Team name"
          aria-invalid={tooShort || undefined}
          autoComplete="off"
          className="h-10"
        />
        <Button type="submit" size="lg" disabled={search.isFetching}>
          <Search aria-hidden />
          Search
        </Button>
      </form>

      {tooShort && <ErrorText>Type at least two characters.</ErrorText>}
      {!tooShort && term && <Results term={term} search={search} onSelect={onSelect} />}
    </div>
  );
}

function Results({
  term,
  search,
  onSelect,
}: {
  term: string;
  search: ReturnType<typeof useTeamSearch>;
  onSelect: (team: Team) => void;
}) {
  if (search.isPending) return <Loading>Searching HLTV…</Loading>;
  if (search.isError) return <ErrorText>Couldn't search HLTV. Try again in a moment.</ErrorText>;
  if (search.data.length === 0) return <p className="text-haze">No teams match “{term}”.</p>;

  return (
    <ul className="-mx-2 flex flex-col">
      {search.data.map((team) => (
        <li key={team.id}>
          <button
            type="button"
            onClick={() => onSelect(team)}
            className="flex w-full items-center gap-3 rounded-md px-2 py-2 text-left outline-none hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50"
          >
            <span className="condensed text-lg font-semibold">{team.name}</span>
            {team.country && <span className="ml-auto text-sm text-haze">{team.country}</span>}
          </button>
        </li>
      ))}
    </ul>
  );
}

/** A "Change team" button that opens team search in a dialog. */
export function ChangeTeamDialog({ onSelect }: { onSelect: (team: Team) => void }) {
  const [open, setOpen] = useState(false);

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button variant="outline" size="sm">
          Change team
        </Button>
      </DialogTrigger>
      <DialogContent className="top-[15%] translate-y-0 sm:max-w-md">
        <DialogHeader>
          <DialogTitle className="condensed text-2xl">Change team</DialogTitle>
          <DialogDescription>Search HLTV for the team you want to follow.</DialogDescription>
        </DialogHeader>
        <TeamSearch
          onSelect={(team) => {
            onSelect(team);
            setOpen(false);
          }}
        />
      </DialogContent>
    </Dialog>
  );
}
