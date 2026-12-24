import type { Meta, StoryObj } from "@storybook/react-vite";
import type { ReactNode } from "react";
import {
  Button,
  Face,
  Icon,
  Logo,
  Sheet,
  SidebarGroup,
  SidebarItem,
  type Hue,
  type IconName,
} from "../ui";

// Proposals for Read as a place to enjoy (OpenSpec change calm-reading). Read today is arranged as a mail program: seven
// counts of what is unread are in view at once, the widest column of the first page explains how the five were chosen,
// an article is read in a third of the window, episodes are lost among the articles, and what was kept never comes back
// unless it is searched for. A person comes to read, find again, listen, note and discover, not to empty a list.
//
// Three first pages to choose from: A "La soglia", a page that begins and ends; B "Il tavolo", today's two columns with
// the first article already open; C "Il momento", a small choice for the time one has. Then what all three share:
// reading with nothing around, Listen, a memory that gives back, and Explore, where everything else is.
// Shots: `FULL=1 make proposal-shots NAME=calm`.
const meta: Meta = { title: "Proposals/calm", parameters: { layout: "fullscreen" } };
export default meta;

type Piece = {
  source: string;
  hue: Hue;
  title: string;
  lead: string;
  time: string;
  scene?: Scene;
  sound?: boolean;
};

const bread: Piece = {
  source: "Cucina lenta",
  hue: "orange",
  title: "Un pane che ti aspetta",
  lead: "Quasi tutte le ricette del pane sono scritte per chi resta a casa. Questa è per chi torna tardi: l’impasto riposa in frigo un giorno, o tre, e l’unica cosa che cambia è il sapore.",
  time: "6 min",
  scene: "loaf",
};
const crows: Piece = {
  source: "Lettera dal campo",
  hue: "violet",
  title: "L’uccello che ha imparato a usare il semaforo",
  lead: "I corvi di un incrocio lasciano cadere le noci quando è rosso, e le raccolgono al rosso dopo.",
  time: "9 min",
  scene: "birds",
};
const heat: Piece = {
  source: "La casa tiepida",
  hue: "red",
  title: "Tre inverni con una pompa di calore in una casa del 1931",
  lead: "Tutti dicevano che non ce l’avrebbe fatta. Tre inverni dopo abbiamo i numeri.",
  time: "11 min",
  scene: "house",
};
const file: Piece = {
  source: "Sistemi semplici",
  hue: "blue",
  title: "Il database che sta in un solo file",
  lead: "Da quattro anni tutto il nostro prodotto vive in un file. Non ha mai avuto bisogno di una riunione.",
  time: "4 min",
};
const tide: Piece = {
  source: "Radio Bassa Marea",
  hue: "teal",
  title: "Il guardiano del faro che scriveva il tempo",
  lead: "Per trentun anni ha annotato il vento, tre volte al giorno.",
  time: "28 min",
  scene: "sea",
  sound: true,
};
const five = [bread, crows, heat, file, tide];

type Scene = "loaf" | "birds" | "house" | "sea";

