const byId = (id) => document.getElementById(id);
const format = new Intl.NumberFormat();
const states = { idle: "Idle", uploading: "Uploading", delivering: "Sending results", finished: "Finished", failed: "Failed", cancelled: "Cancelled" };
let results = [];
let lastJob = "";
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
    const processed = Math.min(run.total, Math.max(run.processed, run.uploaded));
    const percent = run.total > 0 ? Math.floor(processed * 100 / run.total) : 0;
    const seconds = Math.floor(run.elapsedMs / 1000);
    byId("state").textContent = states[run.state] || "Unknown";
    byId("asset").textContent = run.assetType ? run.assetType + " upload" : "Current upload";
    byId("progress").value = percent / 100;
    byId("stage").textContent = run.state === "uploading" ? "Processing asset IDs" : run.state === "idle" ? "Waiting for a request" : states[run.state] || "";
    byId("percent").textContent = percent + "%";
    byId("processed").textContent = format.format(processed) + " / " + format.format(run.total);
    byId("uploaded").textContent = format.format(run.uploaded);
    byId("elapsed").textContent = seconds >= 60 ? Math.floor(seconds / 60) + "m " + seconds % 60 + "s" : seconds + "s";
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
