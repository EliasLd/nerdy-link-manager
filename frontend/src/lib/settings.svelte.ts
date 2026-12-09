const STORAGE_KEY = 'nlm-settings-v1';

export const DEFAULT_BACKGROUND = '#18181b';
export const DEFAULT_LAYOUT = 'grouped';
export const DEFAULT_WALLPAPER_BLUR = 0;
export const DEFAULT_WALLPAPER_DIM = 0;

export type LayoutSetting = 'grouped' | 'sections' | 'unfolded';

type StoredSettings = {
	background?: string;
	layout?: LayoutSetting;
	wallpaperBlur?: number;
	wallpaperDim?: number;
};

function clamp(value: number, min: number, max: number) {
	return Math.min(max, Math.max(min, value));
}

// Browser-side app preferences, persisted to localStorage on each change.
// Intentionally not synced to the account.
class SettingsStore {
	background = $state(DEFAULT_BACKGROUND);
	layout = $state<LayoutSetting>(DEFAULT_LAYOUT);
	// Wallpaper look is per-browser taste over the shared account image
	wallpaperBlur = $state(DEFAULT_WALLPAPER_BLUR);
	wallpaperDim = $state(DEFAULT_WALLPAPER_DIM);

	load() {
		if (typeof window === 'undefined') return;

		try {
			const raw = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}') as StoredSettings;

			if (typeof raw.background === 'string') this.background = raw.background;
			if (raw.layout === 'grouped' || raw.layout === 'sections' || raw.layout === 'unfolded') {
				this.layout = raw.layout;
			}
			if (typeof raw.wallpaperBlur === 'number') {
				this.wallpaperBlur = clamp(raw.wallpaperBlur, 0, 40);
			}
			if (typeof raw.wallpaperDim === 'number') {
				this.wallpaperDim = clamp(raw.wallpaperDim, 0, 80);
			}
		} catch {
			// corrupted settings fall back to the defaults
		}
	}

	setBackground(value: string) {
		this.background = value;
		this.persist();
	}

	setLayout(value: LayoutSetting) {
		this.layout = value;
		this.persist();
	}

	setWallpaperBlur(value: number) {
		this.wallpaperBlur = clamp(value, 0, 40);
		this.persist();
	}

	setWallpaperDim(value: number) {
		this.wallpaperDim = clamp(value, 0, 80);
		this.persist();
	}

	private persist() {
		if (typeof window === 'undefined') return;
		localStorage.setItem(
			STORAGE_KEY,
			JSON.stringify({
				background: this.background,
				layout: this.layout,
				wallpaperBlur: this.wallpaperBlur,
				wallpaperDim: this.wallpaperDim
			} satisfies StoredSettings)
		);
	}
}

export const settings = new SettingsStore();