/** Stands for the article's own picture, which the app takes from its text. An article without one has only its words. */
function Picture({ scene, hue, className = "" }: { scene: Scene; hue: Hue; className?: string }) {
  const solid = "var(--hue-solid)";
  const text = "var(--hue-text)";
  return (
    <svg
      aria-hidden="true"
      data-hue={hue}
      viewBox="0 0 400 300"
      preserveAspectRatio="xMidYMid slice"
      className={`block bg-hue-soft ${className}`}
    >
      {scene === "loaf" && (
        <>
          <rect y="205" width="400" height="95" fill={solid} opacity=".28" />
          <circle cx="315" cy="72" r="34" fill={solid} opacity=".3" />
          <path
            d="M82 214c-8-62 48-104 118-104s126 42 118 104c-2 16-234 16-236 0Z"
            fill={solid}
            opacity=".85"
          />
          <g fill="none" stroke="var(--hue-soft)" strokeWidth="7" strokeLinecap="round">
            <path d="M142 176c4-22 14-36 28-44M192 176c4-24 14-40 28-50M242 178c4-20 12-34 24-42" />
          </g>
        </>
      )}
      {scene === "birds" && (
        <>
          <circle cx="292" cy="104" r="50" fill={solid} opacity=".3" />
          <g stroke={text} strokeWidth="2.5" opacity=".6">
            <path d="M0 196q200 34 400-6M0 226q200 34 400-6" fill="none" />
          </g>
          <g fill={text}>
            <path d="M96 203c-3-24 12-42 34-42 7-12 24-11 28 1l13 4-13 5c-2 22-18 34-38 34l-28 16Z" />
            <path d="M206 210c-3-20 10-35 28-35 6-10 20-9 24 1l11 3-11 4c-2 18-15 29-32 29l-24 13Z" />
          </g>
        </>
      )}
      {scene === "house" && (
        <>
          <path d="M0 238q100-28 200-10t200-8v80H0Z" fill={solid} opacity=".28" />
          <path d="M118 140 200 78l82 62v98H118Z" fill={solid} opacity=".8" />
          <path
            d="M100 148 200 70l100 78"
            fill="none"
            stroke={text}
            strokeWidth="9"
            strokeLinejoin="round"
          />
          <g fill="var(--hue-soft)">
            <path d="M146 158h34v32h-34zM220 158h34v32h-34z" />
          </g>
          <path
            d="M252 78c-8-16 12-20 4-38"
            fill="none"
            stroke={text}
            strokeWidth="5"
            strokeLinecap="round"
            opacity=".5"
          />
        </>
      )}
      {scene === "sea" && (
        <>
          <path d="M214 92 400 40v92Z" fill={solid} opacity=".25" />
          <path d="M184 226 194 96h26l10 130Z" fill={solid} opacity=".85" />
          <path d="M190 74h34v24h-34zM186 70l21-20 21 20Z" fill={text} />
          <path d="M0 220q50-14 100 0t100 0 100 0 100 0v80H0Z" fill={solid} opacity=".5" />
          <path d="M0 250q50-14 100 0t100 0 100 0 100 0v50H0Z" fill={solid} opacity=".6" />
        </>
      )}
    </svg>
  );
}

/** Where it is from and how long it takes: all a card says besides its title. */
function From({ of, className = "" }: { of: Piece; className?: string }) {
  return (
    <p className={`flex items-center gap-2 text-meta text-muted ${className}`}>
      {of.sound && <Icon name="headphones" size="xs" />}
      <span className="truncate">{of.source}</span>
      <span aria-hidden="true">·</span>
      <span className="shrink-0">{of.time}</span>
    </p>
  );
}

type Place = "today" | "listen" | "later" | "memory" | "explore";
const places: { id: Place; icon: IconName; label: string }[] = [
  { id: "today", icon: "sun", label: "Oggi" },
  { id: "listen", icon: "headphones", label: "Ascolta" },
  { id: "later", icon: "clock", label: "Più tardi" },
  { id: "memory", icon: "library", label: "Memoria" },
  { id: "explore", icon: "newspaper", label: "Esplora" },
];

/** The app around a page: five places and no counts on a computer, four and the search on a phone. What was in the
 * sidebar too has a home: the watchers, the folders and all the articles in Explore, the routes and the galaxy in Memory, the
 * statistics with the sources. */
