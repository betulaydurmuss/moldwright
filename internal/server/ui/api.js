// Talks to the server. A token in the address of the page goes along with
// every request.

const token = new URLSearchParams(location.search).get("token");
const headers = token ? { Authorization: "Bearer " + token } : {};

async function call(path, options = {}) {
  const res = await fetch(path, { ...options, headers: { ...headers, ...options.headers } });
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error(body.error ?? `the server answered ${res.status}`);
  }
  return res;
}

export const get = async (path) => (await call(path)).json();
export const post = async (path, body) => (await call(path, { method: "POST", body: JSON.stringify(body) })).json();
export const upload = async (file) => (await call("api/molds", { method: "POST", body: file })).json();

// save downloads an answer under the name the server gives it.
export async function save(path, body) {
  const res = await call(path, body && { method: "POST", body: JSON.stringify(body) });
  const name = /filename="([^"]+)"/.exec(res.headers.get("Content-Disposition") ?? "")?.[1] ?? "download";
  const link = document.createElement("a");
  link.href = URL.createObjectURL(await res.blob());
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 10_000);
}

export function listen(onMolds, onState) {
  const source = new EventSource("api/stream" + (token ? "?token=" + encodeURIComponent(token) : ""));
  source.addEventListener("hello", (e) => { onState(true); onMolds(JSON.parse(e.data)); });
  source.addEventListener("molds", (e) => onMolds(JSON.parse(e.data)));
  source.addEventListener("error", () => onState(false));
}
