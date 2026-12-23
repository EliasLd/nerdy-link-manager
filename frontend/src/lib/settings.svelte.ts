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
	accentFromWallpaper?: boolean;
};

function clamp(value: number, min: number, max: number) {
	return Math.min(max, Math.max(min, value));
}

// WCAG relative luminance of a #RRGGBB color (0 = black, 1 = white), the
// quantity the light/dark theme decision is based on.
export function backgroundLuminance(hex: string): number {
	const match = /^#([0-9a-f]{6})$/i.exec(hex.trim());
	if (!match) return 0;

	const channels = [0, 2, 4].map((i) => {
		const c = parseInt(match[1].slice(i, i + 2), 16) / 255;
		return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
	});
	return 0.2126 * channels[0] + 0.7152 * channels[1] + 0.0722 * channels[2];
}

// Mid greys read fine on the dark axis, so only clearly light picks flip.
export function isLightBackground(hex: string): boolean {
	return backgroundLuminance(hex) > 0.55;
}

// Browser-side app preferences, persisted to localStorage on each change.
// Intentionally not synced to the account.
class SettingsStore {
	background = $state(DEFAULT_BACKGROUND);
	layout = $state<LayoutSetting>(DEFAULT_LAYOUT);
	// Wallpaper look is per-browser taste over the shared account image
	wallpaperBlur = $state(DEFAULT_WALLPAPER_BLUR);
	wallpaperDim = $state(DEFAULT_WALLPAPER_DIM);
	accentFromWallpaper = $state(false);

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
			if (typeof raw.accentFromWallpaper === 'boolean') {
				this.accentFromWallpaper = raw.accentFromWallpaper;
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

	setAccentFromWallpaper(value: boolean) {
		this.accentFromWallpaper = value;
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
				wallpaperDim: this.wallpaperDim,
				accentFromWallpaper: this.accentFromWallpaper
			} satisfies StoredSettings)
		);
	}
}

export const settings = new SettingsStore();
