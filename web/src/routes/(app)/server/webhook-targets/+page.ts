import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent }) => {
	const data = await parent();

	const targets = await data.apiClient.getWebhookTargets();
	if (!targets.success) {
		throw error(targets.error.code, {
			message: targets.error.message,
			type: targets.error.type,
		});
	}

	return {
		...data,
		targets: targets.data.targets,
	};
};
