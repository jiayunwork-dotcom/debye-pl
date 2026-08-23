/* debye-pl Web console: load the glow sample, POST /api/debye for the
   single evaluation and POST /api/scan for the density curve. The
   scan line is always built from the API response, never hardcoded. */

"use strict";

const input = document.getElementById("input");
const statusEl = document.getElementById("status");
const btnExample = document.getElementById("btnExample");
const btnSolve = document.getElementById("btnSolve");
const btnScan = document.getElementById("btnScan");

function setStatus(msg, cls) {
  statusEl.textContent = msg;
  statusEl.className = "status " + (cls || "");
}

function esc(s) {
  return String(s).replace(/[&<>"]/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;",
  }[c]));
}

function sci(v) {
  if (v === undefined || v === null || Number.isNaN(v)) return "-";
  const n = Number(v);
  if (Math.abs(n) >= 1e-4 && Math.abs(n) < 1e6) return n.toFixed(6);
  return n.toExponential(4);
}

async function loadExample() {
  try {
    const r = await fetch("/api/example");
    if (!r.ok) throw new Error("HTTP " + r.status);
    const data = await r.json();
    input.value = JSON.stringify(data, null, 2);
    setStatus("示例已加载（glow-1e16），点「计算」", "ok");
  } catch (e) {
    setStatus("加载示例失败: " + e.message, "err");
  }
}

function readInput() {
  try {
    return JSON.parse(input.value);
  } catch (e) {
    setStatus("JSON 解析失败: " + e.message, "err");
    return null;
  }
}

async function solve() {
  const body = readInput();
  if (!body) return;
  setStatus("计算中…", "");
  try {
    const r = await fetch("/api/debye", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    const data = await r.json();
    if (data.error) {
      setStatus("错误: " + data.error, "err");
      return;
    }
    render(data);
  } catch (e) {
    setStatus("请求失败: " + e.message, "err");
  }
}

function render(d) {
  setStatus("核算完成", "ok");
  const tb = document.querySelector("#resultTable tbody");
  tb.innerHTML = "";
  const rows = [
    ["electron_temperature", sci(d.electron_temperature), "K"],
    ["density", sci(d.density), "m⁻³"],
    ["ion_charge", d.ion_charge, ""],
    ["debye_length (λD)", sci(d.debye_length), "m"],
    ["debye_length (λD)", sci(d.debye_length_um), "μm"],
    ["plasma_frequency (ωp)", sci(d.plasma_frequency), "rad/s"],
    ["plasma_frequency (fp)", sci(d.plasma_frequency_hz), "Hz"],
    ["debye_sphere_particles (N_D)", sci(d.debye_sphere_particles), ""],
    ["ideal_plasma", d.ideal_plasma ? "是" : "否", ""],
    ["coupling", esc(d.coupling), ""],
  ];
  for (const r of rows) {
    tb.insertAdjacentHTML("beforeend",
      "<tr><td>" + esc(r[0]) + "</td><td class='num'>" + r[1] +
      "</td><td>" + esc(r[2]) + "</td></tr>");
  }
  document.getElementById("summary").innerHTML =
    "<b>λD</b> = " + sci(d.debye_length_um) + " μm，<b>fp</b> = " +
    sci(d.plasma_frequency_hz) + " Hz，<b>N_D</b> = " +
    sci(d.debye_sphere_particles) +
    (d.ideal_plasma ? "（理想等离子体）" : "（强耦合，非理想）");
}

async function runScan() {
  const body = readInput();
  if (!body) return;
  const req = {
    electron_temperature: body.electron_temperature,
    density_start: 1e14,
    density_end: 1e19,
  };
  setStatus("扫描中…", "");
  try {
    const r = await fetch("/api/scan", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(req),
    });
    const data = await r.json();
    if (data.error) {
      setStatus("扫描错误: " + data.error, "err");
      return;
    }
    drawCurve(data);
    setStatus("扫描完成 · 斜率 " + Number(data.loglog_slope).toFixed(4), "ok");
  } catch (e) {
    setStatus("扫描失败: " + e.message, "err");
  }
}

