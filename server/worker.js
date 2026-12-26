import { DurableObject } from "cloudflare:workers";

// Keep in step with chatPhrases in game/online.go. Players can only send these, never free text.
const PHRASES = 8;
const ROOM = /^[a-z0-9_]{1,32}$/;
const QID = /^[a-z0-9:+x-]{1,40}$/;

const json = (body, status = 200) => Response.json(body, { status });
const cleanName = (n) => String(n ?? "").replace(/[^\p{L}\p{N} ]/gu, "").trim().slice(0, 16) || "Hero";

// Monday of the current week, used as the leaderboard key.
export const weekKey = (now) => {
  const d = new Date(now);
  d.setUTCDate(d.getUTCDate() - ((d.getUTCDay() + 6) % 7));
  return d.toISOString().slice(0, 10);
};

async function sha(text) {
  const hash = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
  return [...new Uint8Array(hash)].slice(0, 12).map((b) => b.toString(16).padStart(2, "0")).join("");
}

export class World extends DurableObject {
  constructor(ctx, env) {
    super(ctx, env);
    this.sql = ctx.storage.sql;
    this.sql.exec(`
      CREATE TABLE IF NOT EXISTS players (id TEXT PRIMARY KEY, name TEXT, room TEXT, seen INTEGER);
      CREATE TABLE IF NOT EXISTS says (n INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT, name TEXT, room TEXT, phrase INTEGER, at INTEGER);
      CREATE TABLE IF NOT EXISTS scores (week TEXT, id TEXT, name TEXT, score INTEGER, at INTEGER, PRIMARY KEY (week, id));
      CREATE TABLE IF NOT EXISTS answers (qid TEXT, id TEXT, choice INTEGER, PRIMARY KEY (qid, id));
      CREATE TABLE IF NOT EXISTS usage (key TEXT PRIMARY KEY, n INTEGER, at INTEGER);
    `);
  }

  // Counts one use of key and says whether it is still within max.
  allow(key, max, now) {
    const { n } = this.sql.exec(
      "INSERT INTO usage VALUES (?, 1, ?) ON CONFLICT(key) DO UPDATE SET n = n + 1 RETURNING n", key, now).one();
    return n <= max;
  }