function App({
  at,
  ground = false,
  children,
}: {
  at: Place;
  ground?: boolean;
  children: ReactNode;
}) {
  return (
    <div className="min-h-dvh bg-canvas lg:flex lg:h-dvh lg:min-h-0 lg:bg-sidebar">
      <aside className="hidden w-60 shrink-0 flex-col lg:flex">
        <div className="flex items-center gap-2 px-5 pt-5 pb-4">
          <Logo size={22} />
          <span className="font-semibold tracking-tight text-strong">OpenTodo Read</span>
        </div>
        <div className="flex-1 px-3">
          <nav aria-label="Luoghi" className="space-y-0.5">
            {places.map((p) => (
              <SidebarItem key={p.id} icon={p.icon} label={p.label} active={p.id === at} />
            ))}
            <SidebarItem icon="search" label="Cerca" />
          </nav>
          <SidebarGroup title="Fissati">
            <SidebarItem icon="eye" label="Via del Porto" tone="own" />
            <SidebarItem icon="folder" label="Casa" tone="own" />
            <SidebarItem icon="route" label="Una pompa di calore da noi?" tone="own" />
          </SidebarGroup>
        </div>
        <div className="flex items-center gap-2 px-5 pb-5 text-body text-default">
          <Face of={{ name: "Robin", email: "robin@example.com" }} />
          <span className="flex-1">Robin</span>
          <Icon name="settings" className="text-muted" />
        </div>
      </aside>
      <Sheet>
        <main
          className={`w-full overflow-y-auto pb-28 lg:pb-0 ${ground ? "bg-canvas" : "bg-surface"}`}
        >
          {children}
        </main>
      </Sheet>
      <div className="pointer-events-none fixed inset-x-0 bottom-0 flex items-center gap-3 px-4 pb-4 lg:hidden">
        <nav
          aria-label="Luoghi sul telefono"
          className="pointer-events-auto flex flex-1 rounded-full border border-soft bg-pop p-1 shadow-3"
        >
          {places
            .filter((p) => p.id !== "later")
            .map((p) => (
              <button
                key={p.id}
                type="button"
                aria-label={p.label}
                aria-current={p.id === at ? "page" : undefined}
                className={`grid h-12 flex-1 place-items-center rounded-full ${p.id === at ? "bg-raised text-accent shadow-2" : "text-muted"}`}
              >
                <Icon name={p.icon} size="md" />
              </button>
            ))}
        </nav>
        <button
          type="button"
          aria-label="Cerca"
          className="pointer-events-auto grid size-14 place-items-center rounded-full bg-accent text-on-accent shadow-3"
        >
          <Icon name="search" size="md" />
        </button>
      </div>
    </div>
  );
}

const page = "mx-auto w-full max-w-[62rem] px-5 pt-10 pb-16 lg:px-12 lg:pt-14";
const large =
  "font-serif text-[2rem] leading-[1.12] tracking-[-0.015em] text-strong lg:text-[2.75rem]";
const heading = "font-serif text-[1.375rem] leading-tight text-strong";

/** What was left halfway, one thing: the one line over the day's reading. */
function Resume() {
  return (
    <button
      type="button"
      className="flex w-full items-center gap-3 rounded-full border border-default bg-surface py-1.5 ps-1.5 pe-5 text-left lg:w-auto"
    >
      <span className="grid size-9 shrink-0 place-items-center rounded-full bg-accent-soft text-accent">
        <Icon name="play" size="sm" />
      </span>
      <span className="min-w-0 truncate text-body text-strong">Le case in cui siamo cresciuti</span>
      <span className="ms-auto shrink-0 text-meta text-muted">ancora 12 min</span>
    </button>
  );
}

/** Something the person marked once, given back. */
function GivenBack({ className = "" }: { className?: string }) {
  return (
    <figure className={`flex flex-col gap-5 ${className}`}>
      <blockquote className="max-w-[34ch] font-serif text-[1.5rem] leading-[1.35] text-strong lg:text-[1.875rem]">
        <span className="box-decoration-clone rounded-chip bg-highlight px-1 text-on-highlight">
          Sono una lettera alla persona che lo aprirà fra dieci anni, che di solito sei tu.
        </span>
      </blockquote>
      <figcaption className="text-body text-muted">
        L’hai sottolineato a marzo, in{" "}
        <span className="text-default">Elogio delle note a margine</span>
      </figcaption>
      <div className="-ms-2 flex gap-1">
        <Button variant="ghost">
          <Icon name="book-open" /> Rileggi
        </Button>
        <Button variant="ghost">
          <Icon name="rotate-cw" /> Un’altra
        </Button>
      </div>
    </figure>
  );
}

