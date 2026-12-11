import { getApiClient, handleApiError } from "$lib";

// connectServerSse opens an EventSource for the app pages and dispatches
// each received event to its registered handler.
export async function connectServerSse(
	events: Record<string, (data: unknown) => void>,
): Promise<EventSource | null> {
	const apiClient = getApiClient();

	const res = await apiClient.createSseToken();
	if (!res.success) {
		handleApiError(res.error);
		return null;
	}

	const url = apiClient.url.sseHandler();
	url.searchParams.set("token", res.data.token);

	const eventSource = new EventSource(url);

	for (const [type, handler] of Object.entries(events)) {
		eventSource.addEventListener(type, (e) => {
			handler(JSON.parse((e as MessageEvent).data));
		});
	}

	return eventSource;
}
