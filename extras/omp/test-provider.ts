// Local-only provider for the integration test. Drive OMP's normal tool loop without
// sending the project, tools or session history to a model service.
import { appendFileSync } from "node:fs";
import { AssistantMessageEventStream } from "@oh-my-pi/pi-ai";
import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";

export default function testProvider(pi: ExtensionAPI) {
	const calls = JSON.parse(process.env.BEANS_TEST_CALLS!);
	const cost = { input: 0, output: 0, cacheRead: 0, cacheWrite: 0 };
	pi.registerProvider("beans-test", {
		api: "beans-test",
		baseUrl: "http://localhost",
		apiKey: "offline",
		models: [{ id: "local", name: "Local", input: ["text"], reasoning: false, contextWindow: 128000, maxTokens: 4096, cost }],
		streamSimple(model, context) {
			const reminders = context.messages.filter(m => JSON.stringify(m.content).includes("Previously active Beans"));
			appendFileSync("requests.jsonl", JSON.stringify(reminders) + "\n");
			const call = calls.shift();
			const toolCall = call && { type: "toolCall", id: crypto.randomUUID(), ...call };
			const message = {
				role: "assistant" as const, model: model.id, api: model.api, provider: model.provider,
				timestamp: Date.now(), usage: { ...cost, totalTokens: 0, cost: { ...cost, total: 0 } },
				content: toolCall ? [toolCall] : [{ type: "text", text: "Done" }],
				stopReason: call ? "toolUse" as const : "stop" as const,
			};
			const stream = new AssistantMessageEventStream();
			stream.push({ type: "start", partial: message });
			if (toolCall) {
				stream.push({ type: "toolcall_start", contentIndex: 0, partial: message });
				stream.push({ type: "toolcall_end", contentIndex: 0, toolCall, partial: message });
			}
			stream.push({ type: "done", reason: message.stopReason, message });
			stream.end();
			return stream;
		},
	});
}
