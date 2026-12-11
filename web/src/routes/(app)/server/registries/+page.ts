import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, depends }) => {
	depends("data:registries");

	const data = await parent();

	const registries = await data.apiClient.getRegistries();
	if (!registries.success) {
		throw error(registries.error.code, {
			message: registries.error.message,
			type: registries.error.type,
		});
	}

	return {
		...data,
		registries: registries.data.registries,
	};
};
