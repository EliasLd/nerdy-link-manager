import { env } from '$env/dynamic/public';
import { goto } from '$app/navigation';
import { logout } from '$lib/auth';
import type {
  AuthResponse,
  BackendLinkItem,
  BackendStatsSummary,
  LinkItem,
  StatsSummary,
  CreateLinkPayload,
  UpdateLinkPayload,
  BackendFolder,
  BackendImportCounts,
  FolderItem,
  CreateFolderPayload,
  UpdateFolderPayload,
  ImportCounts,
  CheckCounts
} from '$lib/types';

const API_BASE = env.PUBLIC_API_URL;

function getToken() {
  return typeof window !== 'undefined' ? localStorage.getItem('token') : null;
}

function mapLinkFromBackend(item: BackendLinkItem): LinkItem {
  return {
    id: String(item.id),
    name: item.title,
    url: item.url,
    description: item.description ?? null,
    createdAt: item.created_at,
    updatedAt: item.updated_at,
    clicks: item.click_count,
    lastClickAt: item.clicks_last_at ?? null,
    folderId: item.folder_id != null ? String(item.folder_id) : null,
    customIcon: item.custom_icon ?? null,
    faviconUrl: item.favicon_url ?? null,
    lastStatus: item.last_status ?? null,
    lastCheckedAt: item.last_checked_at ?? null
  };
}

function mapFolderFromBackend(item: BackendFolder): FolderItem {
  return {
    id: String(item.id),
    name: item.name,
    createdAt: item.created_at,
    updatedAt: item.updated_at
  };
}

function mapImportCounts(item: BackendImportCounts): ImportCounts {
  return {
    linksImported: item.links_imported,
    linksSkipped: item.links_skipped,
    foldersCreated: item.folders_created,
    foldersReused: item.folders_reused
  };
}

function toBackendPayload(payload: CreateLinkPayload | UpdateLinkPayload) {
  return {
    title: payload.name,
    url: payload.url,
    description: payload.description ?? null,
    folder_id: payload.folderId != null ? Number(payload.folderId) : null,
    custom_icon: payload.customIcon ?? null,
    favicon_url: payload.faviconUrl ?? null
  };
}

// Sends the fetch with the auth header attached. Callers own the response:
// 401 outside of login means the session token is expired or invalid, so
// it is dropped and the user is sent back to the login page.
async function rawResponse(path: string, options: RequestInit = {}): Promise<Response> {
	const headers = new Headers(options.headers || {});

	const token = getToken();
	if (token) headers.set('Authorization', `Bearer ${token}`);

	const res = await fetch(`${API_BASE}${path}`, {
		...options,
		headers
	});

	if (res.status === 401 && token) {
		logout();
		await goto('/auth');
	}

	return res;
}

// Error bodies are {"error": "..."}; unwrap them so the messages users see
// in toasts and dialogs stay readable (raw JSON as fallback)
function errorFrom(text: string, status: number) {
	try {
		const data = JSON.parse(text);
		if (typeof data.error === 'string') return new Error(data.error);
	} catch {
		// not json: keep the raw text
	}
	return new Error(text || `HTTP ${status}`);
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
	const headers = new Headers(options.headers || {});
	headers.set('Content-Type', 'application/json');

	const res = await rawResponse(path, { ...options, headers });

	if (!res.ok) {
		const text = await res.text();
		throw errorFrom(text, res.status);
	}

	const contentType = res.headers.get('content-type') ?? '';
	if (contentType.includes('application/json')) return (await res.json()) as T;
	return '' as T;
}

