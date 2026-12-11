import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, depends }) => {
	depends("data:builds");
	depends("data:projects");

	const data = await parent();

	const [systemInfo, serverStats] = await Promise.all([
		data.apiClient.getSystemInfo(),
		data.apiClient.getSystemStats(),
	]);

	if (!systemInfo.success) {
		throw error(systemInfo.error.code, {
			message: systemInfo.error.message,
			type: systemInfo.error.type,
		});
	}

	if (!serverStats.success) {
		throw error(serverStats.error.code, {
			message: serverStats.error.message,
			type: serverStats.error.type,
		});
	}

	return {
		...data,
		systemInfo: systemInfo.data,
		serverStats: serverStats.data,
	};
};
