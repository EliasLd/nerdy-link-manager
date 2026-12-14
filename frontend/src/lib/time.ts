// Formats an ISO timestamp as a coarse relative label like "5m ago".
// Beyond a week it falls back to a short calendar date.
export function timeAgo(iso: string): string {
	const then = new Date(iso).getTime();
	if (Number.isNaN(then)) return '';

	const sec = Math.floor((Date.now() - then) / 1000);
	if (sec < 60) return 'just now';

	const min = Math.floor(sec / 60);
	if (min < 60) return `${min}m ago`;

	const hr = Math.floor(min / 60);
	if (hr < 24) return `${hr}h ago`;

	const day = Math.floor(hr / 24);
	if (day < 7) return `${day}d ago`;

	return new Date(iso).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
}