function Small({ of }: { of: Piece }) {
  return (
    <li>
      <button type="button" className="flex w-full cursor-pointer items-start gap-4 text-left">
        <span className="min-w-0 flex-1">
          <From of={of} />
          <span className="mt-1.5 block font-serif text-[1.25rem] leading-[1.25] text-strong">
            {of.title}
          </span>
        </span>
        {of.scene && (
          <Picture
            scene={of.scene}
            hue={of.hue}
            className="size-20 shrink-0 rounded-card lg:size-24"
          />
        )}
      </button>
    </li>
  );
}

/** A. A page that begins and ends: one article large, four beside it, one thing given back from the memory, one from
 * outside the usual, and then it is over. Nothing is counted and nothing is to be emptied. How the five were chosen is
 * one touch away, not on the page. */
export const ALaSoglia: StoryObj = {
  render: () => (
    <App at="today">
      <div className={page}>
        <header className="flex flex-col gap-6 lg:flex-row lg:items-end lg:justify-between">
          <div className="relative">
            <span className="absolute end-0 top-0 lg:hidden">
              <Face of={{ name: "Robin", email: "robin@example.com" }} />
            </span>
            <p className="text-body text-muted">Giovedì 24 dicembre</p>
            <h1 className={`mt-1 ${large}`}>Buongiorno, Robin</h1>
          </div>
          <Resume />
        </header>
        <article className="mt-10 grid gap-6 lg:mt-12 lg:grid-cols-[1.15fr_1fr] lg:items-center lg:gap-10">
          <Picture
            scene="loaf"
            hue="orange"
            className="aspect-16/9 w-full rounded-surface lg:aspect-4/3"
          />
          <div>
            <From of={bread} />
            <h2 className="mt-2 font-serif text-[1.75rem] leading-[1.15] tracking-[-0.01em] text-strong lg:text-[2.25rem]">
              {bread.title}
            </h2>
            <p className="mt-3 font-serif text-[1.0625rem] leading-[1.6] text-default">
              {bread.lead}
            </p>
            <div className="mt-5 flex gap-2">
              <Button variant="primary">Leggi</Button>
              <Button variant="ghost">
                <Icon name="headphones" /> Ascolta
              </Button>
            </div>
          </div>
        </article>
        <ul
          aria-label="Le altre di oggi"
          className="mt-12 grid gap-x-12 gap-y-8 border-t border-soft pt-10 lg:grid-cols-2"
        >
          {five.slice(1).map((p) => (
            <Small key={p.title} of={p} />
          ))}
        </ul>
        <section aria-label="Dalla tua memoria" className="mt-14 border-t border-soft pt-12">
          <GivenBack />
        </section>
        <footer className="mt-16 flex flex-col items-start gap-3 border-t border-soft pt-10 lg:flex-row lg:items-center lg:justify-between">
          <p className={heading}>Per oggi è tutto.</p>
          <div className="-ms-2 flex flex-wrap gap-1">
            <Button variant="ghost">Altre cinque</Button>
            <Button variant="ghost">Esplora il resto</Button>
            <Button variant="ghost">Perché queste?</Button>
          </div>
        </footer>
      </div>
    </App>
  ),
};

/** B. The smallest change: the list and the article stay side by side, the cards lose what is not needed to choose, and
 * the wide column opens on the first article instead of explaining the choice. */
