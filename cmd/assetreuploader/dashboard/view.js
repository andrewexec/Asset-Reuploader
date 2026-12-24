const byId = (id) => document.getElementById(id);
const format = new Intl.NumberFormat();
const states = { idle: "Idle", uploading: "Uploading", delivering: "Sending results", finished: "Finished", failed: "Failed", cancelled: "Cancelled", cancelling: "Cancelling" };
let results = [];
let lastJob = "";
let activeJob = "";
let assetType = "";

function renderResults() {
  const query = byId("result-filter").value.toLowerCase();
  const matches = results.filter(item => [item.oldId, item.newId, item.state, item.reason].join(" ").toLowerCase().includes(query));
  byId("result-count").textContent = `${format.format(matches.length)} matches (showing up to 200)`;
  byId("results").replaceChildren(...matches.slice(0, 200).map(item => {
    const li = document.createElement("li");
    li.textContent = `${item.oldId}: ${item.state}${item.reason ? " — " + item.reason : ""}`;
    if (item.newId) {
      const link = document.createElement("a");
      link.href = (assetType === "GamePass" ? "https://www.roblox.com/game-pass/" : "https://www.roblox.com/library/") + encodeURIComponent(item.newId);
      link.textContent = " → " + item.newId;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      li.append(link);
    }
    return li;
  }));
}
byId("result-filter").addEventListener("input", renderResults);

async function refresh() {
  try {
    const response = await fetch("/status", { cache: "no-store" });
    if (!response.ok) throw new Error("Could not read upload status");
    const run = await response.json();
    assetType = run.assetType || "";
    activeJob = run.jobId || "";
    byId("cancel-run").disabled = run.state !== "uploading";
    const processed = Math.min(run.total, Math.max(run.processed, run.uploaded));
    const percent = run.total > 0 ? Math.floor(processed * 100 / run.total) : 0;
    const seconds = Math.floor(run.elapsedMs / 1000);
    byId("state").textContent = states[run.state] || "Unknown";
    byId("asset").textContent = run.assetType ? run.assetType + " upload" : "Current upload";
    byId("progress").value = percent / 100;
    byId("stage").textContent = run.state === "uploading" ? (run.stage || "Processing asset IDs") : run.state === "idle" ? "Waiting for a request" : states[run.state] || "";
    byId("percent").textContent = percent + "%";
    byId("processed").textContent = format.format(processed) + " / " + format.format(run.total);
    byId("uploaded").textContent = format.format(run.uploaded);
    byId("elapsed").textContent = seconds >= 60 ? Math.floor(seconds / 60) + "m " + seconds % 60 + "s" : seconds + "s";
    const eta = Math.ceil((run.etaMs || 0) / 1000);
    byId("eta").textContent = eta ? Math.floor(eta / 60) + "m " + eta % 60 + "s" : "—";
    byId("throttles").textContent = format.format(run.throttles || 0);
    if (run.jobId) {
      const response = await fetch("/outcomes?job=" + encodeURIComponent(run.jobId), {cache:"no-store"});
      if (response.ok) { results = await response.json(); lastJob = run.jobId; renderResults(); }
    } else if (lastJob) { results = []; lastJob = ""; renderResults(); }
    const lines = run.events?.length ? run.events : ["Upload activity will appear here."];
    byId("events").replaceChildren(...lines.map(line => {
      const item = document.createElement("li"); item.textContent = line; return item;
    }));
  } catch {
    byId("state").textContent = "Disconnected";
  } finally { setTimeout(refresh, 1000); }
}
refresh();

let history = [];
let historyVersion = "";
function renderHistory() {
  const query = byId("history-filter").value.toLowerCase();
  const matches = history;
  byId("history").replaceChildren(...matches.slice(0, 200).map(run => {
    const li = document.createElement("li");
    li.textContent = new Date(run.started).toLocaleString() + " · " + run.assetType + " · place " + run.placeId + " · " + run.state + " ";
    const details = document.createElement("button"); details.textContent = "Details";
    details.onclick = async () => {
      const response = await fetch("/history/" + run.id, {cache:"no-store"});
      if (!response.ok) return;
      const detail = await response.json();
      const panel = byId("history-detail");
      panel.textContent = JSON.stringify(detail.items, null, 2); panel.hidden = false;
    };
    const download = document.createElement("a");
    download.href = "/history/" + run.id + "/mappings"; download.textContent = " Download mappings";
    li.append(details, download);
    for (const [mode, count] of [["resume", run.resumeCount], ["retry", run.retryCount]]) {
      if (!count) continue;
      const button = document.createElement("button");
      button.textContent = (mode === "resume" ? "Resume " : "Retry failed ") + count;
      button.onclick = async () => {
        button.disabled = true;
        try {
          const response = await fetch("/history/" + run.id + "/" + mode, {method:"POST", headers:{"X-Asset-Reuploader":"1"}});
          if (!response.ok) throw new Error(await response.text());
          byId("history-message").textContent = "Started a new run. Download its mappings when finished.";
          await refreshHistory();
        } catch (error) { byId("history-message").textContent = error.message; button.disabled = false; }
      };
      li.append(button);
    }
    return li;
  }));
}
async function refreshHistory() {
  try {
    const response = await fetch("/history?q=" + encodeURIComponent(byId("history-filter").value), {cache:"no-store"});
    if (response.ok) { history = await response.json(); renderHistory(); }
  } catch { /* Dashboard may be disconnected. */ }
}
let searchTimer;
byId("history-filter").addEventListener("input", () => { clearTimeout(searchTimer); searchTimer = setTimeout(refreshHistory, 200); });
setInterval(() => { void refreshHistory(); }, 15000);
void refreshHistory();

byId("cancel-run").onclick = async () => {
  if (!activeJob) return;
  byId("cancel-run").disabled = true;
  try {
    const response = await fetch("/cancel?job=" + encodeURIComponent(activeJob), {method:"POST", headers:{"X-Asset-Reuploader":"1"}});
    if (!response.ok) throw new Error(await response.text());
  } catch (error) { byId("stage").textContent = "Cancellation failed: " + error.message; }
};

async function loadAccounts() {
  try {
    const response = await fetch("/accounts", {cache:"no-store"});
    if (!response.ok) return;
    const accounts = await response.json();
    const select = byId("account-profile");
    select.replaceChildren(...accounts.names.map(name => {
      const option = document.createElement("option");
      option.value = name; option.textContent = name;
      option.selected = name === accounts.current;
      return option;
    }));
    byId("account-message").textContent = "Current profile: " + accounts.current;
  } catch { /* Companion may be disconnected. */ }
}
byId("switch-account").onclick = async () => {
  const button = byId("switch-account"); button.disabled = true;
  try {
    const response = await fetch("/accounts", {method:"POST", headers:{"Content-Type":"application/json","X-Asset-Reuploader":"1"},
      body:JSON.stringify({name:byId("account-profile").value})});
    if (!response.ok) throw new Error(await response.text());
    await loadAccounts();
  } catch (error) { byId("account-message").textContent = error.message; }
  finally { button.disabled = false; }
};
void loadAccounts();
