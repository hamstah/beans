import { expect, test } from "bun:test";
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

const repo = resolve(import.meta.dir, "../..");

test("OMP remembers successful claims and starts across transports and forgets finished work", () => {
	const cwd = mkdtempSync(join(tmpdir(), "beans-omp-"));
	const data = join(cwd, ".beans");
	const runner = ["mise", "-C", repo, "run", "beans", "--", "--beans-path", data];
	const session = crypto.randomUUID();
	let trace = "";
	function run(cmd: string[], calls: unknown[] = []) {
		const result = Bun.spawnSync(cmd, {
			cwd, timeout: 15000,
			env: { ...process.env, PI_CONFIG_DIR: join(cwd, "config"), BEANS_TEST_CALLS: JSON.stringify(calls) },
		});
		const text = result.stdout.toString();
		if (result.exitCode !== 0) throw new Error(result.stderr.toString() + text);
		return text;
	}
	function turn(commands: boolean, ...calls: unknown[]) {
		writeFileSync(join(cwd, ".omp/config.yml"), `tools:\n  commands: ${commands}\n`);
		const requests = join(cwd, "requests.jsonl");
		writeFileSync(requests, "");
		const frames = run(["omp", "-p", "--mode", "json", "--no-title", "--no-lsp", "--only-mcp", "beans", "--session-id", session,
			"-e", join(import.meta.dir, "test-provider.ts"), "--model", "beans-test/local", "Run the next step"], calls);
		trace += frames.split("\n").filter(line => /"type":"(tool_execution_end|extension_error|message_end)"/.test(line)).join("\n");
		return readFileSync(requests, "utf8").trim().split("\n");
	}
	try {
		mkdirSync(data);
		mkdirSync(join(cwd, ".omp/extensions"), { recursive: true });
		copyFileSync(join(repo, ".omp/extensions/beans.ts"), join(cwd, ".omp/extensions/beans.ts"));
		writeFileSync(join(cwd, ".omp/mcp.json"), JSON.stringify({
			mcpServers: { beans: { command: runner[0], args: [...runner.slice(1), "mcp"] } },
		}));
		const { id } = JSON.parse(run([...runner, "create", "Private title", "-s", "todo", "--json"])).bean;
		const other = JSON.parse(run([...runner, "create", "Unrelated", "-s", "in-progress", "--json"])).bean;
		turn(true, { name: "bash", arguments: { i: "Claiming tracked work", command: `mcp__beans_claim && mcp__beans_start ${other.id} stale` } });
		const started = JSON.parse(run([...runner, "show", id, "--json"]));
		expect(started.status).toBe("in-progress");
		const [restored, afterShow, afterComplete] = turn(false,
			{ name: "mcp__beans_show", arguments: { id } },
			{ name: "mcp__beans_complete", arguments: { id, ifMatch: started.etag } },
		);
		expect(restored).toContain(id);
		expect(restored).not.toContain(other.id);
		expect(restored).not.toContain("Private title");
		expect(restored).not.toContain(started.etag);
		expect(afterShow).toBe("[]");
		expect(afterComplete).toBe("[]");
		expect(JSON.parse(run([...runner, "show", id, "--json"])).status).toBe("completed");
		expect(turn(false, { name: "mcp__beans_claim", arguments: {} })).toEqual(["[]", "[]"]);
		const manual = JSON.parse(run([...runner, "create", "Manual start", "-s", "todo", "--json"])).bean;
		turn(false, { name: "mcp__beans_start", arguments: { id: manual.id, ifMatch: manual.etag } });
		expect(turn(false)[0]).toContain(manual.id);
	} catch (error) {
		console.error(trace);
		throw error;
	} finally {
		rmSync(cwd, { recursive: true, force: true });
	}
}, 45000);