  async fetch(request) {
    const { pathname, searchParams } = new URL(request.url);
    const now = Date.now();
    const ip = request.headers.get("CF-Connecting-IP") ?? "local";
    this.sql.exec("DELETE FROM usage WHERE at < ?", now - 2 * 86400_000);
    if (!this.allow(`ip:${ip}:${Math.floor(now / 60_000)}`, 90, now)) return json({ error: "slow down" }, 429);

    const secret = request.headers.get("X-Player") ?? "";
    if (secret.length < 16 || secret.length > 80) return json({ error: "no player" }, 401);
    const id = await sha(secret);

    let body = {};
    if (request.method === "POST") {
      const text = await request.text();
      if (text.length > 2000) return json({ error: "too big" }, 413);
      try { body = JSON.parse(text) ?? {}; } catch { return json({ error: "bad json" }, 400); }
    }
    const route = `${request.method} ${pathname}`;

    if (route === "POST /v1/beat") {
      if (!ROOM.test(body.room)) return json({ error: "bad room" }, 400);
      this.sql.exec("INSERT OR REPLACE INTO players VALUES (?, ?, ?, ?)", id, cleanName(body.name), body.room, now);
      this.sql.exec("DELETE FROM players WHERE seen < ?", now - 120_000);
      this.sql.exec("DELETE FROM says WHERE at < ?", now - 600_000);
      return json({
        week: weekKey(now),
        players: this.sql.exec("SELECT name, room FROM players WHERE id != ? ORDER BY seen DESC LIMIT 20", id).toArray(),
        messages: this.sql.exec("SELECT name, phrase FROM says WHERE room = ? ORDER BY n DESC LIMIT 6", body.room).toArray().reverse(),
      });
    }

    if (route === "POST /v1/say") {
      const p = body.phrase;
      if (!ROOM.test(body.room) || !Number.isInteger(p) || p < 0 || p >= PHRASES) return json({ error: "bad message" }, 400);
      if (!this.allow(`say:${id}:${Math.floor(now / 60_000)}`, 10, now)) return json({ error: "slow down" }, 429);
      this.sql.exec("INSERT INTO says (id, name, room, phrase, at) VALUES (?, ?, ?, ?, ?)", id, cleanName(body.name), body.room, p, now);
      return json({ ok: true });
    }

    if (route === "GET /v1/scores") return json({ week: weekKey(now), scores: this.top(weekKey(now)) });

    // ponytail: the client says when it answered right, so a modified client can inflate its score
    // (capped at 10 a minute). Grade on the server if the board ever matters.
    if (route === "POST /v1/score") {
      if (!this.allow(`score:${id}:${Math.floor(now / 60_000)}`, 10, now)) return json({ error: "slow down" }, 429);
      this.sql.exec(
        "INSERT INTO scores VALUES (?, ?, ?, 100, ?) ON CONFLICT(week, id) DO UPDATE SET score = score + 100, name = excluded.name, at = excluded.at",
        weekKey(now), id, cleanName(body.name), now);
      return json({ week: weekKey(now), scores: this.top(weekKey(now)) });
    }

    if (route === "POST /v1/answer") {
      if (!QID.test(body.qid) || ![0, 1, 2, 3].includes(body.choice)) return json({ error: "bad answer" }, 400);
      this.sql.exec("INSERT OR IGNORE INTO answers VALUES (?, ?, ?)", body.qid, id, body.choice);
      return json({ ok: true });
    }

    if (route === "GET /v1/audience") {
      const votes = [0, 0, 0, 0];
      for (const r of this.sql.exec("SELECT choice, COUNT(*) AS n FROM answers WHERE qid = ? GROUP BY choice", searchParams.get("qid") ?? "")) {
        votes[r.choice] = r.n;
      }
      return json({ votes });
    }

    if (route === "POST /v1/wise") {
      const question = String(body.question ?? "").trim().slice(0, 300);
      if (!question || !ROOM.test(body.room)) return json({ error: "bad question" }, 400);
      const day = Math.floor(now / 86400_000);
      if (!this.allow(`wise:${id}:${day}`, 30, now) || !this.allow(`wise:all:${day}`, 400, now)) {
        return json({ error: "The wise man is resting. Come back tomorrow." }, 429);
      }
      const out = await this.env.AI.run(this.env.MODEL, {
        max_tokens: 200,
        messages: [
          { role: "system", content:
            `You are a kind wise man in a fantasy text adventure played by children aged 6 to 12. The player is in "${body.room}". ` +
            "Answer in 2 or 3 short, simple sentences. Never discuss violence in the real world, adult themes or other unsuitable topics, " +
            "and never ask for or repeat personal details; gently turn back to the adventure instead. " +
            "Game facts, never invent others: the Sun Amulet comes from the Sphinx in the desert (buy a Water Skin first); " +
            "the Ice Crystal comes from the Frost Giant on the Frost Cliffs (buy a Fur Coat); both open the Dragon's mountain, reached from the desert, from level 4; " +
            "the Moon Pearl is in the Tide Caves by the Harbor; a Moon Charm is at the Moonwell; a Ruins Token is in the old ruins off the forest. " +
            (body.lang === "pt" ? "Reply in European Portuguese as spoken in Portugal, addressing the child as tu." : "Reply in English.") },
          { role: "user", content: question },
        ],
      });
      return json({ reply: String(out.response ?? "").trim() });
    }

    return json({ error: "not found" }, 404);
  }

  top(week) {
    return this.sql.exec("SELECT name, score FROM scores WHERE week = ? ORDER BY score DESC, at LIMIT 20", week).toArray();
  }
}

export default {
  fetch(request, env) {
    if (new URL(request.url).pathname === "/v1/health") return json({ ok: true });
    return env.WORLD.get(env.WORLD.idFromName("world")).fetch(request);
  },
};
