// Health status helpers shared by the card dots, the details dialog and the
// dashboard's dead-only filter.
// A status holds the HTTP code when a server answered ("200"), or a short
// failure name ("timeout", "dns", "blocked"); null = never checked.

export function isLinkAlive(status: string | null | undefined): boolean {
	const code = Number(status);
	return Number.isFinite(code) && code >= 200 && code < 400;
}

// Never-checked (null) is neither alive nor dead: cards stay clean until
// the checker has looked at the link.
export function isLinkDead(status: string | null | undefined): boolean {
	return status != null && !isLinkAlive(status);
}
