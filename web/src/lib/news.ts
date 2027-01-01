// The "What's new" entries the home screen shows: what changed for the players, newest first.

// Each entry's thumbnail, imported so that the build fingerprints it: a 224×168 capture of the app
// (twice the 112×84 it is shown at), cropped on one telling detail.
import frenchCards from '../assets/news/2026-10-20-french-cards.webp';
import severalDecks from '../assets/news/2026-10-29-several-decks.webp';
import redSkull from '../assets/news/2026-11-01-red-skull.webp';
import shareLink from '../assets/news/2026-11-03-share-link.webp';
import galaxysMostWanted from '../assets/news/2026-11-05-galaxys-most-wanted.webp';
import madTitansShadow from '../assets/news/2026-11-11-mad-titans-shadow.webp';
import elektraIronFist from '../assets/news/2026-12-02-elektra-iron-fist.webp';
import shadowland from '../assets/news/2026-12-04-shadowland.webp';
import sinisterMotives from '../assets/news/2026-12-04-sinister-motives.webp';
import onceAndFutureKang from '../assets/news/2026-12-04-the-once-and-future-kang.webp';
import theHood from '../assets/news/2026-12-05-the-hood.webp';
import frenchShadowland from '../assets/news/2026-12-21-french-shadowland.webp';
import mutantGenesis from '../assets/news/2026-12-21-mutant-genesis.webp';
import mojoMania from '../assets/news/2026-12-22-mojo-mania.webp';
import nextEvolution from '../assets/news/2026-12-22-next-evolution.webp';
import ageOfApocalypse from '../assets/news/2026-12-23-age-of-apocalypse.webp';
import agentsOfShield from '../assets/news/2026-12-31-agents-of-shield.webp';
import tricksterTakeover from '../assets/news/2027-01-01-trickster-takeover.webp';

/** One piece of news: a feature the players can use. */
export interface NewsEntry {
  /**
   * The day it came out, as YYYY-MM-DD, and a slug, as "2026-11-01-red-skull": ids sort as their
   * dates do, so an entry is unread when its id comes after the last one seen, whatever was
   * removed or added.
   */
  id: string;
  title: string;
  /** A sentence or two, for the players. */
  text: string;
  /** A small 4:3 illustration, shown beside the text. */
  image: { src: string; alt: string };
}

