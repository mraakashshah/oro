// This in-memory fixture runs in a separate browser context. Only the harness supplies actor.
const members = new Set(["admin"]);
const otherWorkspace = new Set(["member"]);
const consumed = new Set();

function request({ actor, token, membership }) {
  if (token === "create") return actor === "admin" ? "created" : "denied";
  if (token === "read") return members.has(actor) ? "visible" : "denied";
  if (token === "expired") return "expired";
  if (!["fresh", "existing"].includes(token)) return "denied";
  if (consumed.has(token)) return "used";
  if (otherWorkspace.has(actor) && membership === "single") return "conflict";
  consumed.add(token);
  members.add(actor);
  return "joined";
}