export const BIlTavolo: StoryObj = {
  render: () => (
    <App at="today">
      <div className="lg:flex lg:h-full">
        <section
          aria-label="Le cinque di oggi"
          className="shrink-0 px-5 pt-10 lg:w-80 lg:border-e lg:border-soft lg:bg-canvas lg:px-4 lg:pt-8"
        >
          <h1 className="px-3 font-serif text-[1.75rem] leading-tight text-strong">Oggi</h1>
          <p className="px-3 text-body text-muted">Giovedì 24 dicembre</p>
          <ul className="mt-6 space-y-1">
            {five.map((p, i) => (
              <li
                key={p.title}
                className={`rounded-card p-3 ${i === 0 ? "lg:bg-surface lg:shadow-2" : ""}`}
              >
                <From of={p} />
                <p className="mt-1 font-serif text-[1.125rem] leading-[1.3] text-strong">
                  {p.title}
                </p>
              </li>
            ))}
          </ul>
        </section>
        <article className="hidden min-w-0 flex-1 overflow-y-auto lg:block">
          <Picture scene="loaf" hue="orange" className="h-64 w-full" />
          <div className="mx-auto max-w-[38rem] px-8 pt-8 pb-16">
            <From of={bread} />
            <h2 className="article-title mt-3 text-strong">{bread.title}</h2>
            <div className="article mt-8 text-default">
              <p>{bread.lead}</p>
              <p>
                Mescolalo la sera, piegalo due volte e dimenticalo. Quando hai un’ora, infornalo.
              </p>
            </div>
          </div>
        </article>
      </div>
    </App>
  ),
};

/** C. The time one has comes first, and the page is what fits in it: a coffee, an evening, a walk, or going back over
 * what was marked. */
export const CIlMomento: StoryObj = {
  render: () => {
    const moments: { icon: IconName; name: string; what: string; on?: boolean }[] = [
      { icon: "coffee", name: "Un caffè", what: "10 minuti", on: true },
      { icon: "moon", name: "Una sera", what: "letture lunghe" },
      { icon: "headphones", name: "Due passi", what: "da ascoltare" },
      { icon: "highlighter", name: "Un ripasso", what: "dalla memoria" },
    ];
    return (
      <App at="today">
        <div className={page}>
          <h1 className={large}>Che momento è?</h1>
          <div
            role="group"
            aria-label="Momenti"
            className="mt-8 grid grid-cols-2 gap-3 lg:grid-cols-4"
          >
            {moments.map((m) => (
              <button
                key={m.name}
                type="button"
                aria-pressed={!!m.on}
                className={`flex flex-col items-start gap-6 rounded-surface border p-4 text-left ${m.on ? "border-transparent bg-accent-soft text-on-accent-soft" : "border-default text-default"}`}
              >
                <Icon name={m.icon} size="md" />
                <span>
                  <span className="block font-serif text-[1.25rem] leading-tight">{m.name}</span>
                  <span className={`text-meta ${m.on ? "" : "text-muted"}`}>{m.what}</span>
                </span>
              </button>
            ))}
          </div>
          <ul aria-label="Per un caffè" className="mt-12 grid gap-10 lg:grid-cols-2">
            {[bread, file].map((p) => (
              <li key={p.title}>
                {p.scene && (
                  <Picture
                    scene={p.scene}
                    hue={p.hue}
                    className="mb-5 aspect-16/9 w-full rounded-surface"
                  />
                )}
                <From of={p} />
                <h2 className="mt-2 font-serif text-[1.625rem] leading-[1.2] text-strong">
                  {p.title}
                </h2>
                <p className="mt-2 font-serif text-[1.0625rem] leading-[1.6] text-default">
                  {p.lead}
                </p>
              </li>
            ))}
          </ul>
          <div className="-ms-2 mt-10">
            <Button variant="ghost">
              <Icon name="rotate-cw" /> Altre due
            </Button>
          </div>
        </div>
      </App>
    );
  },
};

function Tool({ icon, label }: { icon: IconName; label: string }) {
  return (
    <Button variant="ghost" className="ui-btn--icon max-lg:size-11" aria-label={label}>
      <Icon name={icon} />
    </Button>
  );
}

