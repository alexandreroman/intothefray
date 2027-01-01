---
name: "Card data sources"
description: "marvelcdb, Cerebro and mc4db public APIs used by the pack generator, and the image sources it lists for the CDN"
type: reference
---

# Card data sources

- marvelcdb public API: `https://marvelcdb.com/api/public/packs/`,
  `/api/public/cards/?encounter=1`, decks at `/api/public/decklist/{id}`
  and `/api/public/deck/{id}`, and `/api/public/card/{code}` (name and
  pack of a deck card the catalog lacks, for the import error); images
  at `https://marvelcdb.com{imagesrc}`.
  Card records carry `octgn_id`, the name of the card's images in the
  OCTGN image packs.
- Cerebro API: `https://cerebro-beta-bot.herokuapp.com/{cards,sets}`;
  images at
  `https://pub-d27e6715f4ba4529bc9d8fd13938a5a1.r2.dev/cerebro-cards/official/{Id}.jpg`.
- French names: `https://fr.marvelcdb.com/api/public/cards/?encounter=1`
  (`name`, `subname`, `card_set_name` in French, `real_name` in English)
  and `/api/public/packs/` (French pack names). Its images are the
  English ones.
- mc4db in French: `?locale=fr` (not `_locale`) on
  `/api/public/cards/?encounter=1`, `/api/public/packs/` and
  `/api/public/sets` gives French `name`/`subname` and pack and set
  names (`real_name`, `name_en` in English); card `card_set_name` stays
  mostly English. Official packs have `creator` `FFG`; official sets sit
  under `official`.
- cgbuilder (`https://mc.cgbuilder.fr`, French fan site, HTML only):
  `/cycle/` (pack names), `/liste_carte/{id}/` (cards of a pack, French
  names, encounter set ids), `/set_modulaire/` (modular set names). Its
  pack ids are not marvelcdb positions (Silk is 51 there, 52 at
  marvelcdb), so packgen joins its packs to marvelcdb by French card
  names. It lacks the encounter cards of Trickster Takeover and Fear No
  Evil. Precedence: see [[project_french_name_sources]].
- mc4db, a MarvelCDB fork run by Merlin at
  `https://mc4db.merlindumesnil.net`, is the fallback card source:
  marvelcdb is primary, and the generator adds the mc4db records of
  official cards (card `pack_creator` `FFG`) whose base code marvelcdb
  lacks, all faces of a card from one source. mc4db codes map to
  marvelcdb ones: pack by code, else by name (`fear_no_evil_by_ffg` is
  `fne`), else by code without `_by_ffg` (`thor_by_ffg` is `thor`); set
  codes without `_by_ffg`; their images are relative to the mc4db host.
  Packs list: `/api/public/packs/` (names and positions of the packs
  marvelcdb lacks). The report lists the records taken from mc4db per
  pack. Fear No Evil is the pack it completes (171 records); Shadowland
  comes from it whole (93 records). A pack marvelcdb lacks takes a
  position after every marvelcdb pack, in mc4db order: mc4db numbers
  packs its own way (Shadowland is 65 there, Iron Fist's marvelcdb
  position).
- mc4db also lends images: a marvelcdb record without `imagesrc` keeps
  its data and takes the image of the official mc4db record of exactly
  its code (absolute URL on the mc4db host), for packs marvelcdb lists
  without images. mc4db English images are `.webp`, about 300 px wide;
  intothefray-img decodes them (sharp) like any other source.
- An `image` override in `packs/curated/cards.json` (absolute https URL,
  face codes only) replaces a face's record image in `sources.json`.
  Elektra (63xxx) and Iron Fist (64xxx) use it: their 67 faces point at
  the scans of bluefireF5ran in the fan-made digital game repository
  `quincarter/marvel-champions-digital-game` (PR #1015, pinned commit
  `93daffc7`, `incoming/assets/card-art/bundles/cards/<code>.png`, WebP
  628×900 despite the extension), sharper than mc4db's and the record
  image behind Cerebro's. Spanish scans sit next to them
  (`card-art-locales/es`). Cerebro holds every Elektra and Iron Fist
  face; it files Elektra's Sai (63012, two printings) as `63012A`, which
  a `cerebro` override names.
- A `localizedSize` override in `packs/curated/cards.json` (face codes
  only, by language) gives the size of a localized scan whose layout
  differs from the official card. Archangel (`42001c`) uses it: the
  official card is a landscape double-size one (`dland`), as Cerebro has
  it, while OCTGN (EN and FR) and mc4db hold only a fan-made portrait
  layout ("MC Custom Content By: Elessar010"), `std` in French. No source
  has a French landscape scan: fr.marvelcdb serves the English image,
  cgbuilder has only the two other faces. The user prefers the French scan
  to the English card.
- Hand-written records (`packs/curated/records/<pack>.json`) describe
  official cards neither marvelcdb nor mc4db holds: the pack, its sets and
  each card's type, quantity, stage and faces, with an image URL template.
  A file may leave the template out when the OCTGN packs hold the scans:
  `octgn` overrides in `packs/curated/cards.json` then name each face's
  file. Rules cards, which the sources leave out, take the type `rules`.
  They join after the mc4db fallback, a card only while no source holds
  its base code (all faces from one source); a source record without an
  image borrows the hand-written face's image. The packgen report lists
  the records taken, the superseded ones to delete, and those kept only
  because a source record borrows their images. Only Shatter the Illusion
  needs one ([[project_trickster_takeover_scenarios]]). Card data of a
  hand-written record is read from scans, never copied from an AGPL fan
  repository.
