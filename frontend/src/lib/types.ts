export type AuthResponse = {
  token: string;
};

export type BackendLinkItem = {
  id: number;
  title: string;
  url: string;
  description?: string | null;
  created_at: string;
  updated_at: string;
  click_count: number;
  clicks_last_at?: string | null;
  folder_id?: number | null;
  custom_icon?: string | null;
  favicon_url?: string | null;
  last_status?: string | null;
  last_checked_at?: string | null;
};

export type BackendClicksPoint = {
  date: string;
  clicks: number;
};

export type BackendStatsSummary = {
  total_clicks: number;
  top_links: BackendLinkItem[];
  clicks_over_time: BackendClicksPoint[];
};

export type BackendFolder = {
  id: number;
  name: string;
  created_at: string;
  updated_at: string;
};

export type BackendImportCounts = {
  links_imported: number;
  links_skipped: number;
  folders_created: number;
  folders_reused: number;
};

export type CheckCounts = {
  checked: number;
  alive: number;
  dead: number;
};

export type ImportCounts = {
  linksImported: number;
  linksSkipped: number;
  foldersCreated: number;
  foldersReused: number;
};

export type LinkItem = {
  id: string;
  name: string;
  url: string;
  description?: string | null;
  createdAt?: string;
  updatedAt?: string;
  clicks?: number;
  lastClickAt?: string | null;
  folderId?: string | null;
  customIcon?: string | null;
  faviconUrl?: string | null;
  lastStatus?: string | null;
  lastCheckedAt?: string | null;
};

export type ClicksPoint = {
  date: string;
  clicks: number;
};

export type StatsSummary = {
  totalClicks: number;
  topLinks: LinkItem[];
  clicksOverTime: ClicksPoint[];
};

export type FolderItem = {
  id: string;
  name: string;
  createdAt?: string;
  updatedAt?: string;
};

export type CreateLinkPayload = {
  name: string;
  url: string;
  description?: string;
  folderId?: number | null;
  customIcon?: string | null;
  faviconUrl?: string | null;
};

export type UpdateLinkPayload = Partial<CreateLinkPayload>;

export type CreateFolderPayload = {
  name: string;
};

export type UpdateFolderPayload = Partial<CreateFolderPayload>;
