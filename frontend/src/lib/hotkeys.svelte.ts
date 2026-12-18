// Central hotkey registry: the single source of truth for the global key
// combos. Consumers register a handler per action here instead of embedding
// their own keydown logic, and the settings dialog remaps bindings at
// runtime by writing the store.

export type HotkeyAction = 'search' | 'addMenu' | 'settings';

// Canonical combo string: lowercase modifiers in fixed order
// (ctrl+alt+shift+meta) joined with '+', then the key: a single character
// or a named key ('space', 'escape', 'f2', ...).
export type Combo = string;

export const DEFAULT_BINDINGS: Record<HotkeyAction, Combo> = {
	search: '/',
	addMenu: 'a',
	settings: 's'
};

export const ACTION_LABELS: Record<HotkeyAction, string> = {
	search: 'Focus the search bar',
	addMenu: 'Open the add menu',
	settings: 'Open the settings'
};

export const ACTIONS = Object.keys(DEFAULT_BINDINGS) as HotkeyAction[];

export function isEditableTarget(target: EventTarget | null): boolean {
	const el = target as HTMLElement | null;
	return !!el && (el.tagName === 'INPUT' || el.tagName === 'TEXTAREA' || el.isContentEditable);
}

const MODIFIER_KEYS = new Set(['shift', 'control', 'alt', 'meta']);

// isModifierOnly filters lone modifier presses: they produce no usable key
// and must never end a capture or trigger a binding.
export function isModifierOnly(e: KeyboardEvent): boolean {
	return MODIFIER_KEYS.has(e.key.toLowerCase());
}

// comboFromEvent builds the canonical combo string of a keydown. Both this
// and the settings capture mode run it, so what you press is what matches.
export function comboFromEvent(e: KeyboardEvent): Combo {
	let key = e.key.toLowerCase();
	if (key === ' ') key = 'space';

	const parts: string[] = [];
	if (e.ctrlKey) parts.push('ctrl');
	if (e.altKey) parts.push('alt');
	if (e.shiftKey) parts.push('shift');
	if (e.metaKey) parts.push('meta');
	parts.push(key);

	return parts.join('+');
}

// formatCombo renders a combo for display: 'ctrl+shift+k' -> 'Ctrl + Shift + K'.
const DISPLAY_NAMES: Record<string, string> = {
	ctrl: 'Ctrl',
	alt: 'Alt',
	shift: 'Shift',
	meta: 'Cmd',
	space: 'Space',
	escape: 'Esc',
	enter: 'Enter',
	arrowup: 'Up',
	arrowdown: 'Down',
	arrowleft: 'Left',
	arrowright: 'Right'
};

export function formatCombo(combo: Combo): string {
	return combo
		.split('+')
		.map((part) => {
			const named = DISPLAY_NAMES[part];
			if (named) return named;
			return part.length === 1 ? part.toUpperCase() : part[0].toUpperCase() + part.slice(1);
		})
		.join(' + ');
}

type Handler = () => void;

class HotkeyStore {
	bindings = $state<Record<HotkeyAction, Combo>>({ ...DEFAULT_BINDINGS });

	// load merges the account-synced settings over the defaults: unknown
	// actions and corrupt payloads simply keep the defaults
	load(stored: Record<string, string> | undefined) {
		if (!stored?.shortcuts) return;

		let saved: Partial<Record<HotkeyAction, Combo>>;
		try {
			saved = JSON.parse(stored.shortcuts);
		} catch {
			return;
		}

		for (const action of ACTIONS) {
			if (typeof saved[action] === 'string') this.bindings[action] = saved[action];
		}
	}

	combo(action: HotkeyAction): Combo {
		return this.bindings[action];
	}

	isDefault(action: HotkeyAction): boolean {
		return this.bindings[action] === DEFAULT_BINDINGS[action];
	}

	setBinding(action: HotkeyAction, combo: Combo) {
		this.bindings[action] = combo;
	}

	// ownerOf finds the action currently bound to that combo; the settings
	// dialog uses it to refuse combos that would shadow another action
	ownerOf(combo: Combo): HotkeyAction | undefined {
		return ACTIONS.find((action) => this.bindings[action] === combo);
	}
}

export const hotkeys = new HotkeyStore();

const handlers = new Map<HotkeyAction, Handler>();

// onHotkey binds a handler to an action and returns its unregister fn.
// Insertion order decides who wins a combo across consumers.
export function onHotkey(action: HotkeyAction, handler: Handler): () => void {
	handlers.set(action, handler);
	install();

	return () => {
		if (handlers.get(action) === handler) handlers.delete(action);
	};
}

let installed = false;

function install() {
	if (installed || typeof document === 'undefined') return;
	installed = true;
	document.addEventListener('keydown', dispatchHotkey);
}

function dispatchHotkey(e: KeyboardEvent) {
	// Shortcuts never fire while typing
	if (isEditableTarget(e.target)) return;
	if (isModifierOnly(e)) return;

	const combo = comboFromEvent(e);

	// Over an open dialog every shortcut is muted, except the action the
	// open dialog belongs to: that toggle key must still work. Dialogs
	// opt in with data-open-dialog="<action>" on their overlay; unnamed
	// dialogs (owner "") mute everything.
	const gates = document.querySelectorAll('[data-open-dialog]');
	const unmutedAction = gates.length === 1 ? gates[0].getAttribute('data-open-dialog') : null;

	for (const [action, handler] of handlers) {
		if (hotkeys.bindings[action] !== combo) continue;
		if (gates.length > 0 && unmutedAction !== action) return;
		e.preventDefault();
		handler();
		return;
	}
}