- mc4db serves French scans (WebP, a semi-transparent logo watermarked
  in the card's centre) at the path of the English scan in the FR folder:
  `/bundles/cards/EN/<pack>/<code>.webp` becomes `/bundles/cards/FR/…`.
  The single-card API `/api/public/card/{code}?locale=fr` gives that
  path, while the card list keeps English paths even with `locale=fr`.
  packgen derives it from the card list, with no extra request, as the
  face's `recordFr` in `sources.json`, for every official mc4db record
  whose image sits in the EN folder (Fear No Evil onward);
  intothefray-img uses it only for faces the OCTGN FR packs lack
  (Elektra, Iron Fist, Shadowland). See [[project_image_cdn]].
- Cerebro is not a card-list source: packgen reads its card ids for
  images and its sets' recommended modular sets, nothing else. Its card
  ids are upper-case face codes (`65001A`); its pack and set ids are
  UUIDs, given per card under `Printings`.
- mc4db answers 429 to Go's default User-Agent; the generator sends
  `intothefray-packgen (+https://github.com/alexandreroman/intothefray)`.
- Cerebro has no French images.
- Every image the app loads comes from the image CDN (see
  [[project_image_cdn]]); the packs hold CDN URLs only, from
  `packs/images/manifest.json`.
- For each face, the generator lists the candidate image sources in
  `packs/images/sources.json` (`make sources`): the Cerebro image, the
  source record's image (marvelcdb, or mc4db for fallback cards and
  borrowed images, or the curated `image` override), the OCTGN file
  stem and whether the face is landscape. intothefray-img
  picks and publishes the images from it.
- OCTGN file stems: the OCTGN packs name an image after the face's
  `octgn_id`. When faces of one base code share an `octgn_id` (the faces
  of one card: 05001a/b, 12001a/b/c, 01097a/b), the first face takes the
  bare id and the others add their letter (`<id>.b`, `<id>.c`). Distinct
  cards sharing a number (01043a-d, 01144a-c, 47007a-c) each have their
  own `octgn_id`, and their stem is the bare id whatever their letter.
- marvelcdb gives the three Suggestion cards of Jessica Jones (61033a/b/c,
  distinct cards) one `octgn_id`, while the OCTGN packs give each its own
  id (the guid's tail is the card code: `…9a864661033b`, `…61033c`). The
  derived stems `<id>.b`/`<id>.c` match no OCTGN file, so `octgn`
  overrides in `packs/curated/cards.json` give 61033b and 61033c their
  real OCTGN stems; the same override fixes any face whose record carries
  a wrong OCTGN id. Photographic Reflexes (60040a/b/c) is the same case.
- The OCTGN FR pack 050 (Agents of S.H.I.E.L.D.) numbers its files in
  print order: A.I.M. Interference 50184b/c are `…050185`/`…050186`, and
  the evidence cards 50185-50193 are `…050187`-`…050195`, two past their
  marvelcdb ids. `octgn` overrides map them. A FR pack file matching no
  face, other than a reprint or a rules card, signals such a shift.
- marvelcdb links Heart of the Empire (45104a) to 45105b instead of its
  other side, The Towering Citadel (45104b). A `linked` override in
  `packs/curated/cards.json`, on a face code, gives the right face, so
  that packgen builds one two-sided card.
- marvelcdb names the M.O.D.O.K. set "M.O.D.O.K", without its last dot,
  while Cerebro joins its recommended sets by name. A `name` in
  `packs/curated/sets.json` gives a set its right English name.
- Reprint codes (marvelcdb `duplicate_of_code`, e.g. 61018 of 12031) are
  not faces of `sources.json`: they use the original card's images, and
  their files in the OCTGN packs match no face.
- Cerebro swaps the A/B images of some identities (Groot, Rocket and the
  X-Men wave: Colossus, Shadowcat, Cyclops, Phoenix, Wolverine, Storm,
  Gambit, Rogue): its `XXXXXA.jpg` shows the alter-ego. `cerebro`
  overrides in `packs/curated/cards.json` give each face the right image
  id in `sources.json`; marvelcdb and mc4db images are in the right order.
- Cerebro stores some landscape cards (hero side schemes, Bomb Scare, The
  Hood's main schemes) as portrait images, the card turned a quarter turn
  counter-clockwise. intothefray-img turns them a quarter clockwise, so
  every CDN image is in the card's own orientation and `CardFace.svelte`
  draws it as is.

**Why:** Cerebro is preferred for multi-face scheme and villain images
(some marvelcdb faces are swapped, e.g. `01097b.png` shows 1A); OCTGN FR
is the source of scans of the printed French cards. mc4db runs on a
small shared host paid for by its owner, so the packs never link to it.

**How to access:** plain HTTPS GET, no auth; the generator caches source
responses under `packs/.cache/` (`-refresh` ignores them). New or
corrected images go through `make publish` in intothefray-img.