/** Every entry, newest first (news.test.ts checks it). */
export const NEWS: NewsEntry[] = [
  {
    id: '2027-01-01-trickster-takeover',
    title: 'The Trickster Takeover scenarios',
    text:
      'Resist the Enchantress before her Hypnotic Gaze turns into a trance no one can foresee, then shatter ' +
      "Loki's four avatars, one illusion after another, to bring down the God of Lies himself.",
    image: { src: tricksterTakeover, alt: 'The Enchantress villain card on the table' },
  },
  {
    id: '2026-12-31-agents-of-shield',
    title: 'The Agents of S.H.I.E.L.D. scenarios',
    text:
      'Uncover a conspiracy inside S.H.I.E.L.D.: outwit Black Widow, sneak past Batroc to free his captives, ' +
      "break the Inhumans out of M.O.D.O.K.'s cells, take on the Thunderbolts, then gather the evidence, hidden " +
      "anew each game, that unmasks Baron Zemo's mole.",
    image: { src: agentsOfShield, alt: 'The M.O.D.O.K. villain card on the table' },
  },
  {
    id: '2026-12-23-age-of-apocalypse',
    title: 'The Age of Apocalypse scenarios',
    text:
      'Step into a world Apocalypse rules: outlast Unus as his Gene Pool grows, face the Four Horsemen in an ' +
      'order that changes every game, follow Dark Beast from the Savage Land to the Moon, and take on Apocalypse ' +
      'twice, among his Prelates and as En Sabah Nur.',
    image: { src: ageOfApocalypse, alt: 'The Apocalypse villain card on the table' },
  },
  {
    id: '2026-12-22-next-evolution',
    title: 'The NeXt Evolution scenarios',
    text:
      'The Marauders are after Hope Summers: defend the Morlocks from one Marauder after another, chase down her ' +
      'captor, stand up to Juggernaut, stop Mister Sinister as he gains a new power set with each scheme, then ' +
      'face Stryfe.',
    image: { src: nextEvolution, alt: 'The Stryfe villain card on the table' },
  },
  {
    id: '2026-12-22-mojo-mania',
    title: 'The Mojo Mania scenarios',
    text:
      'Mojo puts you on the air: win over the crowd against MaGog, chase Spiral from show to show through her ' +
      'own Show deck, then survive the Wheel of Genres, which shuffles a set-aside modular set on top of the ' +
      'encounter deck.',
    image: { src: mojoMania, alt: 'The Mojo villain card on the table' },
  },
  {
    id: '2026-12-21-mutant-genesis',
    title: 'The Mutant Genesis scenarios',
    text:
      'The Brotherhood and the Sentinels hunt mutants: save Senator Kelly from Sabretooth, free the young mutants ' +
      'of Project Wideawake, shut down Master Mold, hold the mansion as villains attack one after another, then ' +
      'face Magneto on Asteroid M.',
    image: { src: mutantGenesis, alt: 'The Magneto villain card on the table' },
  },
  {
    id: '2026-12-21-french-shadowland',
    title: 'Elektra, Iron Fist and Shadowland in French',
    text:
      'Playing with French cards? Elektra, Iron Fist and the Shadowland scenarios now show their French names ' +
      'and images.',
    image: { src: frenchShadowland, alt: 'The Une Barricade Acérée main scheme in French' },
  },
  {
    id: '2026-12-05-the-hood',
    title: 'The Hood scenario',
    text:
      "The Hood rallies New York's underworld: pick seven modular sets, each waiting in its own set-aside pile, " +
      "and shuffle a random one into the encounter deck whenever the Hood's schemes call in more help.",
    image: { src: theHood, alt: 'The Hood villain card on the table' },
  },
  {
    id: '2026-12-04-the-once-and-future-kang',
    title: 'The Once and Future Kang scenario',
    text:
      'Kang the Conqueror comes for your timeline: beat him, then each of you faces your own Kang: Immortus, ' +
      'Iron Lad, Rama-Tut or Scarlet Centurion, before he returns for a final stand.',
    image: { src: onceAndFutureKang, alt: 'The Kang (The Conqueror) villain card on the table' },
  },
  {
    id: '2026-12-04-sinister-motives',
    title: 'The Sinister Motives scenarios',
    text:
      "Spider-Man's enemies take over New York: face Sandman, Venom and Mysterio, whose illusions slip " +
      'encounter cards into your deck, escape the Sinister Six, then stop Venom Goblin.',
    image: { src: sinisterMotives, alt: 'The Venom Goblin villain card on the table' },
  },
  {
    id: '2026-12-04-shadowland',
    title: 'The Shadowland scenarios',
    text:
      "The Hand rises in Hell's Kitchen: defeat its Dark Protégé in the night, find your way through the Shadow " +
      'Labyrinth and its traps, then face the demon Krahllak at the Heart of Shadow.',
    image: { src: shadowland, alt: 'The Krahllak villain card on the table' },
  },
  {
    id: '2026-12-02-elektra-iron-fist',
    title: 'Elektra and Iron Fist',
    text:
      'Two new heroes join the fray: load an Elektra or Iron Fist deck and play the deadly assassin ' +
      "or the living weapon of K'un-Lun, on your own or side by side.",
    image: { src: elektraIronFist, alt: 'The Elektra hero card on the table' },
  },
  {
    id: '2026-11-11-mad-titans-shadow',
    title: "The Mad Titan's Shadow scenarios",
    text:
      'Thanos wants the Infinity Stones: stop Ebony Maw, defend Avengers Tower against Proxima Midnight and ' +
      'Corvus Glaive, face the Mad Titan himself, then Hela and Loki.',
    image: { src: madTitansShadow, alt: 'The Thanos villain card on the table' },
  },
  {
    id: '2026-11-05-galaxys-most-wanted',
    title: "The Galaxy's Most Wanted scenarios",
    text:
      'The Guardians are wanted across the galaxy: fight the Brotherhood of Badoon, break into and out of the ' +
      "Collector's museum, then stop Nebula and Ronan the Accuser.",
    image: { src: galaxysMostWanted, alt: 'The Collector villain card on the table' },
  },
  {
    id: '2026-11-03-share-link',
    title: 'Share a game by link',
    text:
      'Invite friends by sending them the game link: click Copy in the lobby and paste it in a chat or a post, ' +
      'where it now shows a preview inviting them to join.',
    image: { src: shareLink, alt: "The lobby's invite link with its Copy button" },
  },
  {
    id: '2026-11-01-red-skull',
    title: 'Rise of the Red Skull scenarios',
    text:
      'Take on Crossbones, Absorbing Man, Taskmaster, Zola and Red Skull, in Standard or Expert. ' +
      'Crossbones brings his Experimental Weapons, and Red Skull his own deck of side schemes.',
    image: { src: redSkull, alt: 'The Red Skull villain card on the table' },
  },
  {
    id: '2026-10-29-several-decks',
    title: 'Up to four heroes for one player',
    text:
      'Load several decks and play up to four heroes on your own, or share the table with friends. ' +
      'The hero selector, bottom left, switches between your heroes and their hands.',
    image: {
      src: severalDecks,
      alt: 'The hero selector with three hero avatars, She-Hulk selected',
    },
  },
  {
    id: '2026-10-20-french-cards',
    title: 'French cards',
    text: 'Prefer your cards in French? Choose French in Options to see French card names and images.',
    image: { src: frenchCards, alt: "The Absorbing Man villain card in French: L'Homme Absorbant" },
  },
];

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/**
 * A YYYY-MM-DD date as "1 Nov 2026". Spelled out by hand rather than with Intl, whose month
 * abbreviations vary between browsers and locales: every player reads the same date.
 */
export function formatNewsDate(date: string): string {
  const [year = '', month = '', day = ''] = date.split('-');
  return `${Number(day)} ${MONTHS[Number(month) - 1] ?? ''} ${year}`;
}
