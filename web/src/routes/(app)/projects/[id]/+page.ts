import { error } from "@sveltejs/kit";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ parent, params, depends }) => {
	depends("data:builds");
	depends("data:projects");
	depends("data:registries");

	const data = await parent();

	const [project, builds, registries] = await Promise.all([
		data.apiClient.getProject(params.id),
		data.apiClient.getProjectBuilds(params.id, {
			query: { limit: "25" },
		}),
		data.apiClient.getRegistries(),
	]);

	if (!project.success) {
		throw error(project.error.code, {
			message: project.error.message,
			type: project.error.type,
		});
	}

	const tagsResult = await data.apiClient.getForgejoTags(
		project.data.project.repoOwner,
		project.data.project.repoName,
	);

	return {
		...data,
		project: project.data.project,
		builds: builds.success ? builds.data.builds : [],
		registries: registries.success ? registries.data.registries : [],
		tags: tagsResult.success ? tagsResult.data.tags : [],
		tagsError: tagsResult.success ? "" : tagsResult.error.message,
	};
};
