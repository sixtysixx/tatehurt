import {WML} from "@wailsio/runtime";
import {AsshurtService} from "../bindings/changeme";

WML.Enable();

type LogLevel = "info" | "success" | "warning" | "error" | "system";

const debugLog = document.getElementById("debugLog")! as HTMLDivElement;
const scriptInput = document.getElementById("scriptInput")! as HTMLTextAreaElement;
const injectBtn = document.getElementById("injectBtn")! as HTMLButtonElement;
const executeBtn = document.getElementById("executeBtn")! as HTMLButtonElement;

function escapeHtml(text: string): string {
    const div = document.createElement("div");
    div.textContent = text;
    return div.innerHTML;
}

function nowStr(): string {
    return new Date().toLocaleTimeString("en-US", {hour12: false});
}

function appendDebug(tag: string, msg: string, level: LogLevel = "info") {
    const lines = msg.split(/\r?\n/).filter((l, idx) => idx === 0 || l.trim() !== "");
    for (const text of lines) {
        const line = document.createElement("div");
        line.className = "debug-line";
        line.innerHTML =
            `<span class="debug-time">[${nowStr()}]</span>` +
            `<span class="debug-tag ${level}">[${escapeHtml(tag)}]</span>` +
            `<span class="debug-msg">${escapeHtml(text)}</span>`;
        debugLog.appendChild(line);
    }
    debugLog.scrollTop = debugLog.scrollHeight;
}

function setBusy(busy: boolean) {
    injectBtn.disabled = busy;
    executeBtn.disabled = busy;
}

async function handleInject() {
    setBusy(true);
    appendDebug("INJECT", "launching sirhurt.exe...", "info");
    try {
        const result = await AsshurtService.Inject();
        const isErr = result.startsWith("Error");
        appendDebug("INJECT", result.trim() || "done", isErr ? "error" : "success");
    } catch (err) {
        appendDebug("INJECT", `Error: ${err}`, "error");
    } finally {
        setBusy(false);
    }
}

async function handleExecute() {
    const raw = scriptInput.value;
    const trimmed = raw.trim();
    if (!trimmed) {
        appendDebug("EXEC", "nothing to execute", "warning");
        scriptInput.focus();
        return;
    }

    setBusy(true);
    const preview = trimmed.length > 60 ? `${trimmed.slice(0, 60)}...` : trimmed;
    appendDebug("EXEC", preview.replace(/\r?\n/g, " "), "info");

    try {
        const result = await AsshurtService.ExecuteCommand(trimmed);

        if (result === "EXIT") {
            appendDebug("EXIT", "closing application", "system");
            window.close();
            return;
        }

        const isErr = result.startsWith("Error");
        const tag = trimmed === "!INJECT" ? "INJECT" : trimmed === "!KILL" ? "KILL" : "WRITE";
        appendDebug(tag, result.trim() || "done", isErr ? "error" : "success");
    } catch (err) {
        appendDebug("EXEC", `Error: ${err}`, "error");
    } finally {
        setBusy(false);
    }
}

async function init() {
    appendDebug("SYS", "tatehurt initialized", "system");
    try {
        const datPath = await AsshurtService.GetSirhurtDatPath();
        appendDebug("SYS", `target: ${datPath}`, "success");
    } catch {
        appendDebug("SYS", "APPDATA not set", "warning");
    }
}

injectBtn.addEventListener("click", handleInject);
executeBtn.addEventListener("click", handleExecute);

scriptInput.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && e.key === "Enter") {
        e.preventDefault();
        void handleExecute();
    }
});

scriptInput.focus();
void init();