function drawCurve(d) {
  const svg = document.getElementById("scanChart");
  svg.innerHTML = "";
  const W = 680, H = 360, L = 58, R = 16, T = 18, B = 42;
  const pts = d.curve || [];
  if (pts.length < 2) {
    document.getElementById("scanInfo").textContent = "曲线数据不足";
    return;
  }
  const minD = pts[0].density, maxD = pts[pts.length - 1].density;
  let minL = Infinity, maxL = -Infinity;
  for (const p of pts) {
    if (p.debye_length < minL) minL = p.debye_length;
    if (p.debye_length > maxL) maxL = p.debye_length;
  }
  const log = Math.log;
  const x = (density) => L + (log(density) - log(minD)) / (log(maxD) - log(minD)) * (W - L - R);
  const y = (len) => T + (log(maxL) - log(len)) / (log(maxL) - log(minL)) * (H - T - B);

  // Axes.
  const ax = document.createElementNS("http://www.w3.org/2000/svg", "line");
  ax.setAttribute("x1", L); ax.setAttribute("y1", H - B); ax.setAttribute("x2", W - R); ax.setAttribute("y2", H - B);
  ax.setAttribute("stroke", "#94a3b8");
  svg.appendChild(ax);
  const ay = document.createElementNS("http://www.w3.org/2000/svg", "line");
  ay.setAttribute("x1", L); ay.setAttribute("y1", T); ay.setAttribute("x2", L); ay.setAttribute("y2", H - B);
  ay.setAttribute("stroke", "#94a3b8");
  svg.appendChild(ay);
  const lblX = document.createElementNS("http://www.w3.org/2000/svg", "text");
  lblX.setAttribute("x", (L + W - R) / 2); lblX.setAttribute("y", H - 14);
  lblX.setAttribute("text-anchor", "middle"); lblX.setAttribute("font-size", "11");
  lblX.setAttribute("fill", "#475569");
  lblX.textContent = "ne / m⁻³ (log)";
  svg.appendChild(lblX);
  const lblY = document.createElementNS("http://www.w3.org/2000/svg", "text");
  lblY.setAttribute("x", 14); lblY.setAttribute("y", (T + H - B) / 2);
  lblY.setAttribute("font-size", "11"); lblY.setAttribute("fill", "#475569");
  lblY.textContent = "λD / m (log)";
  svg.appendChild(lblY);

  // Grid lines at decade ticks.
  for (let i = 0; i <= 4; i++) {
    const gx = L + i * (W - L - R) / 4;
    const gl = document.createElementNS("http://www.w3.org/2000/svg", "line");
    gl.setAttribute("x1", gx); gl.setAttribute("y1", T); gl.setAttribute("x2", gx); gl.setAttribute("y2", H - B);
    gl.setAttribute("stroke", "#e2e8f0");
    svg.appendChild(gl);
    const gt = document.createElementNS("http://www.w3.org/2000/svg", "text");
    gt.setAttribute("x", gx); gt.setAttribute("y", H - B + 16);
    gt.setAttribute("text-anchor", "middle"); gt.setAttribute("font-size", "10");
    gt.setAttribute("fill", "#94a3b8");
    gt.textContent = sci(minD * Math.pow(maxD / minD, i / 4));
    svg.appendChild(gt);
  }

  // Polyline from the API points.
  const poly = document.createElementNS("http://www.w3.org/2000/svg", "polyline");
  poly.setAttribute("fill", "none");
  poly.setAttribute("stroke", "#2563eb");
  poly.setAttribute("stroke-width", "2");
  let path = "";
  for (const p of pts) {
    path += (path ? " " : "") + x(p.density) + "," + y(p.debye_length);
  }
  poly.setAttribute("points", path);
  svg.appendChild(poly);

  document.getElementById("scanInfo").innerHTML =
    "采样点 <b>" + pts.length + "</b> · 斜率（log-log）<b>" +
    Number(d.loglog_slope).toFixed(4) + "</b>（理论 -0.5）· R² <b>" +
    Number(d.r_squared).toFixed(4) + "</b> · 理想样本 <b>" + d.ideal_count + "</b>，强耦合 <b>" + d.strong_coupling_count + "</b>";
}

btnExample.addEventListener("click", loadExample);
btnSolve.addEventListener("click", solve);
btnScan.addEventListener("click", runScan);
window.addEventListener("DOMContentLoaded", loadExample);
