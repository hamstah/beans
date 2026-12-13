import { toolCommandDispatches, type ExtensionAPI, type ExtensionContext } from "@oh-my-pi/pi-coding-agent";

const stateKey = "com.github.hamstah.beans.active";

// Only IDs cross the session boundary. Never replay a body, title or stale ETag as instructions.
function isID(value: unknown): value is string {
	return typeof value === "string" && /^[a-z0-9]+(?:-[a-z0-9]+)*$/i.test(value);
}

export default function beans(pi: ExtensionAPI) {
	const active = new Set<string>();
	const pending = new Set<string>();

	function restore(_: unknown, ctx: ExtensionContext) {
		if (ctx.agent.kind !== "main") return;
		active.clear();
		pending.clear();
		const entry = ctx.sessionManager.getBranch().findLast(e => e.type === "custom" && e.customType === stateKey);
		if (entry?.type !== "custom" || !Array.isArray(entry.data)) return;
		for (const id of entry.data) {
			if (isID(id)) {
				active.add(id);
				pending.add(id);
			}
		}
	}
	pi.on("session_start", restore);
	pi.on("session_switch", restore);
	pi.on("session_branch", restore);
	pi.on("session_tree", restore);
	pi.on("session_compact", restore);
	pi.on("session_clear", (_, ctx) => {
		if (ctx.agent.kind !== "main" || !active.size) return;
		active.clear();
		pending.clear();
		pi.appendEntry(stateKey, []);
	});

	function observe(details: unknown, args?: Record<string, unknown>): boolean {
		// Use the original MCP identity, not shell text or OMP's shortened display name.
		const result = details as {
			serverName?: string;
			mcpToolName?: string;
			isError?: boolean;
			structuredContent?: { id?: unknown; status?: string; bean?: { id?: unknown; status?: string } | null };
		};
		if (result?.serverName !== "beans" || result.isError) return false;
		const tool = result.mcpToolName;
		if (tool !== "beans_claim" && tool !== "beans_start" && tool !== "beans_update" && tool !== "beans_complete" && tool !== "beans_show") return false;
		const bean = tool === "beans_claim" ? result.structuredContent?.bean : result.structuredContent;
		if (!isID(bean?.id) || !bean.status) return false;
		const id = bean.id;
		if (bean.status !== "in-progress") {
			pending.delete(id);
			return active.delete(id);
		}
		if (tool === "beans_show") pending.delete(id);
		if (tool !== "beans_claim" && tool !== "beans_start" && !(tool === "beans_update" && args?.status === "in-progress")) return false;
		if (active.has(id)) return false;
		active.add(id);
		return true;
	}

	pi.on("tool_result", (event, ctx) => {
		if (ctx.agent.kind !== "main") return;
		let changed = false;
		if (event.toolName === "bash") {
			// A pipeline can succeed despite a failed write, or fail after a successful one.
			for (const call of toolCommandDispatches(event.toolName, event)) {
				if (call.mode === "execute" && call.exitCode === 0 && observe(call.inner, call.args)) changed = true;
			}
		} else if (!event.isError) {
			changed = observe(event.details, event.input);
		}
		if (changed) pi.appendEntry(stateKey, [...active]);
	});

	// A transient reminder also reaches a turn resumed mid-flight after compaction.
	// It disappears on a fresh read without adding rows to the saved conversation.
	pi.on("context", (event, ctx) => {
		if (ctx.agent.kind !== "main" || !pending.size) return;
		event.messages.push({
			role: "custom",
			customType: stateKey,
			display: false,
			attribution: "agent",
			timestamp: Date.now(),
			content: `Previously active Beans in this session: ${[...pending].join(", ")}. Before continuing that work, use beans_show to check current status, checklist and etag.`,
		});
		return { messages: event.messages };
	});
}
