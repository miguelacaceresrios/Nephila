import "github-markdown-css/github-markdown-light.css";
import { fetchReadme, repoFileURL, type Repo } from "./api";

// Un pedido por README y por sesión: la miniatura y la pantalla de canal
// comparten el mismo resultado. Si falla, se borra para reintentar después.
// Cuando exista el editor, guardar tendrá que llamar a forgetReadme.
const cache = new Map<string, Promise<string>>();

export function loadReadme(repoPath: string): Promise<string> {
  let p = cache.get(repoPath);
  if (!p) {
    p = fetchReadme(repoPath);
    p.catch(() => cache.delete(repoPath));
    cache.set(repoPath, p);
  }
  return p;
}

export function forgetReadme(repoPath: string) {
  cache.delete(repoPath);
}

// buildReadme arma el HTML (ya sanitizado por Go) en un <template>, que es
// inerte: no carga imágenes. Así se reescriben las rutas antes de que el
// navegador pida nada. Las locales pasan por /api/repo-file; las externas se
// reemplazan por un recuadro (regla 2: nada de red).
export function buildReadme(html: string, repo: Repo): { fragment: DocumentFragment; blocked: number } {
  const tpl = document.createElement("template");
  tpl.innerHTML = html;
  let blocked = 0;
  for (const img of tpl.content.querySelectorAll("img")) {
    const src = img.getAttribute("src") ?? "";
    const local = localPath(src);
    if (local !== null) {
      img.src = repoFileURL(repo.path, local);
    } else {
      blocked++;
      img.replaceWith(placeholder(img, src));
    }
  }
  return { fragment: tpl.content, blocked };
}

// Ruta relativa a la raíz del repo, o null si es externa (http:, //, data:…).
function localPath(src: string): string | null {
  if (!src || /^[a-z][a-z0-9+.-]*:/i.test(src) || src.startsWith("//")) return null;
  const url = new URL(src, "http://repo.local/");
  return decodeURIComponent(url.pathname).replace(/^\/+/, "");
}

function placeholder(img: HTMLImageElement, src: string): HTMLElement {
  const box = document.createElement("span");
  box.className = "external-image";
  let hostname = src;
  try {
    hostname = new URL(src, "http://x/").hostname || src;
  } catch {}
  box.textContent = img.alt || hostname;
  box.title = `Imagen externa sin cargar: ${src}`;
  return box;
}
