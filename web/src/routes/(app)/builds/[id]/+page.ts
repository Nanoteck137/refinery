import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, params }) => {
	const data = await parent();

	const build = await data.apiClient.getBuild(params.id);
	if (!build.success) {
		throw error(build.error.code, {
			message: build.error.message,
			type: build.error.type,
		});
	}

	const project = await data.apiClient.getProject(build.data.build.projectId);

	return {
		...data,
		build: build.data.build,
		project: project.success ? project.data.project : null,
	};
};