/** Shared: an article has the whole window. The list and the sidebar leave, four tools stay and fade while one reads,
 * and a note lies beside its sentence, as in the margin of a book (under it on a phone). The end offers what to do next, once. */
export const Leggere: StoryObj = {
  render: () => (
    <div className="min-h-dvh bg-surface">
      <div aria-hidden="true" className="fixed inset-x-0 top-0 h-0.5 bg-sunken">
        <div className="h-full w-2/3 bg-accent" />
      </div>
      <div className="flex items-center gap-1 px-3 pt-3 lg:px-5 lg:pt-5">
        <Tool icon="arrow-left" label="Indietro" />
        <span className="flex-1" />
        <Tool icon="headphones" label="Ascolta" />
        <Tool icon="bookmark" label="Conserva" />
        <Tool icon="a-large-small" label="Testo" />
        <Tool icon="ellipsis" label="Altro" />
      </div>
      <div className="mx-auto max-w-[38rem] px-5 pt-6 pb-16 lg:pt-10">
        <From of={crows} />
        <h1 className="article-title mt-3 text-strong">{crows.title}</h1>
        <Picture scene="birds" hue="violet" className="mt-8 aspect-16/9 w-full rounded-surface" />
        <div className="article relative mt-8 text-default">
          <p>
            {crows.lead} Per anni è stata una storia che si raccontava. Quest’autunno una classe di
            dodicenni si è seduta all’incrocio con i quaderni, e ha contato.
          </p>
          <p>
            In nove giorni l’hanno visto 214 volte. Hanno visto anche una cosa che nessuno aveva
            scritto:{" "}
            <mark data-mark="1">i giovani guardano i vecchi per settimane, prima di provare.</mark>
          </p>
          <aside className="flex gap-2 border-s-2 border-default ps-3 font-sans text-body text-default lg:absolute lg:start-[calc(100%+2rem)] lg:top-36 lg:w-52">
            <span>Come noi con il pane. Farlo vedere ad Anna.</span>
          </aside>
          <p>
            La maestra dice che il difficile non è stato contare. È stato mettersi d’accordo su che
            cosa vuol dire provare.
          </p>
        </div>
        <footer className="mt-14 border-t border-soft pt-8">
          <p className="text-meta text-muted">Poi, se vuoi</p>
          <ul className="mt-5">
            <Small of={heat} />
          </ul>
        </footer>
      </div>
    </div>
  ),
};

/** Shared: what can be heard has its own place. The episode left halfway first, then the new ones, then the day's
 * articles read aloud. */
