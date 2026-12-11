import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, depends }) => {
	depends("data:builds");
	depends("data:projects");

	const data = await parent();

	const [builds, projects] = await Promise.all([
		data.apiClient.getBuilds({ query: { limit: "100" } }),
		data.apiClient.getProjects(),
	]);

	if (!builds.success) {
		throw error(builds.error.code, {
			message: builds.error.message,
			type: builds.error.type,
		});
	}

	const projectNames = new Map<string, string>();
	if (projects.success) {
		for (const project of projects.data.projects) {
			projectNames.set(project.id, project.name);
		}
	}

	return {
		...data,
		builds: builds.data.builds.map((build) => ({
			...build,
			projectName: projectNames.get(build.projectId) ?? build.projectId,
		})),
	};
};
