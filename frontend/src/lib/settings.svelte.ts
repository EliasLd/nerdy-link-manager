const STORAGE_KEY = 'nlm-settings-v1';

export const DEFAULT_BACKGROUND = '#18181b';
export const DEFAULT_LAYOUT = 'grouped';

export type LayoutSetting = 'grouped' | 'sections' | 'unfolded';

type StoredSettings = {
	background?: string;
	layout?: LayoutSetting;
};

// Browser-side app preferences, persisted to localStorage on each change.
// Intentionally not synced to the account.
class SettingsStore {
	background = $state(DEFAULT_BACKGROUND);
	layout = $state<LayoutSetting>(DEFAULT_LAYOUT);

	load() {
		if (typeof window === 'undefined') return;

		try {
			const raw = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}') as StoredSettings;

			if (typeof raw.background === 'string') this.background = raw.background;
			if (raw.layout === 'grouped' || raw.layout === 'sections' || raw.layout === 'unfolded') {
				this.layout = raw.layout;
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

	private persist() {
		if (typeof window === 'undefined') return;
		localStorage.setItem(
			STORAGE_KEY,
			JSON.stringify({
				background: this.background,
				layout: this.layout
			} satisfies StoredSettings)
		);
	}
}

export const settings = new SettingsStore();
