import { error } from '@sveltejs/kit';

export const load = async ({ fetch }) => {
	const res = await fetch('/api/ping');
	if (!res.ok) {
		error(503, 'An error occured while fetching data from server');
	}

	const data = await res.json();
	return data;
};
