package server

import "net/http"

// handleAdminUI serves the self-contained upload console at /admin/. It
// signs its admin-service requests in the browser with WebCrypto: presign an
// upload URL, PUT the file, then publish the package metadata JSON.
func (s *Server) handleAdminUI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(adminHTML))
}

const adminHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>MAR OTA 发布控制台</title>
<style>
:root { color-scheme: light dark; --line: #8884; --accent: #3b6ef5; }
* { box-sizing: border-box; }
body { font: 14px/1.5 system-ui, "Segoe UI", "Microsoft YaHei", sans-serif; margin: 0; padding: 24px; }
main { max-width: 980px; margin: 0 auto; display: grid; gap: 16px; }
h1 { font-size: 20px; margin: 0; }
h2 { font-size: 15px; margin: 0 0 8px; }
section { border: 1px solid var(--line); border-radius: 10px; padding: 14px; }
.grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(220px, 1fr)); gap: 10px; }
label { display: grid; gap: 4px; font-size: 12px; opacity: .85; }
input, select, button { font: inherit; padding: 6px 8px; border-radius: 6px; border: 1px solid var(--line); background: transparent; color: inherit; }
button { background: var(--accent); color: #fff; border: 0; cursor: pointer; }
button:disabled { opacity: .5; cursor: default; }
pre { margin: 0; padding: 10px; border-radius: 8px; border: 1px solid var(--line); overflow: auto; max-height: 260px; font-size: 12px; }
.row { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
.muted { opacity: .65; font-size: 12px; }
</style>
</head>
<body>
<main>
<h1>MAR OTA 发布控制台</h1>
<p class="muted">流程：上传文件（预签名 PUT）→ 发布包信息 JSON → 客户端拉取 catalog 自动解析升级。接口遵循电脑管家 API 文档（admin-service）。</p>

<section>
<h2>1. 管理凭据</h2>
<div class="grid">
<label>X-App-ID<input id="appId" placeholder="MAR"></label>
<label>X-Api-Key (admin)<input id="apiKey" type="password" autocomplete="off"></label>
<label>存储目录编号 directoryCode<input id="dirCode" value="APP"></label>
</div>
</section>

<section>
<h2>2. 上传文件并自动填写校验</h2>
<div class="row">
<input id="file" type="file">
<button id="uploadBtn">上传文件</button>
</div>
<div class="grid" style="margin-top:10px">
<label>filePath（上传后回填）<input id="filePath" readonly></label>
<label>fileSize（B）<input id="fileSize" readonly></label>
<label>checkSum（SHA-256）<input id="checkSum" readonly></label>
</div>
</section>

<section>
<h2>3. 发布包信息（POST /manager-admin-service/version/driver/upload）</h2>
<div class="grid">
<label>driverVersion 版本<input id="driverVersion"></label>
<label>driverDate 日期<input id="driverDate" type="date"></label>
<label>systemManufacturer<input id="systemManufacturer" placeholder="* 表示所有厂商，MAR 应用更新填 *"></label>
<label>systemModel<input id="systemModel" placeholder="* 表示所有机型"></label>
<label>systemSku<input id="systemSku"></label>
<label>baseBoardProduct<input id="baseBoardProduct" placeholder="发布应用更新填 *"></label>
<label>driverGroupId<select id="driverGroupId"></select></label>
<label>packageType<select id="packageType"><option value="app">app（MAR 应用更新）</option><option value="driver">driver</option><option value="extension">extension</option></select></label>
<label>displayName<input id="displayName" value="MAR"></label>
<label>installationMethod<select id="installationMethod"></select></label>
<label>entryFile<input id="entryFile" placeholder="安装包文件名或压缩包内的入口文件"></label>
<label>commandArgs<input id="commandArgs" placeholder="例如 /S"></label>
<label>packageIdentity（留空自动生成）<input id="packageIdentity"></label>
<label>hardwareIds（逗号分隔）<input id="hardwareIds"></label>
<label>projectCode<input id="projectCode"></label>
<label>remark<input id="remark"></label>
</div>
<div class="row" style="margin-top:12px">
<button id="publishBtn">发布到 OTA 目录</button>
<span id="status" class="muted"></span>
</div>
</section>

<section>
<h2>4. 客户端看到的 catalog（GET /manager-app-service/catalog/driver）</h2>
<div class="row" style="margin-bottom:8px"><button id="catalogBtn">按当前厂商/机型查询</button></div>
<pre id="catalogOut">（尚未查询）</pre>
</section>
</main>

<script>
const $ = function (id) { return document.getElementById(id); };
const GROUPS = ["chipset","security","graphics","npu","audio","biometric","wifi","bluetooth","camera","sensor","storage","usb","input","software-components","firmware","other"];
const METHODS = ["powershell","exe","msi","bat","inf","manual"];
for (const g of GROUPS) { const o = document.createElement("option"); o.value = g; o.textContent = g; $("driverGroupId").appendChild(o); }
$("driverGroupId").value = "software-components";
for (const m of METHODS) { const o = document.createElement("option"); o.value = m; o.textContent = m; $("installationMethod").appendChild(o); }
$("installationMethod").value = "exe";

const enc = new TextEncoder();
function toHex(buf) { return Array.from(new Uint8Array(buf)).map(function (b) { return b.toString(16).padStart(2, "0"); }).join(""); }
async function sha256Hex(input) { return toHex(await crypto.subtle.digest("SHA-256", typeof input === "string" ? enc.encode(input) : input)); }
async function hmacHex(key, text) {
  const k = await crypto.subtle.importKey("raw", enc.encode(key), { name: "HMAC", hash: "SHA-256" }, false, ["sign"]);
  return toHex(await crypto.subtle.sign("HMAC", k, enc.encode(text)));
}
async function signedFetch(method, pathAndQuery, bodyText, scope) {
  const path = pathAndQuery.split("?")[0];
  const query = pathAndQuery.indexOf("?") >= 0 ? pathAndQuery.slice(pathAndQuery.indexOf("?") + 1) : "";
  const windowValue = String(Math.floor(Date.now() / 1000));
  const appId = $("appId").value.trim();
  const apiKey = $("apiKey").value.trim();
  const bodyDigest = await sha256Hex(bodyText || "");
  const canonical = [method, path, query, "1", scope, windowValue, appId, bodyDigest].join("\n");
  const headers = {
    "Accept-Language": "zh-CN",
    "X-App-ID": appId,
    "X-Api-Key": apiKey,
    "X-Api-Version": "1",
    "X-Api-Scope": scope,
    "X-Api-Window": windowValue,
    "X-Api-Signature": await hmacHex(apiKey, canonical),
  };
  if (bodyText) headers["Content-Type"] = "application/json";
  return fetch(pathAndQuery, { method: method, headers: headers, body: bodyText || undefined });
}
function setStatus(text) { $("status").textContent = text; }

let uploaded = null;
$("uploadBtn").onclick = async function () {
  const file = $("file").files[0];
  if (!file) { setStatus("请先选择文件"); return; }
  $("uploadBtn").disabled = true;
  try {
    const dir = $("dirCode").value.trim();
    const query = "directoryCode=" + encodeURIComponent(dir) + "&fileName=" + encodeURIComponent(file.name);
    const res = await signedFetch("GET", "/manager-admin-service/oss/presignedUploadUrl?" + query, "", "admin-service");
    const env = await res.json();
    if (env.code !== 2000) { setStatus("获取上传地址失败：" + env.code + " " + env.message); return; }
    const put = await fetch(env.data.uploadUrl, { method: "PUT", headers: { "Content-Type": "application/octet-stream" }, body: file });
    if (!put.ok) { setStatus("上传文件失败：HTTP " + put.status); return; }
    const buffer = await file.arrayBuffer();
    uploaded = { filePath: env.data.filePath, fileSize: file.size, checkSum: await sha256Hex(buffer) };
    $("filePath").value = uploaded.filePath;
    $("fileSize").value = String(uploaded.fileSize);
    $("checkSum").value = uploaded.checkSum;
    if (!$("entryFile").value) $("entryFile").value = file.name;
    setStatus("文件已上传，可以发布包信息");
  } catch (e) { setStatus("上传异常：" + e); } finally { $("uploadBtn").disabled = false; }
};

$("publishBtn").onclick = async function () {
  if (!uploaded) { setStatus("请先上传文件"); return; }
  $("publishBtn").disabled = true;
  try {
    const manufacturer = $("systemManufacturer").value.trim() || "*";
    const model = $("systemModel").value.trim() || "*";
    const sku = $("systemSku").value.trim();
    const board = $("baseBoardProduct").value.trim() || "*";
    const group = $("driverGroupId").value;
    const packageType = $("packageType").value;
    const displayName = $("displayName").value.trim();
    let identity = $("packageIdentity").value.trim().toLowerCase();
    if (!identity) {
      const parts = [manufacturer, model, sku, board, group, packageType, displayName].map(function (s) { return s.trim().toLowerCase(); });
      identity = await sha256Hex(parts.join(String.fromCharCode(31)));
    }
    const args = $("commandArgs").value.trim();
    const payload = {
      projectCode: $("projectCode").value.trim() || undefined,
      systemManufacturer: manufacturer,
      systemModel: model,
      systemSku: sku,
      baseBoardProduct: board,
      hardwareIds: $("hardwareIds").value.split(",").map(function (s) { return s.trim(); }).filter(Boolean),
      driverGroupId: group,
      displayName: displayName,
      packageIdentity: identity,
      packageType: packageType,
      driverDate: $("driverDate").value,
      driverVersion: $("driverVersion").value.trim(),
      installationMethod: $("installationMethod").value,
      entryFile: $("entryFile").value.trim(),
      commandArgs: args ? args : null,
      filePath: uploaded.filePath,
      fileSize: uploaded.fileSize,
      checkSum: uploaded.checkSum,
      remark: $("remark").value.trim() || undefined,
    };
    const body = JSON.stringify(payload);
    const res = await signedFetch("POST", "/manager-admin-service/version/driver/upload", body, "admin-service");
    const env = await res.json();
    if (env.code === 2000) { $("packageIdentity").value = identity; setStatus("发布成功，客户端下次检查即可看到新版本"); }
    else setStatus("发布失败：" + env.code + " " + env.message + "（请检查必填字段、文件校验和与 packageIdentity）");
  } catch (e) { setStatus("发布异常：" + e); } finally { $("publishBtn").disabled = false; }
};

$("catalogBtn").onclick = async function () {
  const query = "systemManufacturer=" + encodeURIComponent($("systemManufacturer").value.trim() || "*") +
    "&systemModel=" + encodeURIComponent($("systemModel").value.trim()) +
    "&systemSku=" + encodeURIComponent($("systemSku").value.trim()) +
    "&baseBoardProduct=" + encodeURIComponent($("baseBoardProduct").value.trim());
  const res = await signedFetch("GET", "/manager-app-service/catalog/driver?" + query, "", "app-service");
  const env = await res.json();
  $("catalogOut").textContent = JSON.stringify(env, null, 2);
};
</script>
</body>
</html>
`
