// Purpose: Compile only the fixed host bridge once for this process and QuickJS version.
// Pattern: Immutable bytecode shared by isolated VM instances.
// Usage: runtime.install passes capability data after evaluating the trusted factory.
// Related: internal/tools/codemode/runtime.go, internal/tools/codemode/engine.go.
package codemode

import (
	"sync/atomic"

	"modernc.org/quickjs"
)

// The single entry never contains model code, tool schemas, VM values or credentials.
// A cancelled or failed compile cannot poison later executions.
var bridgeCode atomic.Pointer[[]byte]

func bridgeFactory(vm *quickjs.VM) (quickjs.Value, error) {
	code := bridgeCode.Load()
	if code == nil {
		compiled, err := vm.Compile(bridgeSource, quickjs.EvalGlobal)
		if err != nil {
			return quickjs.Value{}, err
		}
		bridgeCode.CompareAndSwap(nil, &compiled)
		code = bridgeCode.Load()
	}
	return vm.EvalBytecodeValue(*code)
}

const bridgeSource = `((encodedBindings, skills, mcp, limit) => {
	const call = globalThis.__mecaCall;
	delete globalThis.__mecaCall;
	const lookup = globalThis.__mecaLookup;
	delete globalThis.__mecaLookup;
	const stringify = JSON.stringify, parse = JSON.parse;
	const encodeUTF8 = encodeURIComponent, decodeBytes = unescape;
	const ascii = Function.prototype.call.bind(RegExp.prototype.exec, /^[\x00-\x7f]*$/);
	const ToolError = Error;
	const ToolPromise = Promise;
	const pending = new Map();
	// Only an uncaught rejection of this exact error propagates an existing failure.
	const failures = new WeakSet();
	const rememberFailure = failures.add.bind(failures);
	const tools = Object.create(null);
	const commandResult = v => ({
		command_id: v.command_id, status: v.Status, exit_code: v.ExitCode,
		stdout: v.Stdout, stderr: v.Stderr, stdout_path: v.StdoutPath, stderr_path: v.StderrPath,
		started: v.Started, truncated: v.Truncated, stdout_captured_bytes: v.StdoutCapturedBytes,
		stderr_captured_bytes: v.StderrCapturedBytes, elapsed_millis: v.elapsed_millis,
		last_output_millis: v.last_output_millis, next: v.next, output_pending: v.output_pending
	});
	for (const {Host: host, Name: name, Path: path, Keys: keys, Options: optionsAllowed} of parse(encodedBindings)) {
		const command = name === "shell" || name === "wait_command" || name === "cancel_command";
		const send = (args = {}) => {
			const id = call(host, stringify(args));
			const promise = new ToolPromise((resolve, reject) => pending.set(id, {resolve, reject}));
			return command ? promise.then(commandResult) : promise;
		};
		tools[name] = send;
		if (keys) {
			const limit = keys.length + (optionsAllowed ? 1 : 0);
			tools[name] = (...values) => {
				const options = values[keys.length];
				if (values.length > limit || (options !== undefined &&
					(options === null || typeof options !== "object" || Array.isArray(options)))) {
					throw new ToolError("Invalid arguments for tools." + name);
				}
				const args = {...options};
				for (let i = 0; i < keys.length; i++) {
					if (Object.hasOwn(args, keys[i])) throw new ToolError("Duplicate " + keys[i]);
					args[keys[i]] = values[i];
				}
				return send(args);
			};
		}
		Object.defineProperty(tools, path, {value: tools[name]});
	}
	const search = (query = "") => parse(lookup("search", query));
	const describe = name => lookup("describe", name);
	const browse = async (path = "", options = {}) => {
		if (!path) return ["tools", ...(skills ? ["skills"] : []), ...(mcp ? ["mcp"] : [])];
		if (path === "tools") return search(options.query);
		if (path.startsWith("tools/")) return describe(path.slice(6));
		if (path.startsWith("tools.") || path.startsWith('tools["')) return describe(path);
		if (skills && path === "skills") return tools.list_skills(options);
		if (mcp && path === "mcp") return tools.mcp({action:"list"});
		const [root, server, group, ...more] = path.split("/");
		if (mcp && root === "mcp" && server && !more.length) {
			const groups = ["tools", "resources", "prompts", "skills"];
			if (groups.includes(group)) {
				const action = group === "tools" && options.query ? "tools/search" : group + "/list";
				return tools.mcp({action, server, params:options});
			}
		}
		throw new ToolError("Unknown catalog path");
	};
	Object.defineProperty(globalThis, "catalog", {value:Object.freeze({search, describe, browse})});
	return { tools: Object.freeze(tools), isToolError: failures.has.bind(failures), serialize(value) {
		const text = stringify(value);
		if (typeof text !== "string") throw new ToolError("unsupported returned JSON value");
		if (text.length > limit) throw new ToolError("returned JSON size exceeds " + limit + " UTF-8 bytes");
		if (text.length > limit / 3 && !ascii(text)) {
			// Native codecs count UTF-8 bytes inside the bounded JS heap.
			// JSON.stringify escapes lone surrogates before this conversion.
			if (decodeBytes(encodeUTF8(text)).length > limit) throw new ToolError("returned JSON size exceeds " + limit + " UTF-8 bytes");
		}
		return text;
	}, deliver(id, encoded, error) {
		const entry = pending.get(id);
		pending.delete(id);
		const result = parse(encoded);
		if (error) {
			const failure = new ToolError(error);
			failure.output = result;
			rememberFailure(failure);
			entry.reject(failure);
		} else entry.resolve(result);
	}};
})`
