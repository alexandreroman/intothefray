---
name: "Product constraints"
description: "Anti-cheat views, card images served by img.intothefray.xyz, no persistence, pack scope, accepted limits"
type: project
---

# Product constraints

- Anti-cheat: the server sends each viewer only what they may see (no
  other hands, deck order, face-down cards). Card ids are opaque and
  never let a viewer follow a card out of sight: a card gets a new id
  (`Action.Renames`; `renamedOnTheWay`, `hiddenByCovering` in
  internal/game) when it goes onto a deck, unless it lands as the shown
  top card of a face-up side deck, and when it goes into a hand out of a
  hand or face down off the table, and when an encounter card is played
  face down out of a hand or a revealed card is turned face down. So do
  the tucked cards that drop under a deck, those under a covered revealed
  card included, and a revealed card covered by a card put on top (see
  [[project_deck_reveal]]). The new ids of one action or group are
  distinct. A card in a hand or a pile carries no table position (x, y and
  z are 0, `resetCard` in internal/game), so its last spot cannot follow
  it out of sight.
- Card images (faces, localized faces, backs, first player token) are
  stored in a Cloudflare R2 bucket and served by
  `https://img.intothefray.xyz`, the only host of card imagery (see
  [[project_image_cdn]]); the app's own assets (icons, news thumbnails,
  table-theme art) ship with the SPA. The user accepts that this
  redistributes FFG/Marvel scans publicly.
- No accounts and no long-term persistence; a game with nobody connected
  expires after 24 hours; only the host can "End game".
- Card packs are additive data files and hold every pack's player cards;
  a scenario needs a hand-curated file, and the lobby lists the others as
  "Not supported yet".
- A lost token loses its seat, and the host role never transfers. The
  browser keeps the tokens (`itf-tokens`) of the 50 games stored last
  (`MAX_TOKENS` in `web/src/lib/prefs.ts`), a game stored again counting
  as the newest: a game expires, so older tokens only pile up.
- The backend runs on an OVH VPS at `api.intothefray.xyz` (see
  [[project_deployment]]); it stays portable.

**Why:** per-viewer views keep play fair between players; without
accounts or long-term storage there is nothing to run beyond a
short-lived sandbox game.

**How to apply:** check new features against these limits before
building.