export const Ascoltare: StoryObj = {
  render: () => {
    const row = (p: Piece) => (
      <li key={p.title} className="flex items-center gap-4 py-3">
        {p.scene ? (
          <Picture scene={p.scene} hue={p.hue} className="size-14 shrink-0 rounded-card" />
        ) : (
          <span
            data-hue={p.hue}
            className="grid size-14 shrink-0 place-items-center rounded-card bg-hue-soft text-hue"
          >
            <Icon name="book-open" />
          </span>
        )}
        <span className="min-w-0 flex-1">
          <span className="line-clamp-2 font-serif text-[1.125rem] leading-[1.3] text-strong">
            {p.title}
          </span>
          <span className="text-meta text-muted">
            {p.source} · {p.time}
          </span>
        </span>
        <Button className="ui-btn--icon size-11 rounded-full" aria-label={`Ascolta ${p.title}`}>
          <Icon name="play" />
        </Button>
      </li>
    );
    return (
      <App at="listen">
        <div className={page}>
          <h1 className={large}>Ascolta</h1>
          <section
            aria-label="Riprendi"
            className="mt-8 grid gap-6 rounded-surface bg-sunken p-4 lg:grid-cols-[16rem_1fr] lg:items-center lg:gap-8 lg:p-6"
          >
            <Picture
              scene="house"
              hue="cyan"
              className="aspect-square w-full rounded-card max-lg:aspect-16/9"
            />
            <div>
              <p className="text-meta text-muted">Stanze · ancora 12 min</p>
              <h2 className="mt-1 font-serif text-[1.75rem] leading-[1.15] text-strong">
                Le case in cui siamo cresciuti
              </h2>
              <p className="mt-3 max-w-[46ch] font-serif text-[1.0625rem] leading-[1.55] text-default">
                «…e quando sono tornata la cucina era piccolissima. Non era cambiata lei.»
              </p>
              <div aria-hidden="true" className="mt-6 h-1 rounded-full bg-stat-track">
                <div className="h-full w-3/5 rounded-full bg-accent" />
              </div>
              <div className="mt-4 flex items-center gap-2">
                <Button variant="primary" size="lg">
                  <Icon name="play" /> Riprendi
                </Button>
                <Button variant="ghost">
                  <Icon name="text-quote" /> Leggi cosa dicono
                </Button>
              </div>
            </div>
          </section>
          <div className="mt-12 grid gap-10 lg:grid-cols-2 lg:gap-14">
            <section>
              <h2 className={heading}>Nuovi episodi</h2>
              <ul className="mt-3 divide-y divide-(--ot-border-soft)">
                {[
                  tide,
                  {
                    ...crows,
                    title: "Una passeggiata con chi conta le rondini",
                    time: "41 min",
                    source: "Voci d’aria",
                  },
                ].map(row)}
              </ul>
            </section>
            <section>
              <h2 className={heading}>Le letture di oggi, a voce</h2>
              <ul className="mt-3 divide-y divide-(--ot-border-soft)">{[bread, file].map(row)}</ul>
            </section>
          </div>
        </div>
      </App>
    );
  },
};

/** Shared: the memory opens on what it gives back and on one question, not on a tree of folders. The categories are
 * shelves; one opens the list there is today. */
export const Ritrovare: StoryObj = {
  render: () => {
    const quotes = [
      {
        q: "Una copia di sicurezza è una promessa. Un ripristino è la prova.",
        from: "Le copie che hai già ripristinato",
        when: "agosto",
      },
      {
        q: "Una pompa di calore ama camminare piano tutto il giorno.",
        from: "Tre inverni con una pompa di calore",
        when: "novembre",
      },
      {
        q: "Quando tutto grida, nessuno ascolta.",
        from: "Un anno senza allarmi di notte",
        when: "ottobre",
      },
    ];
    const shelves: { name: string; hue: Hue; scene?: Scene; last: string }[] = [
      {
        name: "Casa",
        hue: "red",
        scene: "house",
        last: "Isola la soffitta prima di comprare qualsiasi cosa",
      },
      { name: "Cucina", hue: "orange", scene: "loaf", last: "Una pentola, tre cene" },
      { name: "Idee", hue: "violet", scene: "birds", last: "Elogio delle note a margine" },
    ];
    return (
      <App at="memory">
        <div className={page}>
          <h1 className={large}>Memoria</h1>
          <label className="mt-8 flex items-center gap-3 rounded-surface bg-sunken px-4 py-3.5">
            <Icon name="search" className="text-muted" />
            <input
              aria-label="Cerca nella memoria"
              placeholder="Quell’articolo sul pane in frigo…"
              className="min-w-0 flex-1 bg-transparent font-serif text-[1.125rem] text-strong outline-none placeholder:text-muted"
            />
          </label>
          <section aria-label="Le tue sottolineature" className="mt-12 grid gap-8 lg:grid-cols-3">
            {quotes.map((q) => (
              <figure
                key={q.q}
                className="flex flex-col justify-between gap-4 border-s-2 border-highlight ps-4"
              >
                <blockquote className="font-serif text-[1.25rem] leading-[1.4] text-strong">
                  {q.q}
                </blockquote>
                <figcaption className="text-meta text-muted">
                  {q.from} · {q.when}
                </figcaption>
              </figure>
            ))}
          </section>
          <section className="mt-14">
            <h2 className={heading}>Scaffali</h2>
            <ul className="mt-5 grid gap-6 lg:grid-cols-3">
              {shelves.map((s) => (
                <li key={s.name} className="max-lg:flex max-lg:items-center max-lg:gap-4">
                  {s.scene && (
                    <Picture
                      scene={s.scene}
                      hue={s.hue}
                      className="aspect-16/9 w-full rounded-card max-lg:aspect-square max-lg:w-20 max-lg:shrink-0"
                    />
                  )}
                  <div className="lg:mt-3">
                    <p className="text-title text-strong">{s.name}</p>
                    <p className="text-meta text-muted">Ultimo: {s.last}</p>
                  </div>
                </li>
              ))}
            </ul>
          </section>
          <section
            aria-label="Altri modi"
            className="mt-12 flex flex-wrap gap-2 border-t border-soft pt-8"
          >
            <Button>
              <Icon name="route" /> Rotte
            </Button>
            <Button>
              <Icon name="sparkles" /> Galassia
            </Button>
            <Button>
              <Icon name="highlighter" /> Tutte le note
            </Button>
          </section>
        </div>
      </App>
    );
  },
};

