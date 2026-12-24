/*
 * Installs every plugin of this checkout's marketplace into a temporary
 * CODEX_HOME and compares what Codex lists with the SKILL.md files under
 * plugins/. It needs `codex` on PATH and no login, and it leaves the
 * caller's own Codex configuration alone. `just plugin-codex` runs it.
 */
import { afterAll, beforeAll, expect, test } from "bun:test";
import { mkdtempSync, readFileSync, realpathSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

interface Skill {
  name: string;
  description: string;
  path: string;
}

const REPO = resolve(import.meta.dir, "../..");
const TIMEOUT_MS = 60_000;

const marketplace = JSON.parse(
  readFileSync(join(REPO, ".claude-plugin/marketplace.json"), "utf8"),
) as { name: string; plugins: { name: string; source: string }[] };

let home = "";
const env = () => ({ ...process.env, CODEX_HOME: home });

function codex(...args: string[]): string {
  const run = Bun.spawnSync(["codex", ...args], { cwd: home, env: env() });
  if (run.exitCode !== 0) {
    throw new Error(`codex ${args.join(" ")}: ${run.stderr.toString()}`);
  }
  return run.stdout.toString();
}

/** What `skills/list` reports for the plugins installed in `home`. */
async function listSkills(): Promise<{ skills: Skill[]; errors: unknown[] }> {
  const proc = Bun.spawn(["codex", "app-server"], {
    cwd: home,
    env: env(),
    stdin: "pipe",
    stdout: "pipe",
    stderr: "ignore",
  });
  const send = (message: object) => {
    proc.stdin.write(`${JSON.stringify(message)}\n`);
    proc.stdin.flush();
  };
  try {
    send({
      id: 1,
      method: "initialize",
      params: { clientInfo: { name: "docz-plugin-test", version: "0" } },
    });
    const decoder = new TextDecoder();
    let buffered = "";
    for await (const chunk of proc.stdout) {
      buffered += decoder.decode(chunk, { stream: true });
      const lines = buffered.split("\n");
      buffered = lines.pop() ?? "";
      for (const line of lines.filter((l) => l.trim() !== "")) {
        const message = JSON.parse(line);
        if (message.error !== undefined) {
          throw new Error(`codex app-server: ${line}`);
        }
        if (message.id === 1) {
          send({ method: "initialized" });
          send({
            id: 2,
            method: "skills/list",
            params: { cwds: [home], forceReload: true },
          });
        } else if (message.id === 2) {
          const data = message.result.data as {
            skills: Skill[];
            errors: unknown[];
          }[];
          const cache = join(home, "plugins");
          return {
            skills: data
              .flatMap((d) => d.skills)
              .filter((s) => s.path.startsWith(cache)),
            errors: data.flatMap((d) => d.errors),
          };
        }
      }
    }
    throw new Error("codex app-server ended without listing skills");
  } finally {
    proc.kill();
  }
}

/** Every SKILL.md in the marketplace, by the name Codex should give it. */
function expectedSkills(): Map<string, Record<string, unknown>> {
  const out = new Map<string, Record<string, unknown>>();
  for (const plugin of marketplace.plugins) {
    const root = join(REPO, plugin.source);
    for (const file of new Bun.Glob("skills/*/SKILL.md").scanSync(root)) {
      const text = readFileSync(join(root, file), "utf8");
      const front = Bun.YAML.parse(text.split("---\n")[1] ?? "") as Record<
        string,
        unknown
      >;
      out.set(`${plugin.name}:${String(front.name)}`, front);
    }
  }
  return out;
}

beforeAll(() => {
  home = realpathSync(mkdtempSync(join(tmpdir(), "docz-codex-")));
  codex("plugin", "marketplace", "add", REPO);
  for (const plugin of marketplace.plugins) {
    codex("plugin", "add", `${plugin.name}@${marketplace.name}`);
  }
}, TIMEOUT_MS);

afterAll(() => {
  rmSync(home, { recursive: true, force: true });
});

test("Codex installs each plugin at its plugin.json version", () => {
  const listed = codex("plugin", "list");
  for (const plugin of marketplace.plugins) {
    const { version } = JSON.parse(
      readFileSync(
        join(REPO, plugin.source, ".claude-plugin/plugin.json"),
        "utf8",
      ),
    ) as { version: string };
    const row = listed
      .split("\n")
      .find((l) => l.startsWith(`${plugin.name}@${marketplace.name} `));
    expect(row).toContain("installed, enabled");
    expect(row?.split(/\s+/)).toContain(version);
  }
});

test("Codex lists every skill, with its whole description", async () => {
  const expected = expectedSkills();
  const { skills, errors } = await listSkills();
  expect(errors).toEqual([]);
  expect(skills.map((s) => s.name).sort()).toEqual([...expected.keys()].sort());
  for (const skill of skills) {
    expect(skill.description).toBe(
      String(expected.get(skill.name)?.description),
    );
  }
}, TIMEOUT_MS);

test("no skill keeps its triggers in when_to_use, which Codex ignores", () => {
  for (const [name, front] of expectedSkills()) {
    expect([name, front.when_to_use]).toEqual([name, undefined]);
  }
});

// Last, because it empties the install the tests above read.
test("removing the plugins leaves no skill behind", async () => {
  for (const plugin of marketplace.plugins) {
    codex("plugin", "remove", `${plugin.name}@${marketplace.name}`);
  }
  expect((await listSkills()).skills).toEqual([]);
}, TIMEOUT_MS);
