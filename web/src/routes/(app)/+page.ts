import type { PageLoad } from "./$types";
import { isRoleAdmin } from "$lib/utils";

export const load: PageLoad = async ({ parent, depends }) => {
	depends("data:builds");
	depends("data:projects");

	const data = await parent();

	const systemInfo = await data.apiClient.getSystemInfo();

	let stats: Awaited<ReturnType<typeof data.apiClient.getSystemStats>> | null =
		null;

	if (data.user && isRoleAdmin(data.user.role)) {
		stats = await data.apiClient.getSystemStats();
	}

	return {
		...data,
		systemInfo: systemInfo.success ? systemInfo.data : null,
		stats: stats?.success ? stats.data : null,
	};
};