export const api = {
  register: (email: string, password: string) =>
    request<AuthResponse>('/api/register', {
      method: 'POST',
      body: JSON.stringify({ email, password })
    }),

  login: (email: string, password: string) =>
    request<AuthResponse>('/api/login', {
      method: 'POST',
      body: JSON.stringify({ email, password })
    }),

  changePassword: (currentPassword: string, newPassword: string) =>
    request<void>('/api/change-password', {
      method: 'POST',
      body: JSON.stringify({
        current_password: currentPassword,
        new_password: newPassword
      })
    }),

  getFolders: async (): Promise<FolderItem[]> => {
    const raw = await request<BackendFolder[]>('/api/folders');
    return raw.map(mapFolderFromBackend);
  },

  createFolder: async (payload: CreateFolderPayload): Promise<FolderItem> => {
    const raw = await request<BackendFolder>('/api/folders', {
      method: 'POST',
      body: JSON.stringify(payload)
    });
    return mapFolderFromBackend(raw);
  },

  getLinks: async (withStats = true, folderId?: string | null): Promise<LinkItem[]> => {
    const params = new URLSearchParams();
    if (withStats) params.set('stats', 'true');
    if (folderId) params.set('folder_id', folderId);
    const qs = params.toString();
    const raw = await request<BackendLinkItem[]>(`/api/links${qs ? `?${qs}` : ''}`);
    return raw.map(mapLinkFromBackend);
  },

  getStats: async (days = 30): Promise<StatsSummary> => {
    const raw = await request<BackendStatsSummary>(`/api/stats?days=${days}`);
    return {
      totalClicks: raw.total_clicks,
      topLinks: raw.top_links.map(mapLinkFromBackend),
      clicksOverTime: raw.clicks_over_time
    };
  },

  registerClick: (id: string) =>
    request<void>(`/api/links/${id}/click`, { method: 'POST' }),

  createLink: async (payload: CreateLinkPayload): Promise<LinkItem> => {
    const raw = await request<BackendLinkItem>('/api/links', {
      method: 'POST',
      body: JSON.stringify(toBackendPayload(payload))
    });
    return mapLinkFromBackend(raw);
  },

  // PUT replaces every field server-side, so the payload always starts from
  // the current link object; "changes" only carries the fields to override.
  updateLink: async (link: LinkItem, changes: UpdateLinkPayload = {}): Promise<LinkItem> => {
    const payload: UpdateLinkPayload = {
      name: link.name,
      url: link.url,
      description: link.description ?? undefined,
      folderId: link.folderId != null ? Number(link.folderId) : null,
      customIcon: link.customIcon,
      faviconUrl: link.faviconUrl,
      ...changes
    };

    const raw = await request<BackendLinkItem>(`/api/links/${link.id}`, {
      method: 'PUT',
      body: JSON.stringify(toBackendPayload(payload))
    });
    return mapLinkFromBackend(raw);
  },

  deleteLink: (id: string) =>
    request<void>(`/api/links/${id}`, { method: 'DELETE' }),

  reorderLinks: (folderId: string | null, orderedIds: string[]) =>
    request<void>('/api/links/reorder', {
      method: 'PUT',
      body: JSON.stringify({
        folder_id: folderId != null ? Number(folderId) : null,
        link_ids: orderedIds.map(Number)
      })
    }),

  reorderFolders: (orderedIds: string[]) =>
    request<void>('/api/folders/reorder', {
      method: 'PUT',
      body: JSON.stringify({ folder_ids: orderedIds.map(Number) })
    }),

  updateFolder: async (id: string, payload: UpdateFolderPayload): Promise<FolderItem> => {
    const raw = await request<BackendFolder>(`/api/folders/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload)
    });
    return mapFolderFromBackend(raw);
  },

  deleteFolder: (id: string) =>
    request<void>(`/api/folders/${id}`, { method: 'DELETE' }),

  // Wallpaper requests bypass request(): the upload is multipart and the
  // download is raw bytes, so JSON helpers would only get in the way
  uploadWallpaper: async (file: File): Promise<{ updatedAt: string }> => {
    const form = new FormData();
    form.append('image', file);

    const res = await rawResponse('/api/wallpaper', { method: 'PUT', body: form });
    if (!res.ok) {
      const text = await res.text();
      throw errorFrom(text, res.status);
    }

    const data = (await res.json()) as { updated_at: string };
    return { updatedAt: data.updated_at };
  },

  deleteWallpaper: async () => {
    await request<void>('/api/wallpaper', { method: 'DELETE' });
  },

  // Returns the wallpaper bytes, 'not-modified' when the server ETag still
  // matches, or null when the account has no wallpaper
  fetchWallpaper: async (
    etag: string | null
  ): Promise<{ blob: Blob; updatedAt: string } | 'not-modified' | null> => {
    const headers: Record<string, string> = {};
    if (etag) headers['If-None-Match'] = etag;

    const res = await rawResponse('/api/wallpaper', { headers });
    if (res.status === 304) return 'not-modified';
    if (res.status === 404) return null;
    if (!res.ok) throw new Error(`HTTP ${res.status}`);

    // The server echoes the wallpaper timestamp as quoted ETag
    const updatedAt = res.headers.get('ETag')?.replaceAll('"', '') ?? '';
    return { blob: await res.blob(), updatedAt };
  },

  importBookmarks: async (file: File): Promise<ImportCounts> => {
    const form = new FormData();
    form.append('file', file);

    const res = await rawResponse('/api/links/import', { method: 'POST', body: form });
    if (!res.ok) {
      const text = await res.text();
      throw errorFrom(text, res.status);
    }

    return mapImportCounts((await res.json()) as BackendImportCounts);
  },

  // Bookmark exports bypass request(): the response is a file download, so
  // the bytes are turned into a blob and handed straight to the browser
  exportBookmarksHTML: () => downloadExport('/api/export/bookmarks.html', 'bookmarks'),
  exportBookmarksJSON: () => downloadExport('/api/export/bookmarks.json', 'nlm-archive'),

  checkLinks: () => request<CheckCounts>('/api/links/check', { method: 'POST' }),

  bulkLinks: (action: 'move' | 'delete', ids: string[], folderId?: string | null) =>
    request<{ moved?: number; deleted?: number }>('/api/links/bulk', {
      method: 'POST',
      body: JSON.stringify({
        action,
        ids: ids.map(Number),
        folder_id: folderId === undefined ? undefined : folderId === null ? null : Number(folderId)
      })
    }),

  getSettings: () => request<Record<string, string>>('/api/settings'),

  saveSetting: (key: string, value: object) =>
    request<{ status: string }>(`/api/settings/${key}`, {
      method: 'PUT',
      body: JSON.stringify(value)
    })
};

// Triggers a browser download for an authenticated GET export, with today's
// date in the suggested filename.
async function downloadExport(path: string, baseName: string): Promise<void> {
  const res = await rawResponse(path);
  if (!res.ok) {
    const text = await res.text();
    throw errorFrom(text, res.status);
  }

  const stamp = new Date().toISOString().slice(0, 10).replaceAll('-', '');
  const url = URL.createObjectURL(await res.blob());
  const anchor = document.createElement('a');
  anchor.href = url;
  anchor.download = `${baseName}-${stamp}${path.endsWith('.html') ? '.html' : '.json'}`;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  URL.revokeObjectURL(url);
}
