export interface Repo {
  name: string;
  path: string;
  readme?: string;
  modified?: number; // última modificación del README (ms)
  issues: number; // problemas que encontró la revisión
  worst?: Severity;
}

export type Severity = "error" | "warning" | "info";

// Offsets en bytes UTF-8 sobre el texto revisado (ver lib/lint.ts).
export interface Edit {
  from: number;
  to: number;
  insert: string;
}

export interface Issue {
  rule: string;
  severity: Severity;
  line: number;
  message: string;
  fix?: { label: string; edits: Edit[] };
}

export interface Channels {
  roots: string[];
  repos: Repo[];
}

export interface Template {
  name: string;
  lang: "es" | "en";
  title: string;
  description: string;
  sections: string[] | null;
  body: string;
  own: boolean; // la guardó el usuario
}

export interface Block {
  id: string;
  group: string;
  title: string;
  body: string;
}

export interface Assist {
  name: string;
  description: string;
  suggested: string; // plantilla que mejor le queda al repo
  blocks: Block[];
  ideas: { id: string; text: string; block?: string }[];
}

export interface Banner {
  title: string;
  subtitle: string;
  style: "ondas" | "bloques" | "terminal";
  color: string;
}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(path);
  if (!res.ok) throw new Error((await res.text()) || res.statusText);
  return res.json() as Promise<T>;
}

export const fetchChannels = () => get<Channels>("/api/channels");
export async function saveRoots(roots: string[]) {
  const res = await fetch("/api/roots", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(roots),
  });
  if (!res.ok) throw new Error((await res.text()).trim() || res.statusText);
}
export const fetchStamps = () => get<Repo[]>("/api/stamps");
/** Con un repo, vienen completadas con sus datos. */
export const fetchTemplates = (repo = "") => get<Template[]>(`/api/templates?repo=${encodeURIComponent(repo)}`);

export interface ReadmeSource {
  html: string;
  markdown: string; // sin BOM y con saltos 

  modified: number;
}

export const fetchReadmeSource = (repo: string) =>
  get<ReadmeSource>(`/api/readme?repo=${encodeURIComponent(repo)}`);

export const fetchReadme = async (repo: string) => (await fetchReadmeSource(repo)).html;

async function post<T>(path: string, body: unknown): Promise<T> {
  const res = await fetch(path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) throw new ApiError(res.status, (await res.text()) || res.statusText);
  return res.json() as Promise<T>;
}

export class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}

export const renderMarkdown = async (markdown: string) =>
  (await post<{ html: string }>("/api/render", { markdown })).html;

// Solo después de que el usuario aprobó el diff (regla 3).
// Si el repo no tenía README, lo crea.
export const saveReadme = (repo: string, markdown: string, expected: number) =>
  post<{ modified: number; readme: string }>("/api/save", { repo, markdown, expected });

export const fetchAssist = (body: { repo: string; markdown: string; lang: string }) => post<Assist>("/api/assist", body);

export const saveTemplate = (body: { repo: string; title: string; lang: string; markdown: string }) =>
  post<Template>("/api/templates", body);

export const renderBanner = async (banner: Banner) => (await post<{ svg: string }>("/api/banner", banner)).svg;

export const saveBanner = async (repo: string, banner: Banner) =>
  (await post<{ path: string }>("/api/banner/save", { repo, banner })).path;

export const repoFileURL = (repo: string, file: string) =>
  `/api/repo-file?repo=${encodeURIComponent(repo)}&file=${encodeURIComponent(file)}`;

export const lintMarkdown = (repo: string, markdown: string) => post<Issue[]>("/api/lint", { repo, markdown });