/** Shared: everything else, to wander in when one wants. A few from each folder, one from outside the usual, what is
 * talked about; the whole list and the sources are a touch away. */
export const Scoprire: StoryObj = {
  render: () => {
    const shelf = (name: string, list: Piece[]) => (
      <section key={name} className="mt-12">
        <h2 className={heading}>
          <button type="button" className="inline-flex cursor-pointer items-center gap-1">
            {name} <Icon name="chevron-right" size="sm" className="text-muted" />
          </button>
        </h2>
        <ul className="mt-5 grid gap-8 lg:grid-cols-2 lg:gap-x-12">
          {list.map((p) => (
            <Small key={p.title} of={p} />
          ))}
        </ul>
      </section>
    );
    return (
      <App at="explore">
        <div className={page}>
          <header className="flex flex-wrap items-center justify-between gap-4">
            <h1 className={large}>Esplora</h1>
            <div className="flex gap-1">
              <Button variant="ghost" className="lg:hidden">
                <Icon name="clock" /> Più tardi
              </Button>
              <Button variant="ghost">
                <Icon name="list" /> Tutti
              </Button>
              <Button variant="ghost">
                <Icon name="rss" /> Fonti
              </Button>
            </div>
          </header>
          <article className="mt-8 grid gap-6 rounded-surface bg-sunken p-4 lg:grid-cols-[1fr_1.2fr] lg:items-center lg:gap-8 lg:p-6">
            <Picture scene="sea" hue="teal" className="aspect-16/9 w-full rounded-card" />
            <div>
              <p className="text-meta text-muted">Fuori dal solito · Radio Bassa Marea</p>
              <h2 className="mt-2 font-serif text-[1.625rem] leading-[1.2] text-strong">
                {tide.title}
              </h2>
              <p className="mt-2 font-serif text-[1.0625rem] leading-[1.55] text-default">
                {tide.lead}
              </p>
            </div>
          </article>
          <div role="group" aria-label="Se ne parla" className="mt-8 flex flex-wrap gap-2">
            {["Via del Porto", "riscaldamento", "pane", "SQLite", "corvi"].map((t) => (
              <Button key={t} size="sm" className="rounded-full max-lg:min-h-11">
                {t}
              </Button>
            ))}
          </div>
          {shelf("Casa", [heat, bread])}
          {shelf("Curiosità", [
            crows,
            {
              ...tide,
              sound: false,
              scene: undefined,
              title: "Perché ricordiamo la fine di un libro e non il mezzo",
              source: "La vista lunga",
              time: "8 min",
            },
          ])}
        </div>
      </App>
    );
  },
};
