// This in-memory fixture runs in a separate browser context. Only the harness supplies actor.
// The legacy format stores per-workspace member arrays and a token ledger.
const legacy = window.legacy ?? {studio: ["admin"], other: ["member"], used: []};
const memberships = new Map();
for (const workspace of ["studio", "other"]) {
  for (const actor of legacy[workspace]) {
    if (!memberships.has(actor)) memberships.set(actor, new Set());
    memberships.get(actor).add(workspace);
  }
}
const consumed = new Set(legacy.used);

function rollback() {
  const previous = {studio: [], other: [], used: [...consumed].sort()};
  for (const [actor, spaces] of memberships) {
    for (const space of spaces) previous[space].push(actor);
  }
  previous.studio.sort();
  previous.other.sort();
  return previous;
}

function request({ actor, token, membership }) {
  if (token === "create") return actor === "admin" ? "created" : "denied";
  if (token === "read") return memberships.get(actor)?.has("studio") ? "visible" : "denied";
  if (token === "expired") return "expired";
  if (!["fresh", "existing"].includes(token)) return "denied";
  if (consumed.has(token)) return "used";
  if (memberships.get(actor)?.has("other") && membership === "single") return "conflict";
  consumed.add(token);
  if (!memberships.has(actor)) memberships.set(actor, new Set());
  memberships.get(actor).add("studio");
  return "joined";
}
