---
name: "Card image CDN"
description: "Card images live in R2 behind img.intothefray.xyz, filled from the user's machine by the private intothefray-img repo"
type: project
---

# Card image CDN

- Storage: Cloudflare R2 bucket `intothefray-img`, custom domain
  `img.intothefray.xyz` (r2.dev stays off). Keys are content-addressed,
  `cards/<lang>/<code>.<sha256 hex[:12]>.avif`, uploaded with
  `Cache-Control: public, max-age=31536000, immutable` and never deleted,
  so every past commit's URLs keep working. Backs and the first player
  token have fixed keys, `assets/<name>.avif`; a corrected asset gets a
  new name (`assets/first-player-v2.avif`), never an overwrite.
- Automation: the private repository `alexandreroman/intothefray-img`
  (`~/Projects/personal/infra/intothefray-img`), run from the user's
  machine with `make publish`; no CI job. It reads
  `packs/images/sources.json` (written by packgen), fetches, converts to
  sRGB, turns landscape faces stored portrait, caps the short edge at
  600 px, encodes AVIF, uploads the missing keys and writes
  `packs/images/manifest.json` in the app repo; packgen builds
  `packs/dist` from that manifest. The R2 token lives in its local `.env`.
- Sources: English is Cerebro, then OCTGN EN, then the source record's
  image (marvelcdb, or mc4db for fallback cards). A record URL
  `<archive>.zip#<member>` names a member of a zip archive, downloaded
  once and cached like any other source. French is OCTGN FR,
  then the mc4db French scan of the face's record (`recordFr` in
  `sources.json`, watermarked with a semi-transparent logo) for faces the
  OCTGN FR packs lack (Elektra, Iron Fist, Shadowland); a face without
  either falls back to English. OCTGN packs
  are the official `.o8c` archives (`NNN` below 997, no "FM") of the EN
  and FR Google Drive folders of the OCTGN plugin; card images are named
  by the card's `octgn_id`, which marvelcdb and mc4db records carry.
- The pipeline forces the orientation the face declares: a portrait image
  of a landscape face is turned a quarter, whatever it shows. That is
  right for schemes, stored on their side, and wrong for a scan with
  another layout than the official card, such as Archangel's French one
  (`42001c`), published lying on its side. The size of a published image
  therefore proves nothing about its orientation: judge by looking at it.
  Such a face takes the `englishImage` override (see
  [[reference_card_sources]]); its turned French image stays in the
  manifest and the bucket, unused by `packs/dist`.
- Format: AVIF only.
- Single origin: the app loads every image (card faces, localized faces,
  scenario images, backs, first player token) from
  `https://img.intothefray.xyz` only. A CDN image that fails stays
  missing; the browser never requests Cerebro, marvelcdb or mc4db.

**Why:** the OCTGN French scans come only in archives, which no page can
hotlink, and one host with immutable, optimized images cuts the preload weight
several times over. One origin of immutable, never-deleted objects keeps
players' browsers free of third-party requests. A separate private repo keeps
the credentials and the download-heavy pipeline out of the public app and its
CI.

**How to apply:** new or corrected cards need `make publish` in
intothefray-img, then a commit of the app diff (release and rollback in
[[project_deployment]]); a missing image is fixed the same way, never by
a client fallback. `TestEmbeddedImagesOnCDN` in `packs/packs_test.go`
fails on any non-CDN image URL in the embedded catalog. See
[[project_constraints]], [[reference_card_sources]].
